package webhook_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/config"
	"backend/internal/lib/webhook"
)

func testConfig() config.DeliveryConfig {
	cfg := config.DefaultDeliveryConfig()
	cfg.Timeout = time.Second
	cfg.ConnectTimeout = time.Second
	cfg.MaxResponseBytes = 1024
	return cfg
}

func permissiveClient(t *testing.T, cfg config.DeliveryConfig) *webhook.Client {
	t.Helper()
	return webhook.NewClientWithControl(cfg, func(context.Context, string) error { return nil }, nil)
}

func TestClient_DeliverSuccess(t *testing.T) {
	var received atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{"ok":true}`, string(body))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("accepted"))
	}))
	defer server.Close()

	client := permissiveClient(t, testConfig())
	resp, err := client.Deliver(context.Background(), webhook.Request{
		URL:  server.URL,
		Body: []byte(`{"ok":true}`),
	})

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "accepted", string(resp.Body))
	assert.Equal(t, int64(1), received.Load())
}

func TestClient_DoesNotFollowRedirects(t *testing.T) {
	var redirected atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirected.Store(true)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer server.Close()

	client := permissiveClient(t, testConfig())
	resp, err := client.Deliver(context.Background(), webhook.Request{URL: server.URL, Body: []byte(`{}`)})

	require.NoError(t, err)
	assert.Equal(t, http.StatusFound, resp.StatusCode)
	assert.False(t, redirected.Load(), "redirect target must not be called")
}

func TestClient_TruncatesResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 100)))
	}))
	defer server.Close()

	cfg := testConfig()
	cfg.MaxResponseBytes = 10
	client := permissiveClient(t, cfg)
	resp, err := client.Deliver(context.Background(), webhook.Request{URL: server.URL, Body: []byte(`{}`)})

	require.NoError(t, err)
	assert.Len(t, resp.Body, 10)
}

func TestClient_RejectsValidationError(t *testing.T) {
	client := webhook.NewClientWithControl(testConfig(), func(context.Context, string) error {
		return errors.New("blocked")
	}, nil)

	_, err := client.Deliver(context.Background(), webhook.Request{URL: "https://example.com", Body: []byte(`{}`)})
	require.Error(t, err)
	assert.ErrorIs(t, err, webhook.ErrDestinationRejected)
}

func TestClient_RejectsAtConnectionTime(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := webhook.NewClientWithControl(testConfig(), func(context.Context, string) error { return nil },
		func(string, string, syscall.RawConn) error { return errors.New("prohibited") })

	_, err := client.Deliver(context.Background(), webhook.Request{URL: server.URL, Body: []byte(`{}`)})
	require.Error(t, err)
}

func TestClient_RejectsDNSRebindingAtConnectionTime(t *testing.T) {
	// The validator resolves a public address, but the dial control rejects the
	// connection-time address (simulating a DNS rebinding to a prohibited IP).
	var called atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := webhook.NewClientWithControl(testConfig(), func(context.Context, string) error { return nil },
		func(string, string, syscall.RawConn) error { return errors.New("prohibited") })

	_, err := client.Deliver(context.Background(), webhook.Request{URL: server.URL, Body: []byte(`{}`)})
	require.Error(t, err)
	assert.Zero(t, called.Load(), "destination must not be reached on rebinding")
}

func TestClient_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := testConfig()
	cfg.Timeout = 20 * time.Millisecond
	client := permissiveClient(t, cfg)

	_, err := client.Deliver(context.Background(), webhook.Request{URL: server.URL, Body: []byte(`{}`)})
	require.Error(t, err)
}
