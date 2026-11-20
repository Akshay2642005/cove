package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
	testutil "backend/internal/testing"
)

type phase02Env struct {
	ctx           context.Context
	repos         *repository.Repositories
	services      *service.Services
	events        *service.EventService
	subscriptions *service.SubscriptionService
}

func setupPhase02(t *testing.T) *phase02Env {
	t.Helper()

	_, srv, cleanup := testutil.SetupTest(t)
	t.Cleanup(cleanup)

	repos := repository.NewRepositories(srv)
	services, err := service.NewServices(srv, repos)
	require.NoError(t, err)

	ctx := propagation.WithPropagatedValues(context.Background(), &propagation.PropagatedValues{
		UserID: "user_1",
	})

	return &phase02Env{
		ctx:           ctx,
		repos:         repos,
		services:      services,
		events:        services.Event,
		subscriptions: services.Subscription,
	}
}

func userContext(userID string) context.Context {
	return propagation.WithPropagatedValues(context.Background(), &propagation.PropagatedValues{
		UserID: userID,
	})
}

func createEndpoint(t *testing.T, env *phase02Env, userID string, enabled bool) *model.Endpoint {
	t.Helper()

	now := time.Now().UTC()
	endpoint := &model.Endpoint{
		UserID:          userID,
		URL:             "https://example.com/webhook",
		SecretEncrypted: []byte("encrypted-secret"),
		Enabled:         enabled,
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: now},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: now},
		},
	}
	require.NoError(t, env.repos.Endpoint.Create(context.Background(), endpoint))
	return endpoint
}

func subscribe(t *testing.T, env *phase02Env, endpointID uuid.UUID, eventTypes ...string) {
	t.Helper()

	_, err := env.subscriptions.Replace(env.ctx, endpointID, model.SetSubscriptionsRequest{EventTypes: eventTypes})
	require.NoError(t, err)
}

func ingest(t *testing.T, env *phase02Env, key, eventType, payload string) *model.CreateEventResponse {
	t.Helper()

	resp, err := env.events.Ingest(env.ctx, key, model.CreateEventRequest{
		Type: eventType,
		Data: json.RawMessage(payload),
	})
	require.NoError(t, err)
	return resp
}

func assertStatus(t *testing.T, err error, status int) {
	t.Helper()

	require.Error(t, err)
	var httpErr *errs.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, status, httpErr.Status)
}

func TestIngestCreatesPendingDeliveriesForMatchingEndpoints(t *testing.T) {
	env := setupPhase02(t)

	matching := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, matching.ID, "order.created")

	nonMatching := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, nonMatching.ID, "payment.completed")

	disabled := createEndpoint(t, env, "user_1", false)
	subscribe(t, env, disabled.ID, "order.created")

	otherUser := createEndpoint(t, env, "user_2", true)
	_, err := env.subscriptions.Replace(userContext("user_2"), otherUser.ID, model.SetSubscriptionsRequest{EventTypes: []string{"order.created"}})
	require.NoError(t, err)

	unsubscribed := createEndpoint(t, env, "user_1", true)

	resp := ingest(t, env, "order-123-created", "order.created", `{"order_id":"order_123","amount":1499}`)

	assert.NotEqual(t, uuid.Nil, resp.ID)
	assert.Equal(t, "order.created", resp.Type)
	assert.Equal(t, 1, resp.DeliveriesCreated)

	deliveries, err := env.repos.Delivery.ListByEventID(context.Background(), resp.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	assert.Equal(t, matching.ID, deliveries[0].EndpointID)
	assert.Equal(t, model.DeliveryStatusPending, deliveries[0].Status)
	assert.NotEqual(t, nonMatching.ID, deliveries[0].EndpointID)
	assert.NotEqual(t, disabled.ID, deliveries[0].EndpointID)
	assert.NotEqual(t, otherUser.ID, deliveries[0].EndpointID)
	assert.NotEqual(t, unsubscribed.ID, deliveries[0].EndpointID)
}

