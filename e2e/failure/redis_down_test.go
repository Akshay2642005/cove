//go:build failure

package failure

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
	"backend/internal/service"
)

func TestFailure_RedisUnavailableAfterPersist(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(200)
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, fastTune)

	eventID, created, err := h.ingestEvent("redis-down-1")
	require.NoError(t, err)
	require.Equal(t, 1, created)
	require.NotEqual(t, uuid.Nil, eventID)

	deliveries, _, err := h.repos.Delivery.ListByProject(h.ctx, h.projectID, model.DeliveryListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	deliveryID := deliveries[0].ID

	// Simulate Redis being unavailable by pointing the job client at a closed port.
	originalClient := h.job.Client
	h.job.Client = asynq.NewClient(asynq.RedisClientOpt{Addr: "127.0.0.1:1"})

	// Dispatcher should fail to enqueue while Redis is unavailable, then reschedule.
	h.outbox.Start(h.ctx)
	time.Sleep(500 * time.Millisecond)
	h.outbox.Stop()

	// Restore Redis connectivity.
	h.job.Client = originalClient
	require.NoError(t, h.job.Start())
	defer h.job.Stop()

	// Now dispatch should succeed.
	dispatcher2 := service.NewOutboxDispatcher(h.repos.Outbox, h.delivery, h.job, h.cfg.Delivery, &h.logger, nil)
	dispatcher2.Start(h.ctx)
	defer dispatcher2.Stop()

	require.Eventually(t, func() bool {
		exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
		if err != nil {
			return false
		}
		return exec.Delivery.Status == model.DeliveryStatusDelivered
	}, 15*time.Second, 100*time.Millisecond)

	assert.Equal(t, 1, receiver.requestCount())
	_ = originalClient
}
