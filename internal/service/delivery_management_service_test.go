package service_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func markDeliveryFailed(t *testing.T, env *serviceEnv, deliveryID uuid.UUID) {
	t.Helper()
	_, err := env.server.DB.Pool.Exec(env.ctx, `UPDATE deliveries SET status='failed' WHERE id=$1`, deliveryID)
	require.NoError(t, err)
}

func TestDeliveryService_ListGetAttempts_ProjectScoped(t *testing.T) {
	env := setupServiceEnv(t)
	endpoint := createEncryptedEndpoint(t, env, "https://example.com/webhook", "whsec_svc")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "delivery.event")

	svc := env.services.Delivery

	list, total, err := svc.ListDeliveries(env.ctx, env.projectID, model.DeliveryListFilter{})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, list, 1)
	assert.Equal(t, delivery.ID, list[0].ID)

	got, err := svc.GetDelivery(env.ctx, env.projectID, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, delivery.ID, got.ID)

	attempts, err := svc.ListDeliveryAttempts(env.ctx, env.projectID, delivery.ID)
	require.NoError(t, err)
	assert.Empty(t, attempts)
}

func TestDeliveryService_ListInvalidFilter_BadRequest(t *testing.T) {
	env := setupServiceEnv(t)
	svc := env.services.Delivery
	_, _, err := svc.ListDeliveries(env.ctx, env.projectID, model.DeliveryListFilter{Status: "bogus"})
	require.Error(t, err)
}

func TestDeliveryService_Replay_ReturnsNewID(t *testing.T) {
	env := setupServiceEnv(t)
	endpoint := createEncryptedEndpoint(t, env, "https://example.com/webhook", "whsec_replay")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "delivery.event")
	markDeliveryFailed(t, env, delivery.ID)

	svc := env.services.Delivery
	userID := svc.ResolveUserID(env.ctx)
	resp, err := svc.ReplayDelivery(env.ctx, env.projectID, userID, delivery.ID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusPending, resp.Status)
	assert.NotEqual(t, delivery.ID, resp.DeliveryID)
	assert.Equal(t, delivery.ID, resp.OriginalDeliveryID)

	// non-failed replay returns conflict
	_, err = svc.ReplayDelivery(env.ctx, env.projectID, userID, delivery.ID)
	// original delivery still failed, but replay already scheduled -> conflict
	assert.Error(t, err)
}

func TestDeliveryService_Replay_NonFailedConflict(t *testing.T) {
	env := setupServiceEnv(t)
	endpoint := createEncryptedEndpoint(t, env, "https://example.com/webhook", "whsec_nf")
	delivery, _ := createPendingDelivery(t, env, endpoint.ID, "delivery.event")

	svc := env.services.Delivery
	userID := svc.ResolveUserID(env.ctx)
	_, err := svc.ReplayDelivery(env.ctx, env.projectID, userID, delivery.ID)
	require.Error(t, err)
}
