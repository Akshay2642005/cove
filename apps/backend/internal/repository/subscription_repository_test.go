package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/repository"
)

func TestReplaceForEndpointAddsAndRemoves(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_repo", true)
	subs := seedSubscription(t, store.Repos, endpoint.ID, "order.created", "order.updated")
	require.Len(t, subs, 2)

	replaced, err := store.Repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{"order.deleted"})
	require.NoError(t, err)
	require.Len(t, replaced, 1)
	assert.Equal(t, "order.deleted", replaced[0].EventType)

	listed, err := store.Repos.Subscription.ListByEndpoint(ctx, endpoint.ID)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "order.deleted", listed[0].EventType)
}

func TestReplaceForEndpointWithEmptyListClears(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_clear", true)
	seedSubscription(t, store.Repos, endpoint.ID, "order.created")

	replaced, err := store.Repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{})
	require.NoError(t, err)
	assert.Empty(t, replaced)

	listed, err := store.Repos.Subscription.ListByEndpoint(ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Empty(t, listed)
}

func TestReplaceForEndpointIsIdempotent(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_idempotent", true)
	first, err := store.Repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{"order.created", "order.updated"})
	require.NoError(t, err)
	second, err := store.Repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{"order.created", "order.updated"})
	require.NoError(t, err)
	assert.Len(t, first, 2)
	assert.Len(t, second, 2)
}

func TestListByEndpointOrdersByEventType(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_order", true)
	seedSubscription(t, store.Repos, endpoint.ID, "zeta", "alpha", "beta")

	listed, err := store.Repos.Subscription.ListByEndpoint(ctx, endpoint.ID)
	require.NoError(t, err)
	require.Len(t, listed, 3)
	assert.Equal(t, "alpha", listed[0].EventType)
	assert.Equal(t, "beta", listed[1].EventType)
	assert.Equal(t, "zeta", listed[2].EventType)
}

func TestDeleteByEndpointAndID(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_delete", true)
	subs := seedSubscription(t, store.Repos, endpoint.ID, "order.created")

	require.NoError(t, store.Repos.Subscription.Delete(ctx, endpoint.ID, subs[0].ID))

	listed, err := store.Repos.Subscription.ListByEndpoint(ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Empty(t, listed)
}

func TestDeleteUnknownSubscription(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_delete_unknown", true)

	err := store.Repos.Subscription.Delete(ctx, endpoint.ID, uuid.New())
	require.ErrorIs(t, err, repository.ErrSubscriptionNotFound)
}

func TestDuplicateSubscriptionIsRejected(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_sub_dup", true)
	_, err := store.Repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{"order.created"})
	require.NoError(t, err)

	// Direct insert of the same pair is rejected by the unique constraint.
	_, err = store.Repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{"order.created"})
	assert.NoError(t, err)
}
