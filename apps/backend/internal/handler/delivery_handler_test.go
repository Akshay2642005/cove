package handler_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func seedDeliveryForHandler(t *testing.T, env *handlerEnv, userID string, status string) *model.Delivery {
	t.Helper()
	pid, _ := handlerProjectFor(userID)
	now := time.Now().UTC()

	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: now},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: now},
		},
		ProjectID:       pid,
		URL:             "https://example.com/webhook",
		SecretEncrypted: []byte("encrypted-secret"),
		Enabled:         true,
	}
	require.NoError(t, env.repos.Endpoint.Create(t.Context(), endpoint))
	_, err := env.repos.Subscription.ReplaceForEndpoint(t.Context(), endpoint.ID, []string{"handler.event"})
	require.NoError(t, err)

	event := &model.Event{
		ID:          uuid.New(),
		ProjectID:   pid,
		EventType:   "handler.event",
		Payload:     []byte(`{"ok":true}`),
		RequestHash: "seed",
		CreatedAt:   now,
	}
	_, err = env.repos.Event.CreateWithDeliveries(t.Context(), event)
	require.NoError(t, err)

	deliveries, err := env.repos.Delivery.ListByEventID(t.Context(), event.ID)
	require.NoError(t, err)
	require.NotEmpty(t, deliveries)
	d := deliveries[0]

	if status != "" && status != model.DeliveryStatusPending {
		_, updateErr := env.server.DB.Pool.Exec(t.Context(), `UPDATE deliveries SET status=$1 WHERE id=$2`, status, d.ID)
		require.NoError(t, updateErr)
	}
	// ensure subscription so future not needed
	_ = endpoint
	return &d
}

func TestDeliveryHandlerList(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_list"
	d := seedDeliveryForHandler(t, env, userID, "")

	req := newJSONRequest(http.MethodGet, "/api/v1/deliveries", "")
	c := newAuthedContext(t, env.echo, req, userID)
	err := env.api.Delivery.ListDeliveries(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data []model.DeliveryDetailResponse `json:"data"`
	}
	decodeJSON(t, rec, &resp)
	assert.Len(t, resp.Data, 1)
	assert.Equal(t, d.ID, resp.Data[0].ID)
	assert.Equal(t, "handler.event", resp.Data[0].EventType)
	assert.Equal(t, "https://example.com/webhook", resp.Data[0].EndpointURL)
}

func TestDeliveryHandlerGetByID(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_get"
	d := seedDeliveryForHandler(t, env, userID, "")

	req := newJSONRequest(http.MethodGet, "/api/v1/deliveries/"+d.ID.String(), "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", d.ID.String())
	err := env.api.Delivery.GetDelivery(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.DeliveryDetailResponse
	decodeJSON(t, rec, &resp)
	assert.Equal(t, d.ID, resp.ID)
}

func TestDeliveryHandlerGetByIDInvalid(t *testing.T) {
	env := setupHandlerEnv(t)
	req := newJSONRequest(http.MethodGet, "/api/v1/deliveries/bad", "")
	c := newAuthedContext(t, env.echo, req, "user_delivery_get")
	setParams(c, "id", "bad")
	err := env.api.Delivery.GetDelivery(c)
	_ = assertProblemStatus(t, err, http.StatusBadRequest)
}

func TestDeliveryHandlerGetByIDNotFound(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_nf"
	req := newJSONRequest(http.MethodGet, "/api/v1/deliveries/"+uuid.NewString(), "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", uuid.New().String())
	err := env.api.Delivery.GetDelivery(c)
	_ = assertProblemStatus(t, err, http.StatusNotFound)
}

func TestDeliveryHandlerAttempts(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_attempts"
	d := seedDeliveryForHandler(t, env, userID, "")

	req := newJSONRequest(http.MethodGet, "/api/v1/deliveries/"+d.ID.String()+"/attempts", "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", d.ID.String())
	err := env.api.Delivery.GetDeliveryAttempts(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp []model.DeliveryAttemptResponse
	decodeJSON(t, rec, &resp)
	assert.Empty(t, resp)
}

func TestDeliveryHandlerReplayReturns202(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_replay"
	d := seedDeliveryForHandler(t, env, userID, model.DeliveryStatusFailed)

	req := newJSONRequest(http.MethodPost, "/api/v1/deliveries/"+d.ID.String()+"/replay", "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", d.ID.String())
	err := env.api.Delivery.ReplayDelivery(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusAccepted, rec.Code)

	var resp model.ReplayDeliveryResponse
	decodeJSON(t, rec, &resp)
	assert.Equal(t, d.ID, resp.OriginalDeliveryID)
	assert.Equal(t, model.DeliveryStatusPending, resp.Status)
}

func TestDeliveryHandlerReplayNonFailedConflict(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_replay_nf"
	d := seedDeliveryForHandler(t, env, userID, "")

	req := newJSONRequest(http.MethodPost, "/api/v1/deliveries/"+d.ID.String()+"/replay", "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", d.ID.String())
	err := env.api.Delivery.ReplayDelivery(c)
	problem := assertProblemStatus(t, err, http.StatusConflict)
	assert.NotEmpty(t, problem)
}

func TestDeliveryHandlerReplayNotFound(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_delivery_replay_nf2"
	req := newJSONRequest(http.MethodPost, "/api/v1/deliveries/"+uuid.NewString()+"/replay", "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", uuid.New().String())
	err := env.api.Delivery.ReplayDelivery(c)
	_ = assertProblemStatus(t, err, http.StatusNotFound)
}

func TestDeliveryHandlerCrossProjectGetNotFound(t *testing.T) {
	env := setupHandlerEnv(t)
	userA := "user_cp_a"
	userB := "user_cp_b"
	d := seedDeliveryForHandler(t, env, userA, "")

	req := newJSONRequest(http.MethodGet, "/api/v1/deliveries/"+d.ID.String(), "")
	c := newAuthedContext(t, env.echo, req, userB)
	setParams(c, "id", d.ID.String())
	err := env.api.Delivery.GetDelivery(c)
	_ = assertProblemStatus(t, err, http.StatusNotFound)
}
