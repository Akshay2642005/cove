package job

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

const (
	TaskDeliver    = "delivery:deliver"
	DeliveryQueue  = "deliveries"
	deliveryMargin = 5 * time.Second
)

// DeliveryPayload carries only the identifier of a persisted delivery. The
// database remains the source of truth for the event, endpoint and secret.
type DeliveryPayload struct {
	DeliveryID string `json:"delivery_id"`
}

// NewDeliveryTask builds the Asynq task for one delivery attempt. Asynq retries
// are disabled on purpose: retries are scheduled through the outbox.
func NewDeliveryTask(deliveryID uuid.UUID, timeout time.Duration) (*asynq.Task, error) {
	payload, err := json.Marshal(DeliveryPayload{DeliveryID: deliveryID.String()})
	if err != nil {
		return nil, fmt.Errorf("marshal delivery payload: %w", err)
	}
	return asynq.NewTask(
		TaskDeliver,
		payload,
		asynq.Queue(DeliveryQueue),
		asynq.MaxRetry(0),
		asynq.Timeout(timeout+deliveryMargin),
	), nil
}
