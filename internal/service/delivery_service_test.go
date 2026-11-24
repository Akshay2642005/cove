package service_test

import (
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/config"
	"backend/internal/lib/security"
	"backend/internal/lib/webhook"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
)

func TestDeliveryService_Delivered(t *testing.T) {
	env := setupServiceEnv(t)
	var receivedSignature, receivedTimestamp, receivedEvent, receivedDelivery string
	var receivedBody []byte

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		receivedBody = body
		receivedSignature = r.Header.Get("X-Cove-Signature")
		receivedTimestamp = r.Header.Get("X-Cove-Timestamp")
		receivedEvent = r.Header.Get("X-Cove-Event")
		receivedDelivery = r.Header.Get("X-Cove-Delivery")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer receiver.Close()

	secret := "whsec_delivery_test_secret"
	endpoint := createEncryptedEndpoint(t, env, receiver.URL, secret)
	delivery, event := createPendingDelivery(t, env, endpoint.ID, "delivery.event")

	svc := newDeliveryService(env)
	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))

	execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusDelivered, execution.Delivery.Status)
	assert.Equal(t, 1, execution.Delivery.Attempts)
	require.NotNil(t, execution.Delivery.DeliveredAt)
	require.NotNil(t, execution.Delivery.LastResponseCode)
	assert.Equal(t, http.StatusOK, *execution.Delivery.LastResponseCode)

	attempts, err := env.repos.Delivery.ListAttempts(env.ctx, delivery.ID)
	require.NoError(t, err)
	require.Len(t, attempts, 1)
	assert.Equal(t, 1, attempts[0].AttemptNumber)
	require.NotNil(t, attempts[0].ResponseStatus)
	assert.Equal(t, http.StatusOK, *attempts[0].ResponseStatus)

	assert.Equal(t, string(event.Payload), string(receivedBody))
	assert.Equal(t, event.ID.String(), receivedEvent)
	assert.Equal(t, delivery.ID.String(), receivedDelivery)

	ts, err := strconv.ParseInt(receivedTimestamp, 10, 64)
	require.NoError(t, err)
	assert.True(t, security.VerifyWebhook(secret, time.Unix(ts, 0), receivedBody, receivedSignature))
}

func TestDeliveryService_RetriesThenSucceeds(t *testing.T) {
	env := setupServiceEnv(t)
	var calls atomic.Int32

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()

	endpoint := createEncryptedEndpoint(t, env, receiver.URL, "whsec_retry")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "retry.event")

	svc := newDeliveryService(env)
	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))

	afterFirst, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusRetryScheduled, afterFirst.Delivery.Status)
	assert.Equal(t, 1, afterFirst.Delivery.Attempts)
	require.NotNil(t, afterFirst.Delivery.NextAttemptAt)

	waitUntil(t, *afterFirst.Delivery.NextAttemptAt)

	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))

	afterSecond, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusDelivered, afterSecond.Delivery.Status)
	assert.Equal(t, 2, afterSecond.Delivery.Attempts)

	attempts, err := env.repos.Delivery.ListAttempts(env.ctx, delivery.ID)
	require.NoError(t, err)
	require.Len(t, attempts, 2)
	assert.Equal(t, 1, attempts[0].AttemptNumber)
	assert.Equal(t, 2, attempts[1].AttemptNumber)
	assert.Equal(t, int32(2), calls.Load())
}

func TestDeliveryService_PermanentFailure(t *testing.T) {
	env := setupServiceEnv(t)
	var calls atomic.Int32

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad request"))
	}))
	defer receiver.Close()

	endpoint := createEncryptedEndpoint(t, env, receiver.URL, "whsec_permanent")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "permanent.event")

	svc := newDeliveryService(env)
	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))

	execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusFailed, execution.Delivery.Status)
	assert.Equal(t, 1, execution.Delivery.Attempts)
	require.NotNil(t, execution.Delivery.LastResponseCode)
	assert.Equal(t, http.StatusBadRequest, *execution.Delivery.LastResponseCode)
	assert.Nil(t, execution.Delivery.NextAttemptAt)
	assert.Equal(t, int32(1), calls.Load())

	attempts, err := env.repos.Delivery.ListAttempts(env.ctx, delivery.ID)
	require.NoError(t, err)
	require.Len(t, attempts, 1)
	require.NotNil(t, attempts[0].ResponseBody)
	assert.Contains(t, *attempts[0].ResponseBody, "bad request")
}

func TestDeliveryService_ExhaustedAttemptsFail(t *testing.T) {
	env := setupServiceEnv(t)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer receiver.Close()

	endpoint := createEncryptedEndpoint(t, env, receiver.URL, "whsec_exhaust")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "exhaust.event")

	svc := newDeliveryService(env)
	svc.RandFloat = func() float64 { return 0 }

	for i := range 3 {
		require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))
		if i < 2 {
			execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
			require.NoError(t, err)
			require.NotNil(t, execution.Delivery.NextAttemptAt)
			waitUntil(t, *execution.Delivery.NextAttemptAt)
		}
	}

	execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusFailed, execution.Delivery.Status)
	assert.Equal(t, 3, execution.Delivery.Attempts)

	attempts, err := env.repos.Delivery.ListAttempts(env.ctx, delivery.ID)
	require.NoError(t, err)
	require.Len(t, attempts, 3)
}

