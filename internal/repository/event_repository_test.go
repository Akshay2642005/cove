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

func TestEventRepositoryCreateWithDeliveriesSelectsEnabledSubscribedEndpoints(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_event_select"
	eventType := "order.created"

	matching := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, matching.ID, eventType)

	otherType := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, otherType.ID, "payment.completed")

	disabled := seedEndpoint(t, store.Repos, userID, false)
	seedSubscription(t, store.Repos, disabled.ID, eventType)

	otherUser := seedEndpoint(t, store.Repos, userID+"_other", true)
	seedSubscription(t, store.Repos, otherUser.ID, eventType)

	// Enabled, same user, but not subscribed to this event type.
	seedEndpoint(t, store.Repos, userID, true)

	payload := []byte(`{"order_id":"order_123","amount":1499,"note":"Zürich \"quoted\"","ok":true}`)
	event := newEvent(seedProject(t, store.Repos, userID), eventType, "event-select-1", time.Now().UTC())
	event.Payload = payload
	event.RequestHash = "sha256:select-1"

	created, err := store.Repos.Event.CreateWithDeliveries(ctx, event)
	require.NoError(t, err)
	assert.Equal(t, 1, created)

	stored, err := store.Repos.Event.GetByID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, event.ID, stored.ID)
	assert.Equal(t, seedProject(t, store.Repos, userID), stored.ProjectID)
	assert.Equal(t, eventType, stored.EventType)
	assert.JSONEq(t, string(payload), string(stored.Payload))
	require.NotNil(t, stored.IdempotencyKey)
	assert.Equal(t, "event-select-1", *stored.IdempotencyKey)
	assert.Equal(t, "sha256:select-1", stored.RequestHash)

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	assert.Equal(t, event.ID, deliveries[0].EventID)
	assert.Equal(t, matching.ID, deliveries[0].EndpointID)
	assert.Equal(t, model.DeliveryStatusPending, deliveries[0].Status)

	count, err := store.Repos.Delivery.CountByEventID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestEventRepositoryCreateWithDeliveriesWithoutMatches(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	event := newEvent(seedProject(t, store.Repos, "user_event_no_match"), "order.created", "event-no-match-1", time.Now().UTC())

	created, err := store.Repos.Event.CreateWithDeliveries(ctx, event)
	require.NoError(t, err)
	assert.Equal(t, 0, created)

	stored, err := store.Repos.Event.GetByID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, event.ID, stored.ID)

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	assert.NotNil(t, deliveries)
	assert.Empty(t, deliveries)

	count, err := store.Repos.Delivery.CountByEventID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestEventRepositoryCreateWithDeliveriesCreatesOnePerEndpoint(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_event_multi"
	eventType := "order.created"

	first := seedEndpoint(t, store.Repos, userID, true)
	second := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, first.ID, eventType)
	seedSubscription(t, store.Repos, second.ID, eventType)

	event := newEvent(seedProject(t, store.Repos, userID), eventType, "event-multi-1", time.Now().UTC())
	created, err := store.Repos.Event.CreateWithDeliveries(ctx, event)
	require.NoError(t, err)
	assert.Equal(t, 2, created)

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 2)

	endpoints := make(map[uuid.UUID]bool, len(deliveries))
	for _, delivery := range deliveries {
		endpoints[delivery.EndpointID] = true
		assert.Equal(t, model.DeliveryStatusPending, delivery.Status)
	}
	assert.True(t, endpoints[first.ID])
	assert.True(t, endpoints[second.ID])
}