func TestIngestCreatesOneDeliveryPerMatchingEndpoint(t *testing.T) {
	env := setupPhase02(t)

	first := createEndpoint(t, env, "user_1", true)
	second := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, first.ID, "order.created")
	subscribe(t, env, second.ID, "order.created")

	resp := ingest(t, env, "multi-1", "order.created", `{"order_id":"order_123"}`)
	assert.Equal(t, 2, resp.DeliveriesCreated)

	deliveries, err := env.repos.Delivery.ListByEventID(context.Background(), resp.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 2)

	endpointIDs := map[uuid.UUID]bool{}
	for _, delivery := range deliveries {
		endpointIDs[delivery.EndpointID] = true
		assert.Equal(t, model.DeliveryStatusPending, delivery.Status)
	}
	assert.True(t, endpointIDs[first.ID])
	assert.True(t, endpointIDs[second.ID])
}

func TestIngestWithoutMatchingEndpointsStillPersistsEvent(t *testing.T) {
	env := setupPhase02(t)

	resp := ingest(t, env, "lonely-1", "order.created", `{"order_id":"order_123"}`)
	assert.Equal(t, 0, resp.DeliveriesCreated)

	event, err := env.repos.Event.GetByID(context.Background(), resp.ID)
	require.NoError(t, err)
	assert.Equal(t, "user_1", event.UserID)
	assert.Equal(t, "order.created", event.EventType)
}

func TestIngestIsIdempotentForSameLogicalRequest(t *testing.T) {
	env := setupPhase02(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created")

	first := ingest(t, env, "order-123-created", "order.created", `{"order_id":"order_123","amount":1499}`)
	second := ingest(t, env, "order-123-created", "order.created", `{ "amount": 1499, "order_id": "order_123" }`)

	assert.Equal(t, first.ID, second.ID)
	assert.Equal(t, 1, second.DeliveriesCreated)

	deliveries, err := env.repos.Delivery.ListByEventID(context.Background(), first.ID)
	require.NoError(t, err)
	assert.Len(t, deliveries, 1)
}

func TestIngestRejectsSameKeyWithDifferentRequest(t *testing.T) {
	env := setupPhase02(t)

	_ = ingest(t, env, "order-123-created", "order.created", `{"order_id":"order_123"}`)

	_, err := env.events.Ingest(env.ctx, "order-123-created", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"order_id":"order_456"}`),
	})
	assertStatus(t, err, http.StatusConflict)

	_, err = env.events.Ingest(env.ctx, "order-123-created", model.CreateEventRequest{
		Type: "order.updated",
		Data: json.RawMessage(`{"order_id":"order_123"}`),
	})
	assertStatus(t, err, http.StatusConflict)
}

func TestIngestRequiresIdempotencyKey(t *testing.T) {
	env := setupPhase02(t)

	_, err := env.events.Ingest(env.ctx, "  ", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"order_id":"order_123"}`),
	})
	assertStatus(t, err, http.StatusBadRequest)
}

