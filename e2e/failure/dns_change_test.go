//go:build failure && nightly

package failure

import (
	"context"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"backend/internal/config"
	"backend/internal/lib/webhook"
)

func TestFailure_DNSResolutionChange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := config.DefaultDeliveryConfig()
	cfg.Timeout = time.Second
	cfg.ConnectTimeout = time.Second

	client := webhook.NewClientWithControlAndPolicy(cfg, func(context.Context, string) error { return nil },
		func(network, address string, rawConn syscall.RawConn) error {
			return webhook.ErrDestinationRejected
		}, nil)

	_, err := client.Deliver(context.Background(), webhook.Request{URL: server.URL, Body: []byte(`{}`)})
	require.Error(t, err)
	require.ErrorIs(t, err, webhook.ErrDestinationRejected)
}
