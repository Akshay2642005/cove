package service

import (
	"context"
	"strconv"

	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	coveotel "backend/internal/otel"
)

// recordSpanError marks a span as failed without altering the returned error.
func recordSpanError(span trace.Span, err error) {
	if err == nil {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

// DeliveryMetrics records delivery and outbox telemetry. A nil value is a
// no-op, so callers never need to guard individual recordings.
type DeliveryMetrics struct {
	attempts       metric.Int64Counter
	duration       metric.Float64Histogram
	retries        metric.Int64Counter
	deadLetters    metric.Int64Counter
	outboxClaimed  metric.Int64Counter
	outboxDispatch metric.Int64Counter
	outboxErrors   metric.Int64Counter
	outboxPending  metric.Int64Gauge
}

// newDeliveryMetrics builds the instruments only when metrics are enabled.
// Instrument creation failures are logged and leave that instrument nil; the
// remaining instruments keep working.
func newDeliveryMetrics(logger *zerolog.Logger, enabled bool, serviceName string) *DeliveryMetrics {
	if !enabled {
		return nil
	}
	if serviceName == "" {
		serviceName = "cove"
	}

	m := &DeliveryMetrics{}
	meter := coveotel.Meter(serviceName)

	var err error
	m.attempts, err = meter.Int64Counter(
		"cove.delivery.attempts",
		metric.WithDescription("Webhook delivery attempts by outcome"),
		metric.WithUnit("{attempt}"),
	)
	warnInstrument(logger, "cove.delivery.attempts", err)

	m.duration, err = meter.Float64Histogram(
		"cove.delivery.duration",
		metric.WithDescription("Webhook delivery attempt duration in seconds"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30),
	)
	warnInstrument(logger, "cove.delivery.duration", err)

	m.retries, err = meter.Int64Counter(
		"cove.delivery.retries_scheduled",
		metric.WithDescription("Delivery attempts scheduled for retry"),
		metric.WithUnit("{retry}"),
	)
	warnInstrument(logger, "cove.delivery.retries_scheduled", err)

	m.deadLetters, err = meter.Int64Counter(
		"cove.delivery.dead_letters",
		metric.WithDescription("Deliveries that exhausted their attempts or failed permanently"),
		metric.WithUnit("{delivery}"),
	)
	warnInstrument(logger, "cove.delivery.dead_letters", err)

	m.outboxClaimed, err = meter.Int64Counter(
		"cove.outbox.messages_claimed",
		metric.WithDescription("Outbox messages claimed by the dispatcher"),
		metric.WithUnit("{message}"),
	)
	warnInstrument(logger, "cove.outbox.messages_claimed", err)

	m.outboxDispatch, err = meter.Int64Counter(
		"cove.outbox.messages_dispatched",
		metric.WithDescription("Outbox messages successfully dispatched to the queue"),
		metric.WithUnit("{message}"),
	)
	warnInstrument(logger, "cove.outbox.messages_dispatched", err)

	m.outboxErrors, err = meter.Int64Counter(
		"cove.outbox.dispatch_errors",
		metric.WithDescription("Outbox dispatch errors"),
		metric.WithUnit("{error}"),
	)
	warnInstrument(logger, "cove.outbox.dispatch_errors", err)

	m.outboxPending, err = meter.Int64Gauge(
		"cove.outbox.pending",
		metric.WithDescription("Outbox messages pending dispatch"),
		metric.WithUnit("{message}"),
	)
	warnInstrument(logger, "cove.outbox.pending", err)

	return m
}

func warnInstrument(logger *zerolog.Logger, name string, err error) {
	if err == nil || logger == nil {
		return
	}
	logger.Warn().Err(err).Str("instrument", name).Msg("Failed to create delivery metric instrument")
}

// recordAttempt records one completed and persisted attempt.
func (m *DeliveryMetrics) recordAttempt(ctx context.Context, outcome string, statusCode *int, isReplay bool, durationMS int) {
	if m == nil {
		return
	}

	attemptAttrs := metric.WithAttributes(
		attribute.String("outcome", outcome),
		attribute.String("status_class", statusClass(statusCode)),
		attribute.String("is_replay", strconv.FormatBool(isReplay)),
	)
	if m.attempts != nil {
		m.attempts.Add(ctx, 1, attemptAttrs)
	}
	if m.duration != nil {
		m.duration.Record(ctx, float64(durationMS)/1000, metric.WithAttributes(
			attribute.String("outcome", outcome),
		))
	}
}

func (m *DeliveryMetrics) recordRetry(ctx context.Context, isReplay bool) {
	if m == nil || m.retries == nil {
		return
	}
	m.retries.Add(ctx, 1, metric.WithAttributes(
		attribute.String("is_replay", strconv.FormatBool(isReplay)),
	))
}

func (m *DeliveryMetrics) recordDeadLetter(ctx context.Context, isReplay bool) {
	if m == nil || m.deadLetters == nil {
		return
	}
	m.deadLetters.Add(ctx, 1, metric.WithAttributes(
		attribute.String("is_replay", strconv.FormatBool(isReplay)),
	))
}

// recordOutbox records one dispatcher tick. A negative pending value is ignored.
func (m *DeliveryMetrics) recordOutbox(ctx context.Context, claimed, dispatched, errors, pending int64) {
	if m == nil {
		return
	}
	if m.outboxClaimed != nil && claimed > 0 {
		m.outboxClaimed.Add(ctx, claimed)
	}
	if m.outboxDispatch != nil && dispatched > 0 {
		m.outboxDispatch.Add(ctx, dispatched)
	}
	if m.outboxErrors != nil && errors > 0 {
		m.outboxErrors.Add(ctx, errors)
	}
	if m.outboxPending != nil && pending >= 0 {
		m.outboxPending.Record(ctx, pending)
	}
}

func statusClass(statusCode *int) string {
	if statusCode == nil {
		return "none"
	}
	switch {
	case *statusCode >= 200 && *statusCode < 300:
		return "2xx"
	case *statusCode >= 400 && *statusCode < 500:
		return "4xx"
	case *statusCode >= 500 && *statusCode < 600:
		return "5xx"
	default:
		return "none"
	}
}