func TestIngestRequiresAuthenticatedUser(t *testing.T) {
	env := setupPhase02(t)

	_, err := env.events.Ingest(context.Background(), "key-1", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"order_id":"order_123"}`),
	})
	assertStatus(t, err, http.StatusUnauthorized)
}

func TestConcurrentIngestWithSameKeyCreatesOneEvent(t *testing.T) {
	env := setupPhase02(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created")

	const workers = 5
	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, workers)
	errsCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := env.events.Ingest(env.ctx, "concurrent-key", model.CreateEventRequest{
				Type: "order.created",
				Data: json.RawMessage(`{"order_id":"order_123"}`),
			})
			if err != nil {
				errsCh <- err
				return
			}
			ids <- resp.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errsCh)

	for err := range errsCh {
		require.NoError(t, err)
	}

	var eventID uuid.UUID
	count := 0
	for id := range ids {
		if eventID == uuid.Nil {
			eventID = id
		}
		assert.Equal(t, eventID, id)
		count++
	}
	assert.Equal(t, workers, count)

	deliveries, err := env.repos.Delivery.ListByEventID(context.Background(), eventID)
	require.NoError(t, err)
	assert.Len(t, deliveries, 1)
}

func TestSubscriptionManagement(t *testing.T) {
	env := setupPhase02(t)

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
	env := setupPhase02(t)

	endpoint := createEndpoint(t, env, "user_1", true)

	_, err := env.subscriptions.Replace(userContext("user_2"), endpoint.ID, model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created"},
	})
	assertStatus(t, err, http.StatusForbidden)

	_, err = env.subscriptions.List(userContext("user_2"), endpoint.ID)
	assertStatus(t, err, http.StatusForbidden)

	err = env.subscriptions.Delete(userContext("user_2"), endpoint.ID, uuid.New())
	assertStatus(t, err, http.StatusForbidden)
}

func TestSubscriptionsRejectUnknownEndpoint(t *testing.T) {
	env := setupPhase02(t)

	_, err := env.subscriptions.Replace(env.ctx, uuid.New(), model.SetSubscriptionsRequest{
		EventTypes: []string{"order.created"},
	})
	assertStatus(t, err, http.StatusNotFound)
}

func TestSubscriptionChangeDoesNotDeleteHistory(t *testing.T) {
	env := setupPhase02(t)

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

func TestEventListingIsProjectScopedFilteredAndPaginated(t *testing.T) {
	env := setupPhase02(t)

	ingest(t, env, "list-1", "order.created", `{"n":1}`)
	ingest(t, env, "list-2", "order.updated", `{"n":2}`)
	ingest(t, env, "list-3", "order.created", `{"n":3}`)

	_, err := env.events.Ingest(userContext("user_2"), "list-other", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"n":4}`),
	})
	require.NoError(t, err)

	page1, _, err := env.events.List(env.ctx, model.ListEventsRequest{Page: 1, Limit: 2})
	require.NoError(t, err)
	assert.Len(t, page1, 2)

	filtered, _, err := env.events.List(env.ctx, model.ListEventsRequest{Type: "order.created"})
	require.NoError(t, err)
	assert.Len(t, filtered, 2)
	for _, event := range filtered {
		assert.Equal(t, "order.created", event.EventType)
		assert.Equal(t, "user_1", event.UserID)
	}
}

func TestEventDetailIncludesDeliverySummaries(t *testing.T) {
	env := setupPhase02(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created")

	resp := ingest(t, env, "detail-1", "order.created", `{"order_id":"order_123"}`)

	detail, err := env.events.GetByID(env.ctx, resp.ID)
	require.NoError(t, err)
	assert.Equal(t, resp.ID, detail.ID)
	assert.JSONEq(t, `{"order_id":"order_123"}`, string(detail.Payload))
	require.Len(t, detail.Deliveries, 1)
	assert.Equal(t, endpoint.ID, detail.Deliveries[0].EndpointID)
	assert.Equal(t, model.DeliveryStatusPending, detail.Deliveries[0].Status)
	assert.NotEmpty(t, detail.Deliveries[0].ID)
}

func TestEventDetailRejectsCrossUserAccess(t *testing.T) {
	env := setupPhase02(t)

	resp := ingest(t, env, "cross-1", "order.created", `{"order_id":"order_123"}`)

	_, err := env.events.GetByID(userContext("user_2"), resp.ID)
	assertStatus(t, err, http.StatusForbidden)
}

func TestEventDetailReturnsNotFoundForUnknownEvent(t *testing.T) {
	env := setupPhase02(t)

	_, err := env.events.GetByID(env.ctx, uuid.New())
	assertStatus(t, err, http.StatusNotFound)
}

func TestEventPayloadIsStoredCanonically(t *testing.T) {
	env := setupPhase02(t)

	resp := ingest(t, env, "canonical-1", "order.created", `{ "b": 2, "a": 1 }`)

	event, err := env.repos.Event.GetByID(context.Background(), resp.ID)
	require.NoError(t, err)
	assert.JSONEq(t, `{"a":1,"b":2}`, string(event.Payload))
	require.NotNil(t, event.IdempotencyKey)
	assert.Equal(t, "canonical-1", *event.IdempotencyKey)
	assert.NotEmpty(t, event.RequestHash)
}

func TestIngestRejectsInvalidPayload(t *testing.T) {
	env := setupPhase02(t)

	_, err := env.events.Ingest(env.ctx, "invalid-1", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`[1,2,3]`),
	})
	assertStatus(t, err, http.StatusBadRequest)

	_, err = env.events.Ingest(env.ctx, "invalid-2", model.CreateEventRequest{
		Type: "",
		Data: json.RawMessage(`{}`),
	})
	assertStatus(t, err, http.StatusBadRequest)
}

func TestSubscriptionReplaceIsIdempotentForDuplicates(t *testing.T) {
	env := setupPhase02(t)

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
