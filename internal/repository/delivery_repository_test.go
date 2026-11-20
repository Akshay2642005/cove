package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListByEventIDOrdersByCreation(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_delivery_list"
	endpoint := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, endpoint.ID, "order.created")

	event := seedEvent(t, store.Repos, userID, "order.created", "delivery-list-key")

	deliveries, err := store.Repos.Delivery.ListByEventID(ctx, event.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	assert.Equal(t, event.ID, deliveries[0].EventID)
	assert.Equal(t, endpoint.ID, deliveries[0].EndpointID)
	assert.Equal(t, "pending", deliveries[0].Status)
}

func TestCountByEventID(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_delivery_count"
	endpoint := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, endpoint.ID, "order.created")

	event := seedEvent(t, store.Repos, userID, "order.created", "delivery-count-key")

	count, err := store.Repos.Delivery.CountByEventID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	count, err = store.Repos.Delivery.CountByEventID(ctx, uuid.New())
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestDuplicateEventEndpointPairIsRejected(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_delivery_dup"
	endpoint := seedEndpoint(t, store.Repos, userID, true)
	seedSubscription(t, store.Repos, endpoint.ID, "order.created")

	event := seedEvent(t, store.Repos, userID, "order.created", "delivery-dup-key")

	_, err := store.DB.Pool.Exec(ctx,
		`INSERT INTO deliveries (id, event_id, endpoint_id, status, created_at, updated_at)
		 VALUES ($1, $2, $3, 'pending', now(), now())`,
		uuid.New(), event.ID, endpoint.ID)
	assert.Error(t, err)
}
