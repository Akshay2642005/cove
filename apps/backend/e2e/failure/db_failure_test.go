//go:build failure

package failure

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func TestFailure_DatabaseFailurePersistingResult(t *testing.T) {
	receiver := newReceiverControl()
	receiver.setStatus(200)
	h := newHarness(t, receiver, []string{"127.0.0.1/32"}, fastTune)

	_, _, err := h.ingestEvent("db-failure-1")
	require.NoError(t, err)

	deliveries, _, err := h.repos.Delivery.ListByProject(h.ctx, h.projectID, model.DeliveryListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	deliveryID := deliveries[0].ID

	// Force the attempt insert to fail for this delivery only.
	_, err = h.pool.Exec(h.ctx, fmt.Sprintf(`
		CREATE OR REPLACE FUNCTION fail_delivery_attempt() RETURNS trigger AS $$
		BEGIN
			IF NEW.delivery_id = '%s' THEN
				RAISE EXCEPTION 'forced failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER fail_delivery_attempt_trigger
		BEFORE INSERT ON delivery_attempts
		FOR EACH ROW EXECUTE FUNCTION fail_delivery_attempt();
	`, deliveryID))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = h.pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS fail_delivery_attempt_trigger ON delivery_attempts; DROP FUNCTION IF EXISTS fail_delivery_attempt();`)
	})

	err = h.delivery.ExecuteDelivery(h.projectCtx(), deliveryID)
	require.Error(t, err)

	exec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusProcessing, exec.Delivery.Status)
	assert.Equal(t, 1, exec.Delivery.Attempts)

	attempts, err := h.repos.Delivery.ListAttempts(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Len(t, attempts, 0)

	// Drop the trigger and expire the lease, then recover.
	_, err = h.pool.Exec(h.ctx, `DROP TRIGGER IF EXISTS fail_delivery_attempt_trigger ON delivery_attempts; DROP FUNCTION IF EXISTS fail_delivery_attempt();`)
	require.NoError(t, err)

	_, err = h.pool.Exec(h.ctx, `UPDATE deliveries SET updated_at = now() - interval '10 minutes' WHERE id = $1`, deliveryID)
	require.NoError(t, err)

	recovered, err := h.delivery.RecoverStale(h.ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, recovered)

	err = h.delivery.ExecuteDelivery(h.projectCtx(), deliveryID)
	require.NoError(t, err)

	finalExec, err := h.repos.Delivery.GetExecution(h.ctx, deliveryID)
	require.NoError(t, err)
	assert.Equal(t, model.DeliveryStatusDelivered, finalExec.Delivery.Status)
}
