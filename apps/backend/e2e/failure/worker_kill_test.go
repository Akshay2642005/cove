//go:build failure && nightly

package failure

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"backend/internal/config"
	"backend/internal/model"
)

func TestFailure_WorkerTerminationDuringDelivery(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(200)
	receiver.blockFirstRequest()
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, func(cfg *config.DeliveryConfig) {
		cfg.Timeout = 5 * time.Second
		cfg.ConnectTimeout = 2 * time.Second
		cfg.MaxAttempts = 3
		cfg.InitialBackoff = 10 * time.Millisecond
		cfg.MaxBackoff = 100 * time.Millisecond
		cfg.DispatcherInterval = 50 * time.Millisecond
		cfg.ProcessingLease = 500 * time.Millisecond
	})

	// Seed an event, delivery, and outbox message directly.
	eventID := uuid.New()
	_, err := h.pool.Exec(h.ctx, `INSERT INTO events (id, project_id, event_type, payload, request_hash, created_at) VALUES ($1, $2, 'order.created', '{}'::jsonb, '', now())`, eventID, h.projectID)
	require.NoError(t, err)

	deliveryID := uuid.New()
	_, err = h.pool.Exec(h.ctx, `INSERT INTO deliveries (id, event_id, endpoint_id, status, attempts, created_at, updated_at) VALUES ($1, $2, $3, 'pending', 0, now(), now())`, deliveryID, eventID, h.endpointID)
	require.NoError(t, err)

	_, err = h.pool.Exec(h.ctx, `INSERT INTO outbox_messages (id, aggregate_id, message_type, payload, status, attempts, available_at, created_at)
		VALUES ($1, $2, 'delivery.requested', '{}'::jsonb, 'pending', 0, now(), now())`, uuid.New(), deliveryID)
	require.NoError(t, err)

	// Build server binary.
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "cove")
	build := exec.Command("go", "build", "-o", binPath, "./cmd/cove")
	build.Dir = repoRoot(t)
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	port := "18099"
	env := os.Environ()
	env = append(env,
		"COVE_PRIMARY__ENV=test",
		"COVE_SERVER__PORT="+port,
		"COVE_SERVER__READ_TIMEOUT=30",
		"COVE_SERVER__WRITE_TIMEOUT=30",
		"COVE_SERVER__IDLE_TIMEOUT=30",
		"COVE_SERVER__CORS_ALLOWED_ORIGINS=*",
		fmt.Sprintf("COVE_DATABASE__HOST=%s", h.cfg.Database.Host),
		fmt.Sprintf("COVE_DATABASE__PORT=%d", h.cfg.Database.Port),
		"COVE_DATABASE__USER=testuser",
		"COVE_DATABASE__PASSWORD=testpassword",
		fmt.Sprintf("COVE_DATABASE__NAME=%s", h.cfg.Database.Name),
		"COVE_DATABASE__SSL_MODE=disable",
		"COVE_DATABASE__MAX_OPEN_CONNS=25",
		"COVE_DATABASE__MAX_IDLE_CONNS=25",
		"COVE_DATABASE__CONN_MAX_LIFETIME=300",
		"COVE_DATABASE__CONN_MAX_IDLE_TIME=300",
		"COVE_DATABASE__CONNECT_RETRIES=10",
		"COVE_DATABASE__CONNECT_RETRY_DELAY=2",
		"COVE_REDIS__ADDRESS="+h.redisAddr,
		"COVE_AUTH__SECRET_KEY=test-secret",
		"COVE_AUTH__ENCRYPTION_KEY=test-encryption-key-32-bytes-long!!",
		"COVE_INTEGRATION__RESEND_API_KEY=test-key",
		"COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS=127.0.0.1/32",
		"COVE_DELIVERY__TIMEOUT=5s",
		"COVE_DELIVERY__PROCESSING_LEASE=6s",
		"COVE_DELIVERY__INITIAL_BACKOFF=10ms",
		"COVE_DELIVERY__MAX_BACKOFF=100ms",
		"COVE_DELIVERY__DISPATCHER_INTERVAL=50ms",
	)

	startServer := func() *exec.Cmd {
		cmd := exec.Command(binPath)
		cmd.Env = env
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		require.NoError(t, cmd.Start())
		return cmd
	}

	cmd := startServer()

	// Wait for the first delivery attempt to be in flight.
	require.Eventually(t, func() bool {
		return receiver.requestCount() == 1
	}, 10*time.Second, 100*time.Millisecond)

	// Kill the server mid delivery.
	require.NoError(t, cmd.Process.Kill())
	_ = cmd.Wait()

	// Release the blocked receiver.
	receiver.releaseBlocked()

	// Delivery should remain processing.
	exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	require.Equal(t, model.DeliveryStatusProcessing, exec.Delivery.Status)

	// Restart server and allow recovery.
	cmd2 := startServer()
	defer func() { _ = cmd2.Process.Kill() }()
	time.Sleep(1 * time.Second)

	require.Eventually(t, func() bool {
		exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
		if err != nil {
			return false
		}
		return exec.Delivery.Status == model.DeliveryStatusDelivered
	}, 20*time.Second, 200*time.Millisecond)

	finalExec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, finalExec.Delivery.Attempts, 2)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	// Walk up from working dir to find go.mod.
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
