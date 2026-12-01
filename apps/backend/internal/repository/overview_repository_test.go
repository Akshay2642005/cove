package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

// seedOverviewDelivery creates one pending delivery on its own endpoint and
// then forces the status, attempt count, creation time and last error so the
// aggregate queries can be checked against known values.
func seedOverviewDelivery(t *testing.T, store *testStore, projectID uuid.UUID, eventType, status string, attempts int, createdAt time.Time, lastError *string) *model.Delivery {
	t.Helper()
	ctx := context.Background()

	endpoint := newEndpoint(projectID, true, createdAt)
	require.NoError(t, store.Repos.Endpoint.Create(ctx, endpoint))
	seedSubscription(t, store.Repos, endpoint.ID, eventType)

	event := newEvent(projectID, eventType, "key-"+uuid.NewString(), createdAt)
	_, err := store.Repos.Event.CreateWithDeliveries(ctx, event)
	require.NoError(t, err)

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	delivery := deliveries[0]

	_, err = store.DB.Pool.Exec(ctx, `
		UPDATE deliveries
		SET status = $1, attempts = $2, created_at = $3, updated_at = $3, last_error = $4
		WHERE id = $5`,
		status, attempts, createdAt, lastError, delivery.ID,
	)
	require.NoError(t, err)

	return &delivery
}

func seedOverviewAttempt(t *testing.T, store *testStore, deliveryID uuid.UUID, attemptNumber, durationMS int, attemptedAt time.Time) {
	t.Helper()
	_, err := store.DB.Pool.Exec(context.Background(), `
		INSERT INTO delivery_attempts (id, delivery_id, attempt_number, duration_ms, attempted_at)
		VALUES ($1, $2, $3, $4, $5)`,
		uuid.New(), deliveryID, attemptNumber, durationMS, attemptedAt,
	)
	require.NoError(t, err)
}

func TestOverviewRepo_AggregatesAndRangeBoundaries(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "overview-owner")

	to := time.Now().UTC().Truncate(time.Second)
	from := to.AddDate(0, 0, -7)
	span := to.Sub(from)

	failureReason := "timed out"
	firstTry := seedOverviewDelivery(t, store, projectID, "order.created", model.DeliveryStatusDelivered, 1, from, nil)
	afterRetry := seedOverviewDelivery(t, store, projectID, "order.updated", model.DeliveryStatusDelivered, 3, from.Add(time.Hour), nil)
	failed := seedOverviewDelivery(t, store, projectID, "order.cancelled", model.DeliveryStatusFailed, 8, from.Add(2*time.Hour), &failureReason)
	atTo := seedOverviewDelivery(t, store, projectID, "order.at-to", model.DeliveryStatusDelivered, 1, to, nil)
	beforeFrom := seedOverviewDelivery(t, store, projectID, "order.before-from", model.DeliveryStatusDelivered, 1, from.Add(-time.Second), nil)
	retrying := seedOverviewDelivery(t, store, projectID, "order.retrying", model.DeliveryStatusRetryScheduled, 2, from.Add(3*time.Hour), nil)
	pending := seedOverviewDelivery(t, store, projectID, "order.pending", model.DeliveryStatusPending, 0, from.Add(4*time.Hour), nil)
	previous := seedOverviewDelivery(t, store, projectID, "order.previous", model.DeliveryStatusDelivered, 1, from.Add(-24*time.Hour), nil)

	seedOverviewAttempt(t, store, firstTry.ID, 1, 100, from.Add(time.Minute))
	seedOverviewAttempt(t, store, afterRetry.ID, 1, 300, from.Add(time.Hour+time.Minute))
	seedOverviewAttempt(t, store, afterRetry.ID, 2, 500, from.Add(time.Hour+2*time.Minute))
	seedOverviewAttempt(t, store, failed.ID, 1, 900, from.Add(2*time.Hour+time.Minute))

	totals, err := store.Repos.Overview.Summary(ctx, projectID, from, to)
	require.NoError(t, err)
	assert.Equal(t, int64(5), totals.Deliveries)
	assert.Equal(t, int64(2), totals.Delivered)
	assert.Equal(t, int64(1), totals.Failed)
	assert.Equal(t, int64(2), totals.InFlight)
	assert.Equal(t, int64(1), totals.DeliveredFirstTry)
	assert.Equal(t, int64(1), totals.DeliveredAfterRetry)
	require.NotNil(t, totals.SuccessRate)
	assert.InDelta(t, 2.0/3.0, *totals.SuccessRate, 0.0001)
	require.NotNil(t, totals.P95DurationMS)
	assert.InDelta(t, 840, *totals.P95DurationMS, 0.5)
	assert.Equal(t, int64(2), totals.Backlog)

	events, err := store.Repos.Overview.EventCount(ctx, projectID, from, to)
	require.NoError(t, err)
	assert.Equal(t, int64(5), events)

	statusCounts, err := store.Repos.Overview.StatusCounts(ctx, projectID, from, to)
	require.NoError(t, err)
	assert.Equal(t, model.OverviewStatusCounts{All: 5, NeedsReplay: 1, Retrying: 1, InFlight: 1, Delivered: 2}, statusCounts)

	daily, err := store.Repos.Overview.DailySeries(ctx, projectID, from, to)
	require.NoError(t, err)
	var dailyTotal int64
	for _, point := range daily {
		dailyTotal += point.Count
		assert.NotEmpty(t, point.Date)
		assert.NotEmpty(t, point.EndpointURL)
	}
	assert.Equal(t, int64(5), dailyTotal)

	endpointStats, err := store.Repos.Overview.EndpointStats(ctx, projectID, from, to)
	require.NoError(t, err)
	require.Len(t, endpointStats, 5)
	var statsTotal int64
	for _, stat := range endpointStats {
		statsTotal += stat.Deliveries
	}
	assert.Equal(t, int64(5), statsTotal)

	attention, err := store.Repos.Overview.NeedsAttention(ctx, projectID, from, to, 5)
	require.NoError(t, err)
	require.Len(t, attention, 1)
	assert.Equal(t, failed.ID, attention[0].ID)
	assert.Equal(t, "order.cancelled", attention[0].EventType)
	assert.NotEmpty(t, attention[0].EndpointURL)
	require.NotNil(t, attention[0].LastError)
	assert.Equal(t, failureReason, *attention[0].LastError)

	// The lower bound is inclusive: only the delivery created exactly at from.
	lower, err := store.Repos.Overview.Summary(ctx, projectID, from, from.Add(time.Second))
	require.NoError(t, err)
	assert.Equal(t, int64(1), lower.Deliveries)

	// The upper bound is exclusive: the delivery created exactly at to is out.
	upper, err := store.Repos.Overview.Summary(ctx, projectID, to.Add(-time.Second), to)
	require.NoError(t, err)
	assert.Equal(t, int64(0), upper.Deliveries)

	// A range with only an in flight delivery has no denominator and no p95.
	retryWindow, err := store.Repos.Overview.Summary(ctx, projectID, from.Add(3*time.Hour), from.Add(4*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(1), retryWindow.Deliveries)
	assert.Nil(t, retryWindow.SuccessRate)
	assert.Nil(t, retryWindow.P95DurationMS)

	// Deliveries outside the range do not leak into the totals.
	assert.NotEqual(t, atTo.ID, uuid.Nil)
	assert.NotEqual(t, beforeFrom.ID, uuid.Nil)
	assert.NotEqual(t, previous.ID, uuid.Nil)
	assert.NotEqual(t, retrying.ID, uuid.Nil)
	assert.NotEqual(t, pending.ID, uuid.Nil)
	assert.Equal(t, span, to.Sub(from))
}
