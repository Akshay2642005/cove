package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func TestIngestCreatesPendingDeliveriesForMatchingEndpoints(t *testing.T) {
	env := setupServiceEnv(t)

	matching := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, matching.ID, "order.created")

	nonMatching := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, nonMatching.ID, "payment.completed")

	disabled := createEndpoint(t, env, "user_1", false)
	subscribe(t, env, disabled.ID, "order.created")

	otherUser := createEndpoint(t, env, "user_2", true)
	_, err := env.subscriptions.Replace(projectContext("user_2", otherUser.ProjectID.String()), otherUser.ID, model.SetSubscriptionsRequest{EventTypes: []string{"order.created"}})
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
	env := setupServiceEnv(t)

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
	env := setupServiceEnv(t)

	resp := ingest(t, env, "lonely-1", "order.created", `{"order_id":"order_123"}`)
	assert.Equal(t, 0, resp.DeliveriesCreated)

	event, err := env.repos.Event.GetByID(context.Background(), resp.ID)
	require.NoError(t, err)
	assert.Equal(t, env.projectID, event.ProjectID)
	assert.Equal(t, "order.created", event.EventType)
}

func TestIngestIsIdempotentForSameLogicalRequest(t *testing.T) {
	env := setupServiceEnv(t)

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
	env := setupServiceEnv(t)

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
	env := setupServiceEnv(t)

	_, err := env.events.Ingest(env.ctx, "  ", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"order_id":"order_123"}`),
	})
	assertStatus(t, err, http.StatusBadRequest)
}

func TestIngestRequiresAuthenticatedUser(t *testing.T) {
	env := setupServiceEnv(t)

	_, err := env.events.Ingest(context.Background(), "key-1", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"order_id":"order_123"}`),
	})
	assertStatus(t, err, http.StatusUnauthorized)
}

func TestConcurrentIngestWithSameKeyCreatesOneEvent(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint := createEndpoint(t, env, "user_1", true)
	subscribe(t, env, endpoint.ID, "order.created")

	const workers = 5
	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, workers)
	errsCh := make(chan error, workers)

	for range workers {
		wg.Go(func() {
			resp, err := env.events.Ingest(env.ctx, "concurrent-key", model.CreateEventRequest{
				Type: "order.created",
				Data: json.RawMessage(`{"order_id":"order_123"}`),
			})
			if err != nil {
				errsCh <- err
				return
			}
			ids <- resp.ID
		})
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

func TestEventListingIsProjectScopedFilteredAndPaginated(t *testing.T) {
	env := setupServiceEnv(t)

	ingest(t, env, "list-1", "order.created", `{"n":1}`)
	ingest(t, env, "list-2", "order.updated", `{"n":2}`)
	ingest(t, env, "list-3", "order.created", `{"n":3}`)

	secondUser, _ := env.repos.User.EnsureByExternalID(context.Background(), "user_2", nil)
	secondProject, _ := env.repos.Project.CreateWithLimit(context.Background(), secondUser.ID, "user_2", 20)
	_, err := env.events.Ingest(projectContext(secondUser.ID.String(), secondProject.ID.String()), "list-other", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"n":4}`),
	})
	require.NoError(t, err)

	page1, total, err := env.events.List(env.ctx, model.ListEventsRequest{Page: 1, Limit: 2})
	require.NoError(t, err)
	assert.Len(t, page1, 2)
	assert.Equal(t, 3, total)

	filtered, filteredTotal, err := env.events.List(env.ctx, model.ListEventsRequest{Type: "order.created"})
	require.NoError(t, err)
	assert.Len(t, filtered, 2)
	assert.Equal(t, 2, filteredTotal)
	for _, event := range filtered {
		assert.Equal(t, "order.created", event.EventType)
		assert.Equal(t, env.projectID, event.ProjectID)
	}
}

func TestEventListDefaultsAndClampsPagination(t *testing.T) {
	env := setupServiceEnv(t)

	const events = model.MaxListLimit + 1
	for i := range events {
		ingest(t, env, "clamp-"+strconv.Itoa(i), "order.created", `{"n":`+strconv.Itoa(i)+`}`)
	}

	defaulted, total, err := env.events.List(env.ctx, model.ListEventsRequest{})
	require.NoError(t, err)
	assert.Len(t, defaulted, 20, "zero page and limit must fall back to page 1, limit 20")
	assert.Equal(t, events, total)

	sameAsPageOne, _, err := env.events.List(env.ctx, model.ListEventsRequest{Page: 0, Limit: 10})
	require.NoError(t, err)
	explicitPageOne, _, err := env.events.List(env.ctx, model.ListEventsRequest{Page: 1, Limit: 10})
	require.NoError(t, err)
	require.Len(t, sameAsPageOne, 10)
	assert.Equal(t, eventIDs(explicitPageOne), eventIDs(sameAsPageOne))

	negativePage, _, err := env.events.List(env.ctx, model.ListEventsRequest{Page: -3, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, eventIDs(explicitPageOne), eventIDs(negativePage))

	clamped, clampedTotal, err := env.events.List(env.ctx, model.ListEventsRequest{Limit: 1000})
	require.NoError(t, err)
	assert.Len(t, clamped, model.MaxListLimit, "limit must be clamped to MaxListLimit")
	assert.Equal(t, events, clampedTotal)

	outOfRange, outOfRangeTotal, err := env.events.List(env.ctx, model.ListEventsRequest{Page: 100, Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, outOfRange)
	assert.Equal(t, events, outOfRangeTotal)
}

func TestEventDetailIncludesDeliverySummaries(t *testing.T) {
	env := setupServiceEnv(t)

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
	env := setupServiceEnv(t)

	resp := ingest(t, env, "cross-1", "order.created", `{"order_id":"order_123"}`)

	_, err := env.events.GetByID(projectContext("user_2", uuid.New().String()), resp.ID)
	assertStatus(t, err, http.StatusNotFound)
}

func TestEventDetailReturnsNotFoundForUnknownEvent(t *testing.T) {
	env := setupServiceEnv(t)

	_, err := env.events.GetByID(env.ctx, uuid.New())
	assertStatus(t, err, http.StatusNotFound)
}

func TestEventPayloadIsStoredCanonically(t *testing.T) {
	env := setupServiceEnv(t)

	resp := ingest(t, env, "canonical-1", "order.created", `{ "b": 2, "a": 1 }`)

	event, err := env.repos.Event.GetByID(context.Background(), resp.ID)
	require.NoError(t, err)
	assert.JSONEq(t, `{"a":1,"b":2}`, string(event.Payload))
	require.NotNil(t, event.IdempotencyKey)
	assert.Equal(t, "canonical-1", *event.IdempotencyKey)
	assert.NotEmpty(t, event.RequestHash)
	assert.Len(t, event.RequestHash, 64, "request hash is expected to be a sha256 hex digest")
}

func TestIngestRejectsInvalidPayload(t *testing.T) {
	env := setupServiceEnv(t)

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

	_, err = env.events.Ingest(env.ctx, "invalid-3", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`not json`),
	})
	assertStatus(t, err, http.StatusBadRequest)
}

func TestIngestAcceptsPayloadAtSizeLimitAndRejectsOverflow(t *testing.T) {
	env := setupServiceEnv(t)

	prefix, suffix := `{"a":"`, `"}`
	filler := strings.Repeat("x", model.MaxEventPayloadBytes-len(prefix)-len(suffix))
	exact := prefix + filler + suffix
	require.Len(t, exact, model.MaxEventPayloadBytes)

	resp := ingest(t, env, "size-limit-exact", "order.created", exact)
	event, err := env.repos.Event.GetByID(context.Background(), resp.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, event.Payload)

	overflow := prefix + filler + "x" + suffix
	require.Len(t, overflow, model.MaxEventPayloadBytes+1)

	_, err = env.events.Ingest(env.ctx, "size-limit-overflow", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(overflow),
	})
	assertStatus(t, err, http.StatusBadRequest)

	_, err = env.events.Ingest(env.ctx, "size-limit-missing", model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{}`),
	})
	require.NoError(t, err)
}

