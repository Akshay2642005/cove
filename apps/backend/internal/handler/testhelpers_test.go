package handler_test

import (
	"context"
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
var currentHandlerEnv *handlerEnv
var handlerProjects = map[string]uuid.UUID{}
var handlerUsers = map[string]string{}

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

	env := &handlerEnv{
		server: srv,
		repos:  repos,
		svcs:   svcs,
		api:    handlerapi.NewHandlers(srv, svcs),
		echo:   echo.New(),
	}
	handlerProjects = map[string]uuid.UUID{}
	handlerUsers = map[string]string{}
	currentHandlerEnv = env
	return env
}

func handlerProjectFor(label string) (uuid.UUID, string) {
	if currentHandlerEnv == nil {
		panic("no handler env")
	}
	if pid, ok := handlerProjects[label]; ok {
		return pid, handlerUsers[label]
	}
	user, err := currentHandlerEnv.repos.User.EnsureByExternalID(context.Background(), label, nil)
	if err != nil {
		panic(err)
	}
	projects, err := currentHandlerEnv.repos.Project.ListByUser(context.Background(), user.ID)
	if err != nil {
		panic(err)
	}
	var pid uuid.UUID
	for _, p := range projects {
		if p.Name == label {
			pid = p.ID
			break
		}
	}
	if pid == uuid.Nil {
		project, createErr := currentHandlerEnv.repos.Project.CreateWithLimit(context.Background(), user.ID, label, 20)
		if createErr != nil {
			panic(createErr)
		}
		pid = project.ID
	}
	handlerProjects[label] = pid
	handlerUsers[label] = user.ID.String()
	return pid, user.ID.String()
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

	pid, uid := handlerProjectFor(userID)
	c := e.NewContext(req, httptest.NewRecorder())
	ctx := propagation.WithPropagatedValues(req.Context(), &propagation.PropagatedValues{
		RequestID: "test-request-id",
		UserID:    uid,
		ProjectID: pid.String(),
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
	rec, ok := c.Response().Writer.(*httptest.ResponseRecorder)
	if !ok {
		panic("response writer is not *httptest.ResponseRecorder")
	}
	return rec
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

// seedEndpoint inserts an endpoint directly through the repository so that URL
// validation and DNS never run in tests about something else.
func seedEndpoint(t *testing.T, env *handlerEnv, userID string) *model.Endpoint {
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
