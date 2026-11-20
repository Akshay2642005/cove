package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/config"
	"backend/internal/server"
)

var nopTestLogger = zerolog.Nop()

func newContextTestServer() *server.Server {
	return &server.Server{
		Config: &config.Config{
			Primary: config.Primary{Env: "test"},
			Server:  config.ServerConfig{CORSAllowedOrigins: []string{"*"}},
		},
		Logger: &nopTestLogger,
	}
}

func TestContextEnhancer_SetsLoggerAndRequestID(t *testing.T) {
	srv := newContextTestServer()
	ce := NewContextEnhancer(srv)

	e := echo.New()
	e.Use(RequestID())
	e.Use(ce.EnhanceContext())
	e.GET("/test", func(c echo.Context) error {
		logger := GetLogger(c)
		assert.NotNil(t, logger)
		return c.String(http.StatusOK, GetRequestID(c))
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(RequestIDHeader, "ctx-req-1")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "ctx-req-1", rec.Header().Get(RequestIDHeader))
}

func TestContextEnhancer_PropagatesUserIDWhenSet(t *testing.T) {
	srv := newContextTestServer()
	ce := NewContextEnhancer(srv)

	e := echo.New()
	e.Use(RequestID())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("user_id", "user-abc")
			return next(c)
		}
	})
	e.Use(ce.EnhanceContext())
	e.GET("/test", func(c echo.Context) error {
		assert.Equal(t, "user-abc", GetUserID(c))
		return c.NoContent(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestContextEnhancer_GetLoggerFallback(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	logger := GetLogger(c)
	require.NotNil(t, logger)
}
