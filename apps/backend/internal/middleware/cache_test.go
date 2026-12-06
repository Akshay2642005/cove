package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/cache"
)

func TestOverviewBypassesHTTPResponseCacheWithoutDisablingOtherGETCache(t *testing.T) {
	redis, cleanup := cache.SetupTestRedis(t)
	defer cleanup()
	responseCache := cache.NewTestCache(t, redis)
	ctx := context.Background()
	cacheTTL := time.Minute

	staleOverview := cachedResponse{
		Status:      http.StatusOK,
		ContentType: echo.MIMEApplicationJSON,
		Body:        []byte(`{"deliveries":3,"failed":1}`),
		Headers:     map[string]string{},
		StoredAt:    time.Now().UTC(),
	}
	require.NoError(t, cache.Set(responseCache, ctx, cache.Key("http:", "/api/v1/overview", ""), staleOverview, cacheTTL))

	staleEvents := cachedResponse{
		Status:      http.StatusOK,
		ContentType: echo.MIMEApplicationJSON,
		Body:        []byte(`{"source":"cached"}`),
		Headers:     map[string]string{},
		StoredAt:    time.Now().UTC(),
	}
	require.NoError(t, cache.Set(responseCache, ctx, cache.Key("http:", "/api/v1/events", ""), staleEvents, cacheTTL))

	server := newGlobalTestServer()
	server.Cache = responseCache
	middlewares := NewMiddlewares(server)
	e := echo.New()
	e.Use(middlewares.CacheControl.Handle())
	e.GET("/api/v1/overview", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]int{"deliveries": 6, "failed": 4})
	})
	e.GET("/api/v1/events", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"source": "live"})
	})

	overviewResponse := httptest.NewRecorder()
	e.ServeHTTP(overviewResponse, httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil))
	assert.Equal(t, http.StatusOK, overviewResponse.Code)
	assert.JSONEq(t, `{"deliveries":6,"failed":4}`, overviewResponse.Body.String())

	eventsResponse := httptest.NewRecorder()
	e.ServeHTTP(eventsResponse, httptest.NewRequest(http.MethodGet, "/api/v1/events", nil))
	assert.Equal(t, http.StatusOK, eventsResponse.Code)
	assert.JSONEq(t, `{"source":"cached"}`, eventsResponse.Body.String())
}
