package service

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	coveotel "backend/internal/otel"
)

func TestDeliveryMetricsNilNoOp(t *testing.T) {
	var m *DeliveryMetrics
	// Must not panic.
	m.recordAttempt(context.Background(), "delivered", nil, false, 10)
	m.recordRetry(context.Background(), false)
	m.recordDeadLetter(context.Background(), false)
	m.recordOutbox(context.Background(), 1, 1, 0, 0)
}

func TestDeliveryMetricsRecordsWhenEnabled(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	prev := otel.GetMeterProvider()
	otel.SetMeterProvider(provider)
	t.Cleanup(func() { otel.SetMeterProvider(prev) })

	logger := zerolog.New(nil)
	m := newDeliveryMetrics(&logger, true, "test")
	require.NotNil(t, m)

	status := 204
	m.recordAttempt(context.Background(), "delivered", &status, true, 1500)
	m.recordRetry(context.Background(), true)
	m.recordDeadLetter(context.Background(), false)
	m.recordOutbox(context.Background(), 3, 2, 1, 5)

	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(context.Background(), &rm))

	names := map[string]bool{}
	for _, sm := range rm.ScopeMetrics {
		for _, metric := range sm.Metrics {
			names[metric.Name] = true
		}
	}
	for _, want := range []string{
		"cove.delivery.attempts",
		"cove.delivery.duration",
		"cove.delivery.retries_scheduled",
		"cove.delivery.dead_letters",
		"cove.outbox.messages_claimed",
		"cove.outbox.messages_dispatched",
		"cove.outbox.dispatch_errors",
		"cove.outbox.pending",
	} {
		assert.True(t, names[want], "missing instrument %s", want)
	}

	_ = coveotel.TracerName
}