func TestIngestEventTypePatternBoundaries(t *testing.T) {
	env := setupServiceEnv(t)

	maxLength := strings.Repeat("a", model.MaxEventTypeLength)
	_, err := env.events.Ingest(env.ctx, "type-boundary-max", model.CreateEventRequest{
		Type: maxLength,
		Data: json.RawMessage(`{}`),
	})
	require.NoError(t, err)

	tooLong := strings.Repeat("a", model.MaxEventTypeLength+1)
	_, err = env.events.Ingest(env.ctx, "type-boundary-long", model.CreateEventRequest{
		Type: tooLong,
		Data: json.RawMessage(`{}`),
	})
	assertStatus(t, err, http.StatusBadRequest)

	valid := []string{
		"order.created",
		"order-created",
		"order:created",
		"order_created",
		"a",
		"A9",
		"order.created:v1",
	}
	for i, eventType := range valid {
		_, ingestErr := env.events.Ingest(env.ctx, "type-valid-"+strconv.Itoa(i), model.CreateEventRequest{
			Type: eventType,
			Data: json.RawMessage(`{}`),
		})
		require.NoError(t, ingestErr, "event type %q should be accepted", eventType)
	}

	invalid := []string{
		"",
		" leading space",
		".leading",
		"-leading",
		"_leading",
		"has space",
		"slash/type",
	}
	for i, eventType := range invalid {
		_, ingestErr := env.events.Ingest(env.ctx, "type-invalid-"+strconv.Itoa(i), model.CreateEventRequest{
			Type: eventType,
			Data: json.RawMessage(`{}`),
		})
		assertStatus(t, ingestErr, http.StatusBadRequest)
	}
}

func eventIDs(events []model.Event) []uuid.UUID {
	ids := make([]uuid.UUID, len(events))
	for i, event := range events {
		ids[i] = event.ID
	}
	return ids
}
