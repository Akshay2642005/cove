package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func TestEndpointHandlerList(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_handler_list"
	ep := seedEndpoint(t, env, userID, true)

	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints", "")
	c := newAuthedContext(t, env.echo, req, userID)
	err := env.api.Endpoint.List(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data []model.EndpointResponse `json:"data"`
	}
	decodeJSON(t, rec, &resp)
	assert.Len(t, resp.Data, 1)
	assert.Equal(t, ep.ID, resp.Data[0].ID)
}

func TestEndpointHandlerListRejectsUnauthenticated(t *testing.T) {
	env := setupHandlerEnv(t)

	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints", "")
	c := env.echo.NewContext(req, httptest.NewRecorder())
	err := env.api.Endpoint.List(c)
	problem := assertProblemStatus(t, err, http.StatusUnauthorized)
	assert.NotEmpty(t, problem)
}

func TestEndpointHandlerGetByID(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_handler_get"
	ep := seedEndpoint(t, env, userID, true)

	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints/"+ep.ID.String(), "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String())
	err := env.api.Endpoint.GetByID(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.EndpointResponse
	decodeJSON(t, rec, &resp)
	assert.Equal(t, ep.ID, resp.ID)
	assert.Equal(t, ep.URL, resp.URL)
}

func TestEndpointHandlerGetByIDInvalidID(t *testing.T) {
	env := setupHandlerEnv(t)

	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints/not-a-uuid", "")
	c := newAuthedContext(t, env.echo, req, "user_handler_get")
	setParams(c, "id", "not-a-uuid")
	err := env.api.Endpoint.GetByID(c)
	assertProblemStatus(t, err, http.StatusBadRequest)
}

func TestEndpointHandlerGetByIDNotFound(t *testing.T) {
	env := setupHandlerEnv(t)

	id := uuid.New().String()
	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints/"+id, "")
	c := newAuthedContext(t, env.echo, req, "user_handler_get")
	setParams(c, "id", id)
	err := env.api.Endpoint.GetByID(c)
	assertProblemStatus(t, err, http.StatusNotFound)
}

func TestEndpointHandlerGetByIDLimitsAccess(t *testing.T) {
	env := setupHandlerEnv(t)

	ep := seedEndpoint(t, env, "owner", true)

	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints/"+ep.ID.String(), "")
	c := newAuthedContext(t, env.echo, req, "intruder")
	setParams(c, "id", ep.ID.String())
	err := env.api.Endpoint.GetByID(c)
	assertProblemStatus(t, err, http.StatusForbidden)
}

func TestEndpointHandlerCreateRejectsInvalidURL(t *testing.T) {
	env := setupHandlerEnv(t)

	body := `{"url":"not-a-url","enabled":true}`
	req := newJSONRequest(http.MethodPost, "/api/v1/endpoints", body)
	c := newAuthedContext(t, env.echo, req, "user_handler_create")
	err := env.api.Endpoint.Create(c)
	assertProblemStatus(t, err, http.StatusBadRequest)
}

func TestEndpointHandlerCreateReturnsSecret(t *testing.T) {
	env := setupHandlerEnv(t)

	body := `{"url":"https://example.com/webhook","enabled":true}`
	req := newJSONRequest(http.MethodPost, "/api/v1/endpoints", body)
	c := newAuthedContext(t, env.echo, req, "user_handler_create")
	err := env.api.Endpoint.Create(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp model.EndpointWithSecretResponse
	decodeJSON(t, rec, &resp)
	assert.NotEmpty(t, resp.Secret)
	assert.Equal(t, "https://example.com/webhook", resp.URL)
	assert.True(t, resp.Enabled)
}

func TestEndpointHandlerUpdate(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_handler_update"
	ep := seedEndpoint(t, env, userID, true)

	body := `{"url":"https://example.com/updated","enabled":false}`
	req := newJSONRequest(http.MethodPatch, "/api/v1/endpoints/"+ep.ID.String(), body)
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String())
	err := env.api.Endpoint.Update(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.EndpointResponse
	decodeJSON(t, rec, &resp)
	assert.False(t, resp.Enabled)
}

func TestEndpointHandlerDelete(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_handler_delete"
	ep := seedEndpoint(t, env, userID, true)

	req := newJSONRequest(http.MethodDelete, "/api/v1/endpoints/"+ep.ID.String(), "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String())
	err := env.api.Endpoint.Delete(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestEndpointHandlerRotateSecret(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_handler_rotate"
	ep := seedEndpoint(t, env, userID, true)

	req := newJSONRequest(http.MethodPost, "/api/v1/endpoints/"+ep.ID.String()+"/rotate-secret", "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String())
	err := env.api.Endpoint.RotateSecret(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.EndpointWithSecretResponse
	decodeJSON(t, rec, &resp)
	assert.NotEmpty(t, resp.Secret)
}

func TestEndpointHandlerRotateSecretInvalidID(t *testing.T) {
	env := setupHandlerEnv(t)

	req := newJSONRequest(http.MethodPost, "/api/v1/endpoints/not-a-uuid/rotate-secret", "")
	c := newAuthedContext(t, env.echo, req, "user_handler_rotate")
	setParams(c, "id", "not-a-uuid")
	err := env.api.Endpoint.RotateSecret(c)
	assertProblemStatus(t, err, http.StatusBadRequest)
}
