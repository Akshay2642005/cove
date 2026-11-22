package service

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"backend/internal/config"
	"backend/internal/lib/job"
	"backend/internal/model"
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

	cancel context.CancelFunc
	done   chan struct{}
}

func NewOutboxDispatcher(
	outbox *repository.OutboxRepository,
	delivery *DeliveryService,
	jobs *job.JobService,
	cfg config.DeliveryConfig,
	logger *zerolog.Logger,
) *OutboxDispatcher {
	return &OutboxDispatcher{
		outbox:   outbox,
		delivery: delivery,
		jobs:     jobs,
		cfg:      config.NormalizeDeliveryConfig(cfg),
		logger:   logger,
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
	if d.delivery != nil {
		if _, err := d.delivery.RecoverStale(ctx); err != nil {
			d.logger.Error().Err(err).Msg("Failed to recover stale deliveries")
		}
	}

	if _, err := d.outbox.ResetStaleProcessing(ctx); err != nil {
		d.logger.Error().Err(err).Msg("Failed to reset stale outbox messages")
	}

	messages, err := d.outbox.ClaimPending(ctx, d.cfg.DispatcherBatchSize, d.cfg.ProcessingLease)
	if err != nil {
		d.logger.Error().Err(err).Msg("Failed to claim outbox messages")
		return
	}

	if len(messages) == 0 {
		return
	}

	if d.jobs == nil || d.jobs.Client == nil {
		d.logger.Warn().Int("count", len(messages)).Msg("Job client is unavailable; outbox messages remain claimed")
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
			continue
		}

		if _, enqueueErr := d.jobs.Client.EnqueueContext(ctx, task); enqueueErr != nil {
			d.logger.Error().Err(enqueueErr).
				Str("outbox_id", message.ID.String()).
				Str("delivery_id", message.AggregateID.String()).
				Msg("Failed to enqueue delivery task")
			d.reschedule(ctx, &message, enqueueErr)
			continue
		}

		if markErr := d.outbox.MarkDispatched(ctx, message.ID); markErr != nil {
			d.logger.Error().Err(markErr).
				Str("outbox_id", message.ID.String()).
				Msg("Failed to mark outbox message dispatched")
		}
	}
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
