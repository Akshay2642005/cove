package service_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func TestSubscriptionManagement(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	created, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created", "order.updated"},
	})
	require.NoError(t, err)
	require.Len(t, created, 2)
	assert.Equal(t, "order.created", created[0].EventType)
	assert.Equal(t, "order.updated", created[1].EventType)

	listed, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Len(t, listed, 2)

	replaced, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created", "payment.completed", "order.created"},
	})
	require.NoError(t, err)
	require.Len(t, replaced, 2)
	assert.Equal(t, "order.created", replaced[0].EventType)
	assert.Equal(t, "payment.completed", replaced[1].EventType)

	require.NoError(t, env.subscriptions.Delete(env.ctx, endpoint.ID, replaced[0].ID))

	remaining, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	require.Len(t, remaining, 1)
	assert.Equal(t, "payment.completed", remaining[0].EventType)

	err = env.subscriptions.Delete(env.ctx, endpoint.ID, replaced[0].ID)
	assertStatus(t, err, http.StatusNotFound)
}

func TestSubscriptionsRejectCrossUserAccess(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	_, err := env.subscriptions.Replace(projectContext("user_2", uuid.New().String()), endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created"},
	})
	assertStatus(t, err, http.StatusNotFound)

	_, err = env.subscriptions.List(projectContext("user_2", uuid.New().String()), endpoint.ID)
	assertStatus(t, err, http.StatusNotFound)

	err = env.subscriptions.Delete(projectContext("user_2", uuid.New().String()), endpoint.ID, uuid.New())
	assertStatus(t, err, http.StatusNotFound)

	// Nothing was created by the rejected replace.
	listed, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Empty(t, listed)
}

func TestSubscriptionsRejectUnknownEndpoint(t *testing.T) {
	env := setupServiceEnv(t)

	_, err := env.subscriptions.Replace(env.ctx, uuid.New(), model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created"},
	})
	assertStatus(t, err, http.StatusNotFound)

	_, err = env.subscriptions.List(env.ctx, uuid.New())
	assertStatus(t, err, http.StatusNotFound)

	err = env.subscriptions.Delete(env.ctx, uuid.New(), uuid.New())
	assertStatus(t, err, http.StatusNotFound)
}

func TestSubscriptionChangeDoesNotDeleteHistory(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created")

	resp := ingest(t, env, "history-1", "order.created", `{"order_id":"order_123"}`)
	require.Equal(t, 1, resp.DeliveriesCreated)

	_, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{})
	require.NoError(t, err)

	deliveries, err := env.repos.Delivery.ListByEventID(context.Background(), resp.ID)
	require.NoError(t, err)
	assert.Len(t, deliveries, 1)

	detail, err := env.events.GetByID(env.ctx, resp.ID)
	require.NoError(t, err)
	assert.Len(t, detail.Deliveries, 1)
}

func TestSubscriptionReplaceIsIdempotentForDuplicates(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	first, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created"},
	})
	require.NoError(t, err)

	second, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created"},
	})
	require.NoError(t, err)

	require.Len(t, first, 1)
	require.Len(t, second, 1)
	assert.Equal(t, first[0].ID, second[0].ID)
	assert.Equal(t, first[0].EndpointID, second[0].EndpointID)
}

func TestSubscriptionReplaceNormalizesOrderAndDedupes(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	replaced, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{
			"zeta.event",
			"alpha.event",
			"  zeta.event  ",
			"beta.event",
			"alpha.event",
		},
	})
	require.NoError(t, err)

	require.Len(t, replaced, 3)
	assert.Equal(t, "alpha.event", replaced[0].EventType)
	assert.Equal(t, "beta.event", replaced[1].EventType)
	assert.Equal(t, "zeta.event", replaced[2].EventType)

	listed, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	require.Len(t, listed, 3)
	assert.Equal(t, replaced[0].ID, listed[0].ID)
	assert.Equal(t, replaced[2].ID, listed[2].ID)
}

func TestSubscriptionReplaceWithEmptyListClears(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created", "order.updated")

	cleared, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{})
	require.NoError(t, err)
	assert.Empty(t, cleared)

	listed, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Empty(t, listed)
}

func TestSubscriptionReplaceRejectsInvalidEventTypes(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	invalidSets := [][]string{
		{"order.created", "has space"},
		{"order.created", ".leading"},
		{"order.created", "slash/type"},
		{"order.created", ""},
	}
	for i, eventTypes := range invalidSets {
		_, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{EventTypes: eventTypes})
		assertStatus(t, err, http.StatusBadRequest)

		listed, listErr := env.subscriptions.List(env.ctx, endpoint.ID)
		require.NoError(t, listErr)
		assert.Empty(t, listed, "invalid set %d must not partially apply", i)
	}
}

func TestSubscriptionReplaceRejectsMoreThanMaxEntries(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	eventTypes := make([]string, 0, model.MaxSubscriptionsPerEndpoint+1)
	for i := 0; i <= model.MaxSubscriptionsPerEndpoint; i++ {
		eventTypes = append(eventTypes, fmt.Sprintf("event.type.%d", i))
	}
	require.Len(t, eventTypes, model.MaxSubscriptionsPerEndpoint+1)

	_, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{EventTypes: eventTypes})
	assertStatus(t, err, http.StatusBadRequest)

	listed, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Empty(t, listed)

	atLimit := eventTypes[:model.MaxSubscriptionsPerEndpoint]
	replaced, err := env.subscriptions.Replace(env.ctx, endpoint.ID, model.SetSubscriptionsRequest{EventTypes: atLimit})
	require.NoError(t, err)
	assert.Len(t, replaced, model.MaxSubscriptionsPerEndpoint)
}

func TestSubscriptionDeleteKeepsOtherSubscriptions(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created", "order.updated", "order.deleted")

	listed, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	require.Len(t, listed, 3)

	require.NoError(t, env.subscriptions.Delete(env.ctx, endpoint.ID, listed[1].ID))

	remaining, err := env.subscriptions.List(env.ctx, endpoint.ID)
	require.NoError(t, err)
	require.Len(t, remaining, 2)
	assert.Equal(t, "order.created", remaining[0].EventType)
	assert.Equal(t, "order.updated", remaining[1].EventType)

	// A subscription id belonging to another endpoint is not found.
	other := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, other.ID, "order.created")
	otherSubs, err := env.subscriptions.List(env.ctx, other.ID)
	require.NoError(t, err)
	require.Len(t, otherSubs, 1)
	err = env.subscriptions.Delete(env.ctx, endpoint.ID, otherSubs[0].ID)
	assertStatus(t, err, http.StatusNotFound)

	stillThere, err := env.subscriptions.List(env.ctx, other.ID)
	require.NoError(t, err)
	assert.Len(t, stillThere, 1)
}
