//go:build failure

package failure

import (
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/lib/job"
	"backend/internal/model"
)

func TestFailure_DuplicateTaskExecution(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(200)
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, fastTune)

	_, _, err := h.ingestEvent("duplicate-1")
	require.NoError(t, err)

	deliveries, _, err := h.repos.Delivery.ListByProject(h.ctx, h.projectID, model.DeliveryListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	deliveryID := deliveries[0].ID

	// Move the delivery back to pending so the worker can claim it.
	_, err = h.pool.Exec(h.ctx, `UPDATE deliveries SET status = 'pending', next_attempt_at = NULL, attempts = 0 WHERE id = $1`, deliveryID)
	require.NoError(t, err)

	require.NoError(t, h.job.Start())
	defer h.job.Stop()

	task1, err := job.NewDeliveryTask(deliveryID, h.cfg.Delivery.Timeout+5*time.Second)
	require.NoError(t, err)
	task2, err := job.NewDeliveryTask(deliveryID, h.cfg.Delivery.Timeout+5*time.Second)
	require.NoError(t, err)

	_, err = h.job.Client.Enqueue(task1, asynq.Queue(job.DeliveryQueue))
	require.NoError(t, err)
	_, err = h.job.Client.Enqueue(task2, asynq.Queue(job.DeliveryQueue))
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
		if err != nil {
			return false
		}
		return exec.Delivery.Status == model.DeliveryStatusDelivered
	}, 10*time.Second, 100*time.Millisecond)

	assert.Equal(t, 1, receiver.requestCount())

	exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Equal(t, 1, exec.Delivery.Attempts)
}
