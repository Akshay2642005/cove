package handler_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/errs"
	handlerapi "backend/internal/handler"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/server"
	"backend/internal/service"
	testutil "backend/internal/testing"
)

// handlerEnv wires the real repositories, services, handlers and an Echo
// instance over a single test database. It skips cleanly when Docker is not
// available because testutil.SetupTest does.
type handlerEnv struct {
	server *server.Server
	repos  *repository.Repositories
	svcs   *service.Services
	api    *handlerapi.Handlers
	echo   *echo.Echo
}

func setupHandlerEnv(t *testing.T) *handlerEnv {
	t.Helper()

	_, srv, cleanup := testutil.SetupTest(t)
	t.Cleanup(cleanup)

	repos := repository.NewRepositories(srv)
	svcs, err := service.NewServices(srv, repos)
	require.NoError(t, err)

	return &handlerEnv{
		server: srv,
		repos:  repos,
		svcs:   svcs,
		api:    handlerapi.NewHandlers(srv, svcs),
		echo:   echo.New(),
	}
}

// newJSONRequest builds a request with a JSON body when body is not empty.
func newJSONRequest(method, target, body string) *http.Request {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	return req
}

// newAuthedContext builds an Echo context whose request context carries the
// propagated user id that the auth middleware normally injects.
func newAuthedContext(t *testing.T, e *echo.Echo, req *http.Request, userID string) echo.Context {
	t.Helper()

	c := e.NewContext(req, httptest.NewRecorder())
	ctx := propagation.WithPropagatedValues(req.Context(), &propagation.PropagatedValues{
		RequestID: "test-request-id",
		UserID:    userID,
	})
	c.SetRequest(req.WithContext(ctx))
	return c
}

// setParams sets path parameters on a context. Values are passed as
// name, value pairs.
func setParams(c echo.Context, namesAndValues ...string) {
	names := make([]string, 0, len(namesAndValues)/2)
	values := make([]string, 0, len(namesAndValues)/2)
	for i := 0; i+1 < len(namesAndValues); i += 2 {
		names = append(names, namesAndValues[i])
		values = append(values, namesAndValues[i+1])
	}
	c.SetParamNames(names...)
	c.SetParamValues(values...)
}

// responseRecorder returns the recorder attached to the context.
func responseRecorder(c echo.Context) *httptest.ResponseRecorder {
	return c.Response().Writer.(*httptest.ResponseRecorder)
}

// decodeJSON decodes a recorded response body into target.
func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, target any) {
	t.Helper()

	require.NoError(t, json.NewDecoder(rec.Body).Decode(target))
}

// assertProblemStatus asserts that err is an RFC 7807 problem carrying status.
func assertProblemStatus(t *testing.T, err error, status int) *errs.HTTPError {
	t.Helper()

	require.Error(t, err)
	var problem *errs.HTTPError
	require.ErrorAs(t, err, &problem)
	assert.Equal(t, status, problem.Status)
	assert.NotEmpty(t, problem.Title)
	assert.NotEmpty(t, problem.Code)
	assert.Contains(t, problem.Type, "/problems/")
	return problem
}

// assertProblemResponse asserts that a recorded response is an RFC 7807
// problem response with the given status.
func assertProblemResponse(t *testing.T, rec *httptest.ResponseRecorder, status int) *errs.HTTPError {
	t.Helper()

	assert.Equal(t, status, rec.Code)
	assert.Contains(t, rec.Header().Get(echo.HeaderContentType), "application/problem+json")

	var problem errs.HTTPError
	decodeJSON(t, rec, &problem)
	assert.Equal(t, status, problem.Status)
	assert.NotEmpty(t, problem.Title)
	assert.NotEmpty(t, problem.Code)
	return &problem
}

// seedEndpoint inserts an endpoint directly through the repository so that URL
// validation and DNS never run in tests about something else.
func seedEndpoint(t *testing.T, env *handlerEnv, userID string, enabled bool) *model.Endpoint {
	t.Helper()

	now := time.Now().UTC()
	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: now},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: now},
		},
		UserID:          userID,
		URL:             "https://example.com/webhook",
		SecretEncrypted: []byte("encrypted-secret"),
		Enabled:         enabled,
	}
	require.NoError(t, env.repos.Endpoint.Create(t.Context(), endpoint))
	return endpoint
}

// seedSubscription replaces an endpoint's subscriptions directly through the
// repository and returns the resulting rows.
func seedSubscription(t *testing.T, env *handlerEnv, endpointID uuid.UUID, eventTypes ...string) []model.Subscription {
	t.Helper()

	subscriptions, err := env.repos.Subscription.ReplaceForEndpoint(t.Context(), endpointID, eventTypes)
	require.NoError(t, err)
	return subscriptions
}

// seedEvent inserts an event directly through the repository.
func seedEvent(t *testing.T, env *handlerEnv, userID, eventType, key, payload string) *model.Event {
	t.Helper()

	now := time.Now().UTC()
	event := &model.Event{
		ID:             uuid.New(),
		UserID:         userID,
		EventType:      eventType,
		Payload:        []byte(payload),
		IdempotencyKey: &key,
		RequestHash:    "test-request-hash",
		CreatedAt:      now,
	}
	_, err := env.repos.Event.CreateWithDeliveries(t.Context(), event)
	require.NoError(t, err)
	return event
}
