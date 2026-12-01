package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
	"backend/internal/repository"
)

func markFailed(t *testing.T, store *testStore, deliveryID uuid.UUID) {
	t.Helper()
	_, err := store.DB.Pool.Exec(context.Background(), `UPDATE deliveries SET status='failed' WHERE id=$1`, deliveryID)
	require.NoError(t, err)
}

func TestDeliveryRepo_ListByProject_StatusFilter(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "list-status-owner")

	d1 := seedDelivery(t, store, projectID, "status.one")
	d2 := seedDelivery(t, store, projectID, "status.two")
	markFailed(t, store, d2.ID)

	deliveries, total, err := store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{Status: model.DeliveryStatusFailed})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, deliveries, 1)
	assert.Equal(t, d2.ID, deliveries[0].ID)

	// pending filter
	deliveries, total, err = store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{Status: model.DeliveryStatusPending})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, deliveries, 1)
	assert.Equal(t, d1.ID, deliveries[0].ID)
}

func TestDeliveryRepo_ListByProject_EndpointAndEventFilters(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "list-filter-owner")

	delivery := seedDelivery(t, store, projectID, "filter.event")

	deliveries, total, err := store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{EndpointID: &delivery.EndpointID})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, deliveries, 1)

	deliveries, total, err = store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{EventID: &delivery.EventID})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, deliveries, 1)

	// non-matching endpoint
	other := uuid.New()
	deliveries, total, err = store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{EndpointID: &other})
	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.Empty(t, deliveries)
}

func TestDeliveryRepo_ListByProject_Pagination(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "page-owner")

	for range 5 {
		seedDelivery(t, store, projectID, "page.event."+uuid.NewString())
	}

	page1, total, err := store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{Limit: 2, Offset: 0})
	require.NoError(t, err)
	assert.Equal(t, 5, total)
	require.Len(t, page1, 2)

	page2, _, err := store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{Limit: 2, Offset: 2})
	require.NoError(t, err)
	require.Len(t, page2, 2)
	assert.NotEqual(t, page1[0].ID, page2[0].ID)
}

func TestDeliveryRepo_ListByProject_JoinsEventAndEndpoint(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "list-join-owner")

	delivery := seedDelivery(t, store, projectID, "join.event")

	deliveries, total, err := store.Repos.Delivery.ListByProject(ctx, projectID, model.DeliveryListFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, deliveries, 1)
	assert.Equal(t, "join.event", deliveries[0].EventType)
	assert.NotEmpty(t, deliveries[0].EndpointURL)

	got, err := store.Repos.Delivery.GetByIDAndProject(ctx, delivery.ID, projectID)
	require.NoError(t, err)
	assert.Equal(t, "join.event", got.EventType)
	assert.Equal(t, deliveries[0].EndpointURL, got.EndpointURL)
}

func TestDeliveryRepo_GetByIDAndProject_Ownership(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	ownerA := seedProject(t, store.Repos, "owner-a")
	ownerB := seedProject(t, store.Repos, "owner-b")

	delivery := seedDelivery(t, store, ownerA, "own.event")

	got, err := store.Repos.Delivery.GetByIDAndProject(ctx, delivery.ID, ownerA)
	require.NoError(t, err)
	assert.Equal(t, delivery.ID, got.ID)

	_, err = store.Repos.Delivery.GetByIDAndProject(ctx, delivery.ID, ownerB)
	assert.ErrorIs(t, err, repository.ErrDeliveryNotFound)
}

func TestDeliveryRepo_Replay_CreatesNewDeliveryOutboxAudit(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "replay-create-owner")

	delivery := seedDelivery(t, store, projectID, "replay.event")
	markFailed(t, store, delivery.ID)

	user, err := store.Repos.User.EnsureByExternalID(ctx, "replay-create-owner", nil)
	require.NoError(t, err)

	newID, err := store.Repos.Delivery.ScheduleReplay(ctx, delivery.ID, projectID, user.ID)
	require.NoError(t, err)

	// original unchanged
	orig, err := store.Repos.Delivery.GetByIDAndProject(ctx, delivery.ID, projectID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusFailed, orig.Status)

	// new delivery pending with replay_of set
	newDel, err := store.Repos.Delivery.GetByIDAndProject(ctx, newID, projectID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusPending, newDel.Status)
	assert.NotNil(t, newDel.ReplayOfDeliveryID)
	assert.Equal(t, delivery.ID, *newDel.ReplayOfDeliveryID)

	// outbox row exists for new delivery
	msgs, err := store.Repos.Outbox.ClaimPending(ctx, 10, time.Minute)
	require.NoError(t, err)
	found := false
	for _, m := range msgs {
		if m.AggregateID == newID {
			found = true
		}
	}
	assert.True(t, found)

	// audit row
	var cnt int
	err = store.DB.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM delivery_replays WHERE original_delivery_id=$1`, delivery.ID).Scan(&cnt)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
}

func TestDeliveryRepo_Replay_RejectsNonFailed(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "replay-nonfailed-owner")

	delivery := seedDelivery(t, store, projectID, "nf.event")
	// leave pending

	user, _ := store.Repos.User.EnsureByExternalID(ctx, "replay-nonfailed-owner", nil)

	_, err := store.Repos.Delivery.ScheduleReplay(ctx, delivery.ID, projectID, user.ID)
	assert.ErrorIs(t, err, repository.ErrDeliveryNotFailed)
}

func TestDeliveryRepo_Replay_RejectsDuplicate(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "replay-dup-owner")

	delivery := seedDelivery(t, store, projectID, "dup.event")
	markFailed(t, store, delivery.ID)

	user, _ := store.Repos.User.EnsureByExternalID(ctx, "replay-dup-owner", nil)

	_, err := store.Repos.Delivery.ScheduleReplay(ctx, delivery.ID, projectID, user.ID)
	require.NoError(t, err)

	_, err = store.Repos.Delivery.ScheduleReplay(ctx, delivery.ID, projectID, user.ID)
	assert.ErrorIs(t, err, repository.ErrReplayAlreadyScheduled)
}

func TestDeliveryRepo_Replay_PreservesOriginalAttempts(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	projectID := seedProject(t, store.Repos, "replay-preserve-owner")

	delivery := seedDelivery(t, store, projectID, "preserve.event")
	markFailed(t, store, delivery.ID)

	user, _ := store.Repos.User.EnsureByExternalID(ctx, "replay-preserve-owner", nil)
	_, err := store.Repos.Delivery.ScheduleReplay(ctx, delivery.ID, projectID, user.ID)
	require.NoError(t, err)

	attempts, err := store.Repos.Delivery.ListAttempts(ctx, delivery.ID)
	require.NoError(t, err)
	assert.Empty(t, attempts)
}
