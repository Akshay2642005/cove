package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"

	"backend/internal/config"
	"backend/internal/server"
)

func TestTracingMiddleware_DisabledPassthrough(t *testing.T) {
	srv := &server.Server{Config: &config.Config{Observability: &config.ObservabilityConfig{}}}
	tm := NewTracingMiddleware(srv)

	e := echo.New()
	e.Use(tm.EnhanceTracing())
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestTracingMiddleware_EnabledReturnsMiddleware(t *testing.T) {
	srv := &server.Server{
		Config: &config.Config{
			Observability: &config.ObservabilityConfig{
				Tracing:     config.TracingConfig{Enabled: true},
				ServiceName: "hookrelay-test",
			},
		},
		Logger: &nopTestLogger,
	}
	tm := NewTracingMiddleware(srv)
	mw := tm.EnhanceTracing()
	assert.NotNil(t, mw)

	e := echo.New()
	e.Use(mw)
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