func TestEventRepositoryCreateWithDeliveriesRollsBackOnEventInsertFailure(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_event_rollback"
	eventType := "order.created"

	existing := seedEvent(t, store.Repos, userID, "duplicate-key")

	endpoint := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, endpoint.ID, eventType)

	// The same user and idempotency key collide on the unique index before any
	// delivery row is written.
	colliding := newEvent(seedProject(t, store.Repos, userID), eventType, "duplicate-key", time.Now().UTC())
	colliding.Payload = []byte(`{"collision":true}`)

	created, err := store.Repos.Event.CreateWithDeliveries(ctx, colliding)
	require.Error(t, err)
	assert.Equal(t, 0, created)

	events, total, err := store.Repos.Event.ListByProject(ctx, seedProject(t, store.Repos, userID), "", 100, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, events, 1)
	assert.Equal(t, existing.ID, events[0].ID)

	count, err := store.Repos.Delivery.CountByEventID(ctx, existing.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestEventRepositoryGetByUserAndIdempotencyKey(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	event := seedEvent(t, store.Repos, "user_event_idem", "idem-key-1")

	got, err := store.Repos.Event.GetByProjectAndIdempotencyKey(ctx, seedProject(t, store.Repos, "user_event_idem"), "idem-key-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, event.ID, got.ID)
	assert.Equal(t, "order.created", got.EventType)

	_, err = store.Repos.Event.GetByProjectAndIdempotencyKey(ctx, seedProject(t, store.Repos, "user_event_idem_other"), "idem-key-1")
	require.Error(t, err)
	require.ErrorIs(t, err, repository.ErrEventNotFound)

	_, err = store.Repos.Event.GetByProjectAndIdempotencyKey(ctx, seedProject(t, store.Repos, "user_event_idem"), "missing-key")
	require.Error(t, err)
	require.ErrorIs(t, err, repository.ErrEventNotFound)
}

func TestEventRepositoryListFiltersPaginatesAndOrders(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_event_list"
	base := time.Now().UTC().Add(-time.Hour)

	oldest := seedEventAt(t, store.Repos, seedProject(t, store.Repos, userID), "order.created", "list-1", base)
	middle := seedEventAt(t, store.Repos, seedProject(t, store.Repos, userID), "order.updated", "list-2", base.Add(time.Second))
	newest := seedEventAt(t, store.Repos, seedProject(t, store.Repos, userID), "order.created", "list-3", base.Add(2*time.Second))
	seedEventAt(t, store.Repos, seedProject(t, store.Repos, userID+"_other"), "order.created", "list-other", base.Add(3*time.Second))

	page1, total, err := store.Repos.Event.ListByProject(ctx, seedProject(t, store.Repos, userID), "", 2, 0)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	require.Len(t, page1, 2)
	assert.Equal(t, newest.ID, page1[0].ID)
	assert.Equal(t, middle.ID, page1[1].ID)
	assert.Nil(t, page1[0].Payload, "listings must not load the payload")

	page2, total, err := store.Repos.Event.ListByProject(ctx, seedProject(t, store.Repos, userID), "", 2, 2)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	require.Len(t, page2, 1)
	assert.Equal(t, oldest.ID, page2[0].ID)

	filtered, total, err := store.Repos.Event.ListByProject(ctx, seedProject(t, store.Repos, userID), "order.created", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, total)
	require.Len(t, filtered, 2)
	assert.Equal(t, newest.ID, filtered[0].ID)
	assert.Equal(t, oldest.ID, filtered[1].ID)
	for _, event := range filtered {
		assert.Equal(t, "order.created", event.EventType)
		assert.Equal(t, seedProject(t, store.Repos, userID), event.ProjectID)
	}
}

func TestEventRepositoryListReturnsEmptySlice(t *testing.T) {
	store := newTestStore(t)

	events, total, err := store.Repos.Event.ListByProject(context.Background(), seedProject(t, store.Repos, "user_without_events"), "", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.NotNil(t, events)
	assert.Empty(t, events)
}

func TestEventRepositoryGetByIDNotFound(t *testing.T) {
	store := newTestStore(t)

	_, err := store.Repos.Event.GetByID(context.Background(), uuid.New())
	require.Error(t, err)
	require.ErrorIs(t, err, repository.ErrEventNotFound)
}
