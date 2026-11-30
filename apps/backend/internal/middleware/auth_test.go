package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"

	"backend/internal/server"
)

func newAuthTestServer() *server.Server {
	return &server.Server{Logger: &nopTestLogger}
}

func TestRequireAuth_MissingTokenReturns401(t *testing.T) {
	srv := newAuthTestServer()
	auth := NewAuthMiddleware(srv)
	global := NewGlobalMiddlewares(srv)

	e := echo.New()
	e.HTTPErrorHandler = global.GlobalErrorHandler
	e.Use(auth.RequireAuth)
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireAuth_InvalidTokenReturns401(t *testing.T) {
	srv := newAuthTestServer()
	auth := NewAuthMiddleware(srv)
	global := NewGlobalMiddlewares(srv)

	e := echo.New()
	e.HTTPErrorHandler = global.GlobalErrorHandler
	e.Use(auth.RequireAuth)
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-token")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
