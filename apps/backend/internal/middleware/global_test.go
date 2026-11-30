package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"

	"backend/internal/config"
	"backend/internal/errs"
	"backend/internal/server"
)

func newGlobalTestServer() *server.Server {
	return &server.Server{
		Config: &config.Config{
			Primary: config.Primary{Env: "test"},
			Server:  config.ServerConfig{},
		},
	}
}

func TestGlobalErrorHandler_HTTPError(t *testing.T) {
	srv := newGlobalTestServer()
	global := NewGlobalMiddlewares(srv)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	c.Set(RequestIDKey, "rid-1")

	err := errs.NewBadRequestError("bad input", false, nil, nil, nil)
	global.GlobalErrorHandler(err, c)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGlobalErrorHandler_EchoHTTPError404(t *testing.T) {
	srv := newGlobalTestServer()
	global := NewGlobalMiddlewares(srv)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := echo.NewHTTPError(http.StatusNotFound, "not found")
	global.GlobalErrorHandler(err, c)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGlobalErrorHandler_UnknownError(t *testing.T) {
	srv := newGlobalTestServer()
	global := NewGlobalMiddlewares(srv)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	global.GlobalErrorHandler(errors.New("boom"), c)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
