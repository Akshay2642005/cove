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

func TestMetricsMiddleware_DisabledPassthrough(t *testing.T) {
	srv := &server.Server{Config: &config.Config{Observability: &config.ObservabilityConfig{}}}
	m := NewMetricsMiddleware(srv)

	e := echo.New()
	e.Use(m.Instrument())
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestMetricsMiddleware_EnabledRecords(t *testing.T) {
	srv := &server.Server{
		Config: &config.Config{
			Observability: &config.ObservabilityConfig{
				Metrics:     config.MetricsConfig{Enabled: true},
				ServiceName: "hookrelay-test",
			},
		},
		Logger: &nopTestLogger,
	}
	m := NewMetricsMiddleware(srv)

	e := echo.New()
	e.Use(m.Instrument())
	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
