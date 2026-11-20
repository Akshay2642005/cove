package handler_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func seedEventEndpoint(t *testing.T, env *handlerEnv, userID string) *model.Endpoint {
	t.Helper()
	ep := seedEndpoint(t, env, userID, true)
	seedSubscription(t, env, ep.ID, "order.created")
	return ep
}

func TestEventHandlerCreate(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_create"
	seedEventEndpoint(t, env, userID)

	body := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	req.Header.Set("Idempotency-Key", "key-create-1")
	c := newAuthedContext(t, env.echo, req, userID)
	err := env.api.Event.Create(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusAccepted, rec.Code)

	var resp model.CreateEventResponse
	decodeJSON(t, rec, &resp)
	assert.Equal(t, "order.created", resp.Type)
	assert.Equal(t, 1, resp.DeliveriesCreated)
	assert.NotEqual(t, uuid.Nil, resp.ID)
}

func TestEventHandlerCreateRequiresIdempotencyKey(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_nokey"
	seedEventEndpoint(t, env, userID)

	body := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	c := newAuthedContext(t, env.echo, req, userID)
	err := env.api.Event.Create(c)
	assertProblemStatus(t, err, http.StatusBadRequest)
}

func TestEventHandlerCreateIdempotent(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_idem"
	seedEventEndpoint(t, env, userID)

	body := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req1 := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	req1.Header.Set("Idempotency-Key", "key-idem")
	c1 := newAuthedContext(t, env.echo, req1, userID)
	require.NoError(t, env.api.Event.Create(c1))
	rec1 := responseRecorder(c1)
	var r1 model.CreateEventResponse
	decodeJSON(t, rec1, &r1)

	body2 := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req2 := newJSONRequest(http.MethodPost, "/api/v1/events", body2)
	req2.Header.Set("Idempotency-Key", "key-idem")
	c2 := newAuthedContext(t, env.echo, req2, userID)
	require.NoError(t, env.api.Event.Create(c2))
	rec2 := responseRecorder(c2)
	var r2 model.CreateEventResponse
	decodeJSON(t, rec2, &r2)

	assert.Equal(t, r1.ID, r2.ID)
	assert.Equal(t, 1, r2.DeliveriesCreated)
}

func TestEventHandlerCreateConflict(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_conflict"
	seedEventEndpoint(t, env, userID)

	body := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req1 := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	req1.Header.Set("Idempotency-Key", "key-conflict")
	c1 := newAuthedContext(t, env.echo, req1, userID)
	require.NoError(t, env.api.Event.Create(c1))

	body2 := `{"type":"order.created","data":{"order_id":"order_2"}}`
	req2 := newJSONRequest(http.MethodPost, "/api/v1/events", body2)
	req2.Header.Set("Idempotency-Key", "key-conflict")
	c2 := newAuthedContext(t, env.echo, req2, userID)
	err := env.api.Event.Create(c2)
	assertProblemStatus(t, err, http.StatusConflict)
}

func TestEventHandlerCreateInvalidPayload(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_invalid"
	seedEventEndpoint(t, env, userID)

	body := `{"type":"order.created","data":[1,2,3]}`
	req := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	req.Header.Set("Idempotency-Key", "key-invalid")
	c := newAuthedContext(t, env.echo, req, userID)
	err := env.api.Event.Create(c)
	assertProblemStatus(t, err, http.StatusBadRequest)
}

func TestEventHandlerList(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_list"
	ep := seedEventEndpoint(t, env, userID)
	_ = ep

	body := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	req.Header.Set("Idempotency-Key", "key-list")
	c := newAuthedContext(t, env.echo, req, userID)
	require.NoError(t, env.api.Event.Create(c))

	listReq := newJSONRequest(http.MethodGet, "/api/v1/events", "")
	lc := newAuthedContext(t, env.echo, listReq, userID)
	err := env.api.Event.List(lc)
	require.NoError(t, err)

	rec := responseRecorder(lc)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data []model.EventSummaryResponse `json:"data"`
	}
	decodeJSON(t, rec, &resp)
	assert.NotEmpty(t, resp.Data)
}

func TestEventHandlerGetByID(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_event_get"
	seedEventEndpoint(t, env, userID)

	body := `{"type":"order.created","data":{"order_id":"order_1"}}`
	req := newJSONRequest(http.MethodPost, "/api/v1/events", body)
	req.Header.Set("Idempotency-Key", "key-get")
	c := newAuthedContext(t, env.echo, req, userID)
	require.NoError(t, env.api.Event.Create(c))
	rec := responseRecorder(c)
	var created model.CreateEventResponse
	decodeJSON(t, rec, &created)

	getReq := newJSONRequest(http.MethodGet, "/api/v1/events/"+created.ID.String(), "")
	gc := newAuthedContext(t, env.echo, getReq, userID)
	setParams(gc, "id", created.ID.String())
	err := env.api.Event.GetByID(gc)
	require.NoError(t, err)

	grec := responseRecorder(gc)
	assert.Equal(t, http.StatusOK, grec.Code)

	var detail model.EventDetailResponse
	decodeJSON(t, grec, &detail)
	assert.Equal(t, created.ID, detail.ID)
	assert.NotEmpty(t, detail.Deliveries)
}

func TestEventHandlerGetByIDInvalidID(t *testing.T) {
	env := setupHandlerEnv(t)

	req := newJSONRequest(http.MethodGet, "/api/v1/events/not-a-uuid", "")
	c := newAuthedContext(t, env.echo, req, "user_event_get")
	setParams(c, "id", "not-a-uuid")
	err := env.api.Event.GetByID(c)
	assertProblemStatus(t, err, http.StatusBadRequest)
}

func TestEventHandlerGetByIDNotFound(t *testing.T) {
	env := setupHandlerEnv(t)

	id := uuid.New().String()
	req := newJSONRequest(http.MethodGet, "/api/v1/events/"+id, "")
	c := newAuthedContext(t, env.echo, req, "user_event_get")
	setParams(c, "id", id)
	err := env.api.Event.GetByID(c)
	assertProblemStatus(t, err, http.StatusNotFound)
}
