package service

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"backend/internal/config"
	"backend/internal/lib/job"
	"backend/internal/model"
	coveotel "backend/internal/otel"
	"backend/internal/repository"
)

// OutboxDispatcher moves due outbox messages to the Asynq delivery queue.
// It is the only component that enqueues delivery tasks.
type OutboxDispatcher struct {
	outbox   *repository.OutboxRepository
	delivery *DeliveryService
	jobs     *job.JobService
	cfg      config.DeliveryConfig
	logger   *zerolog.Logger
	metrics  *DeliveryMetrics

	cancel context.CancelFunc
	done   chan struct{}
}

func NewOutboxDispatcher(
	outbox *repository.OutboxRepository,
	delivery *DeliveryService,
	jobs *job.JobService,
	cfg config.DeliveryConfig,
	logger *zerolog.Logger,
	metrics *DeliveryMetrics,
) *OutboxDispatcher {
	return &OutboxDispatcher{
		outbox:   outbox,
		delivery: delivery,
		jobs:     jobs,
		cfg:      config.NormalizeDeliveryConfig(cfg),
		logger:   logger,
		metrics:  metrics,
		done:     make(chan struct{}),
	}
}

// Start runs the dispatcher loop until ctx is cancelled or Stop is called.
func (d *OutboxDispatcher) Start(ctx context.Context) {
	loopCtx, cancel := context.WithCancel(ctx)
	d.cancel = cancel

	go func() {
		defer close(d.done)

		ticker := time.NewTicker(d.cfg.DispatcherInterval)
		defer ticker.Stop()

		d.tick(loopCtx)

		for {
			select {
			case <-loopCtx.Done():
				return
			case <-ticker.C:
				d.tick(loopCtx)
			}
		}
	}()
}

// Stop cancels the dispatcher and waits for the loop to exit.
func (d *OutboxDispatcher) Stop() {
	if d.cancel == nil {
		return
	}
	d.cancel()
	<-d.done
}

func (d *OutboxDispatcher) tick(ctx context.Context) {
	ctx, span := otel.Tracer(coveotel.TracerName).Start(ctx, "outbox.dispatch")
	defer span.End()

	var recovered int64
	if d.delivery != nil {
		n, err := d.delivery.RecoverStale(ctx)
		if err != nil {
			d.logger.Error().Err(err).Msg("Failed to recover stale deliveries")
		} else {
			recovered = int64(n)
		}
	}

	_, err := d.outbox.ResetStaleProcessing(ctx)
	if err != nil {
		d.logger.Error().Err(err).Msg("Failed to reset stale outbox messages")
	}

	pendingCount, oldestPending, err := d.outbox.PendingStats(ctx)
	if err != nil {
		d.logger.Warn().Err(err).Msg("Failed to load outbox pending stats")
		pendingCount = -1
	}

	messages, err := d.outbox.ClaimPending(ctx, d.cfg.DispatcherBatchSize, d.cfg.ProcessingLease)
	if err != nil {
		d.logger.Error().Err(err).Msg("Failed to claim outbox messages")
		span.RecordError(err)
		return
	}

	claimed := int64(len(messages))
	var dispatched, dispatchErrors int64

	if len(messages) == 0 {
		d.finalizeTick(ctx, span, claimed, dispatched, dispatchErrors, recovered, pendingCount, oldestPending)
		return
	}

	if d.jobs == nil || d.jobs.Client == nil {
		d.logger.Warn().Int("count", len(messages)).Msg("Job client is unavailable; outbox messages remain claimed")
		span.SetAttributes(attribute.Int64("outbox.claimed", claimed))
		d.metrics.recordOutbox(ctx, claimed, dispatched, dispatchErrors, pendingCount)
		return
	}

	for i := range messages {
		message := messages[i]

		task, taskErr := job.NewDeliveryTask(message.AggregateID, d.cfg.Timeout)
		if taskErr != nil {
			d.logger.Error().Err(taskErr).
				Str("outbox_id", message.ID.String()).
				Str("delivery_id", message.AggregateID.String()).
				Msg("Failed to build delivery task")
			d.reschedule(ctx, &message, taskErr)
			dispatchErrors++
			continue
		}

		if _, enqueueErr := d.jobs.Client.EnqueueContext(ctx, task); enqueueErr != nil {
			d.logger.Error().Err(enqueueErr).
				Str("outbox_id", message.ID.String()).
				Str("delivery_id", message.AggregateID.String()).
				Msg("Failed to enqueue delivery task")
			d.reschedule(ctx, &message, enqueueErr)
			dispatchErrors++
			continue
		}

		if markErr := d.outbox.MarkDispatched(ctx, message.ID); markErr != nil {
			d.logger.Error().Err(markErr).
				Str("outbox_id", message.ID.String()).
				Msg("Failed to mark outbox message dispatched")
			dispatchErrors++
			continue
		}
		dispatched++
	}

	d.finalizeTick(ctx, span, claimed, dispatched, dispatchErrors, recovered, pendingCount-int64(len(messages))+dispatched, oldestPending)
}

func (d *OutboxDispatcher) finalizeTick(ctx context.Context, span trace.Span, claimed, dispatched, dispatchErrors, recovered, pending int64, oldest *time.Time) {
	span.SetAttributes(
		attribute.Int64("outbox.claimed", claimed),
		attribute.Int64("outbox.dispatched", dispatched),
		attribute.Int64("outbox.errors", dispatchErrors),
	)
	d.metrics.recordOutbox(ctx, claimed, dispatched, dispatchErrors, pending)

	if claimed == 0 && dispatched == 0 && dispatchErrors == 0 && recovered == 0 {
		d.logger.Debug().
			Int64("claimed", claimed).
			Int64("dispatched", dispatched).
			Int64("errors", dispatchErrors).
			Int64("recovered", recovered).
			Msg("Outbox dispatcher tick")
		return
	}

	event := d.logger.Info()
	if dispatchErrors > 0 {
		event = d.logger.Warn()
	}
	event = event.
		Int64("claimed", claimed).
		Int64("dispatched", dispatched).
		Int64("errors", dispatchErrors).
		Int64("recovered", recovered)
	if oldest != nil {
		event = event.Time("oldest_pending_available_at", *oldest)
	}
	event.Msg("Outbox dispatcher tick")
}

func (d *OutboxDispatcher) reschedule(ctx context.Context, message *model.OutboxMessage, cause error) {
	availableAt := time.Now().UTC().Add(d.dispatchBackoff(message.Attempts))
	if err := d.outbox.Reschedule(ctx, message.ID, availableAt, cause.Error()); err != nil {
		d.logger.Error().Err(err).
			Str("outbox_id", message.ID.String()).
			Msg("Failed to reschedule outbox message")
	}
}

func (d *OutboxDispatcher) dispatchBackoff(attempts int) time.Duration {
	delay := d.cfg.InitialBackoff
	for range attempts {
		delay *= 2
		if delay >= d.cfg.MaxBackoff {
			return d.cfg.MaxBackoff
		}
	}
	return delay
}