func TestDeliveryService_DuplicateExecutionIsNoop(t *testing.T) {
	env := setupServiceEnv(t)
	var calls atomic.Int32

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()

	endpoint := createEncryptedEndpoint(t, env, receiver.URL, "whsec_duplicate")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "duplicate.event")

	svc := newDeliveryService(env)
	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))
	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))

	execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, execution.Delivery.Attempts)
	assert.Equal(t, int32(1), calls.Load())
}

func TestDeliveryService_DisabledEndpointFailsWithoutRequest(t *testing.T) {
	env := setupServiceEnv(t)
	var calls atomic.Int32

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()

	endpoint := createEncryptedEndpoint(t, env, receiver.URL, "whsec_disabled")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "disabled.event")

	require.NoError(t, env.repos.Endpoint.Update(env.ctx, endpoint.ID, "", false))

	svc := newDeliveryService(env)
	require.NoError(t, svc.ExecuteDelivery(env.ctx, delivery.ID))

	execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusFailed, execution.Delivery.Status)
	require.NotNil(t, execution.Delivery.LastError)
	assert.Contains(t, *execution.Delivery.LastError, "disabled")
	assert.Equal(t, int32(0), calls.Load())
}

func TestDeliveryService_RecoverStaleProcessing(t *testing.T) {
	env := setupServiceEnv(t)
	endpoint := createEncryptedEndpoint(t, env, "https://example.com/webhook", "whsec_stale")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "stale.event")

	// Ingestion enqueues a delivery.requested message. Claim it first so this
	// test only observes the message created by stale recovery.
	initial, err := env.repos.Outbox.ClaimPending(env.ctx, 10, time.Minute)
	require.NoError(t, err)
	require.Len(t, initial, 1)

	_, err = env.repos.Delivery.ClaimForAttempt(env.ctx, delivery.ID, 8)
	require.NoError(t, err)
	_, err = env.server.DB.Pool.Exec(env.ctx,
		`UPDATE deliveries SET updated_at = now() - interval '10 minutes' WHERE id = $1`, delivery.ID)
	require.NoError(t, err)

	svc := newDeliveryService(env)
	recovered, err := svc.RecoverStale(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, recovered)

	execution, err := env.repos.Delivery.GetExecution(env.ctx, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusRetryScheduled, execution.Delivery.Status)

	messages, err := env.repos.Outbox.ClaimPending(env.ctx, 10, time.Minute)
	require.NoError(t, err)
	require.Len(t, messages, 1)
	assert.Equal(t, delivery.ID, messages[0].AggregateID)
}

func newDeliveryService(env *serviceEnv) *service.DeliveryService {
	cfg := config.DefaultDeliveryConfig()
	cfg.MaxAttempts = 3
	cfg.InitialBackoff = 20 * time.Millisecond
	cfg.MaxBackoff = time.Second
	cfg.Timeout = 2 * time.Second

	client := webhook.NewClientWithControl(cfg, func(context.Context, string) error { return nil }, nil)
	svc := service.NewDeliveryService(env.repos.Delivery, env.repos.Outbox, env.endpoints, client, cfg, env.server.Logger, nil)
	svc.Now = func() time.Time { return time.Now().UTC() }
	svc.RandFloat = func() float64 { return 1 }
	return svc
}

func createEncryptedEndpoint(t *testing.T, env *serviceEnv, url, secret string) *model.Endpoint {
	t.Helper()
	key := security.DeriveKey(env.server.Config.Auth.EncryptionKey)
	encrypted, err := security.EncryptSecret(secret, key)
	require.NoError(t, err)

	now := time.Now().UTC()
	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: now},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: now},
		},
		ProjectID:       env.projectID,
		URL:             url,
		SecretEncrypted: encrypted,
		Enabled:         true,
	}
	require.NoError(t, env.repos.Endpoint.Create(env.ctx, endpoint))
	subscribe(t, env, endpoint.ID, "delivery.event", "retry.event", "permanent.event", "exhaust.event", "duplicate.event", "disabled.event", "stale.event")
	return endpoint
}

func createPendingDelivery(t *testing.T, env *serviceEnv, endpointID uuid.UUID, eventType string) (*model.Delivery, *model.Event) {
	t.Helper()
	_ = endpointID
	response := ingest(t, env, "key-"+uuid.NewString(), eventType, `{"ok":true}`)

	event, err := env.repos.Event.GetByID(env.ctx, response.ID)
	require.NoError(t, err)

	deliveries, err := env.repos.Delivery.ListByEventID(env.ctx, response.ID)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)

	return &deliveries[0], event
}

func waitUntil(t *testing.T, at time.Time) {
	t.Helper()
	delay := time.Until(at)
	if delay > 0 {
		time.Sleep(delay + 5*time.Millisecond)
	}
}

var _ = rand.Reader
var _ = repository.ErrDeliveryNotClaimable
