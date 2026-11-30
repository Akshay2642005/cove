//go:build failure

package failure

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func TestFailure_EndpointTimeout(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(200)
	receiver.setDelay(2 * time.Second)
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, fastTune)

	_, _, err := h.ingestEvent("timeout-1")
	require.NoError(t, err)

	deliveries, _, err := h.repos.Delivery.ListByProject(h.ctx, h.projectID, model.DeliveryListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	deliveryID := deliveries[0].ID

	err = h.delivery.ExecuteDelivery(h.projectCtx(), deliveryID)
	require.NoError(t, err)

	exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusRetryScheduled, exec.Delivery.Status)
	assert.NotNil(t, exec.Delivery.NextAttemptAt)
	assert.Greater(t, exec.Delivery.Attempts, 0)

	attempts, err := h.repos.Delivery.ListAttempts(h.ctx, deliveryID)
	require.NoError(t, err)
	require.Len(t, attempts, 1)
	assert.Nil(t, attempts[0].ResponseStatus)
}

func TestFailure_Endpoint500(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(500)
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, fastTune)

	_, _, err := h.ingestEvent("five-hundred-1")
	require.NoError(t, err)

	deliveries, _, err := h.repos.Delivery.ListByProject(h.ctx, h.projectID, model.DeliveryListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	deliveryID := deliveries[0].ID

	err = h.delivery.ExecuteDelivery(h.projectCtx(), deliveryID)
	require.NoError(t, err)

	exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusRetryScheduled, exec.Delivery.Status)

	attempts, err := h.repos.Delivery.ListAttempts(h.ctx, deliveryID)
	require.NoError(t, err)
	require.Len(t, attempts, 1)
	require.NotNil(t, attempts[0].ResponseStatus)
	assert.Equal(t, 500, *attempts[0].ResponseStatus)
}

func TestFailure_Endpoint429(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(429)
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, fastTune)

	_, _, err := h.ingestEvent("four-two-nine-1")
	require.NoError(t, err)

	deliveries, _, err := h.repos.Delivery.ListByProject(h.ctx, h.projectID, model.DeliveryListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	deliveryID := deliveries[0].ID

	err = h.delivery.ExecuteDelivery(h.projectCtx(), deliveryID)
	require.NoError(t, err)

	exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusRetryScheduled, exec.Delivery.Status)

	attempts, err := h.repos.Delivery.ListAttempts(h.ctx, deliveryID)
	require.NoError(t, err)
	require.Len(t, attempts, 1)
	require.NotNil(t, attempts[0].ResponseStatus)
	assert.Equal(t, 429, *attempts[0].ResponseStatus)
}
