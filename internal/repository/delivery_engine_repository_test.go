package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
	"backend/internal/repository"
)

func TestCreateWithDeliveries_CreatesOutboxRows(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "outbox-owner")

	endpoint := newEndpoint(projectID, true, time.Now().UTC())
	require.NoError(t, store.Repos.Endpoint.Create(ctx, endpoint))
	seedSubscription(t, store.Repos, endpoint.ID, "outbox.event")

	event := newEvent(projectID, "outbox.event", "outbox-key", time.Now().UTC())
	created, err := store.Repos.Event.CreateWithDeliveries(ctx, event)
	require.NoError(t, err)
	require.Equal(t, 1, created)

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	assert.Equal(t, model.DeliveryStatusPending, deliveries[0].Status)
	assert.Equal(t, 0, deliveries[0].Attempts)

	messages, err := store.Repos.Outbox.ClaimPending(ctx, 10, time.Minute)
	require.NoError(t, err)
	require.Len(t, messages, 1)
	assert.Equal(t, deliveries[0].ID, messages[0].AggregateID)
	assert.Equal(t, model.OutboxMessageDeliveryRequested, messages[0].MessageType)
	assert.Equal(t, model.OutboxStatusProcessing, messages[0].Status)
}

func TestClaimForAttempt_IsAtomic(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "claim-owner")

	delivery := seedDelivery(t, store, projectID, "claim.event")

	claimed, err := store.Repos.Delivery.ClaimForAttempt(ctx, delivery.ID, 8)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusProcessing, claimed.Status)
	assert.Equal(t, 1, claimed.Attempts)

	_, err = store.Repos.Delivery.ClaimForAttempt(ctx, delivery.ID, 8)
	require.ErrorIs(t, err, repository.ErrDeliveryNotClaimable)

	execution, err := store.Repos.Delivery.GetExecution(ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, execution.Delivery.Attempts)
}

func TestClaimForAttempt_RejectsBeforeDueTime(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "due-owner")

	delivery := seedDelivery(t, store, projectID, "due.event")

	_, err := store.DB.Pool.Exec(ctx,
		`UPDATE deliveries SET status = 'retry_scheduled', next_attempt_at = now() + interval '1 hour' WHERE id = $1`,
		delivery.ID)
	require.NoError(t, err)

	_, err = store.Repos.Delivery.ClaimForAttempt(ctx, delivery.ID, 8)
	require.ErrorIs(t, err, repository.ErrDeliveryNotClaimable)
}

func TestDeliveryOutcome_PersistsAttemptAndRetryOutbox(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "retry-owner")

	delivery := seedDelivery(t, store, projectID, "retry.event")
	claimed, err := store.Repos.Delivery.ClaimForAttempt(ctx, delivery.ID, 8)
	require.NoError(t, err)

	code := 500
	next := time.Now().UTC().Add(5 * time.Second)

	err = store.Repos.Delivery.WithTx(ctx, func(tx pgx.Tx) error {
		if createErr := store.Repos.Delivery.CreateAttempt(ctx, tx, &model.DeliveryAttempt{
			ID:             uuid.New(),
			DeliveryID:     claimed.ID,
			AttemptNumber:  claimed.Attempts,
			ResponseStatus: &code,
			DurationMS:     12,
			AttemptedAt:    time.Now().UTC(),
		}); createErr != nil {
			return createErr
		}
		if schedErr := store.Repos.Delivery.MarkRetryScheduled(ctx, tx, claimed.ID, next, &code, "server error"); schedErr != nil {
			return schedErr
		}
		return store.Repos.Outbox.Enqueue(ctx, tx, &model.OutboxMessage{
			ID:          uuid.New(),
			AggregateID: claimed.ID,
			MessageType: model.OutboxMessageDeliveryRequested,
			Payload:     []byte(`{"delivery_id":"` + claimed.ID.String() + `"}`),
			Status:      model.OutboxStatusPending,
			AvailableAt: next,
			CreatedAt:   time.Now().UTC(),
		})
	})
	require.NoError(t, err)

	attempts, err := store.Repos.Delivery.ListAttempts(ctx, claimed.ID)
	require.NoError(t, err)
	require.Len(t, attempts, 1)
	assert.Equal(t, 1, attempts[0].AttemptNumber)
	require.NotNil(t, attempts[0].ResponseStatus)
	assert.Equal(t, 500, *attempts[0].ResponseStatus)

	updated, err := store.Repos.Delivery.GetExecution(ctx, claimed.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusRetryScheduled, updated.Delivery.Status)
	require.NotNil(t, updated.Delivery.LastResponseCode)
	assert.Equal(t, 500, *updated.Delivery.LastResponseCode)
	require.NotNil(t, updated.Delivery.NextAttemptAt)
}

func TestListStaleProcessing_FindsLeakedClaims(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "stale-owner")

	delivery := seedDelivery(t, store, projectID, "stale.event")
	_, err := store.Repos.Delivery.ClaimForAttempt(ctx, delivery.ID, 8)
	require.NoError(t, err)

	_, err = store.DB.Pool.Exec(ctx,
		`UPDATE deliveries SET updated_at = now() - interval '10 minutes' WHERE id = $1`,
		delivery.ID)
	require.NoError(t, err)

	stale, err := store.Repos.Delivery.ListStaleProcessing(ctx, time.Minute)
	require.NoError(t, err)
	require.Len(t, stale, 1)
	assert.Equal(t, delivery.ID, stale[0].ID)
}

// seedDelivery creates an event, an enabled endpoint, a subscription and the
// resulting pending delivery. It returns the delivery row.
func seedDelivery(t *testing.T, store *testStore, projectID uuid.UUID, eventType string) *model.Delivery {
	t.Helper()
	ctx := context.Background()

	endpoint := newEndpoint(projectID, true, time.Now().UTC())
	require.NoError(t, store.Repos.Endpoint.Create(ctx, endpoint))
	seedSubscription(t, store.Repos, endpoint.ID, eventType)

	event := newEvent(projectID, eventType, "key-"+uuid.NewString(), time.Now().UTC())
	_, err := store.Repos.Event.CreateWithDeliveries(ctx, event)
	require.NoError(t, err)

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)

	return &deliveries[0]
}
