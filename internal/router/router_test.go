package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"backend/internal/handler"
	"backend/internal/repository"
	"backend/internal/router"
	"backend/internal/server"
	"backend/internal/service"
	testutil "backend/internal/testing"
)

func TestRouterHealthz(t *testing.T) {
	_, srv, cleanup := testutil.SetupTest(t)
	defer cleanup()

	h := newHandlers(t, srv)
	e := router.NewRouter(srv, h)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.True(t, rec.Code == http.StatusOK || rec.Code == http.StatusNoContent)
}

func TestRouterProtectedRequiresAuth(t *testing.T) {
	_, srv, cleanup := testutil.SetupTest(t)
	defer cleanup()

	h := newHandlers(t, srv)
	e := router.NewRouter(srv, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/endpoints", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func newHandlers(t *testing.T, srv *server.Server) *handler.Handlers {
	t.Helper()
	repos := repository.NewRepositories(srv)
	svcs, err := service.NewServices(srv, repos)
	if err != nil {
		t.Fatal(err)
	}
	return handler.NewHandlers(srv, svcs)
}
