package model

import (
	"time"

	"github.com/google/uuid"
)

// Outbox message statuses.
const (
	OutboxStatusPending    = "pending"
	OutboxStatusProcessing = "processing"
	OutboxStatusDispatched = "dispatched"
	OutboxStatusFailed     = "failed"
)

// Outbox message types.
const (
	OutboxMessageDeliveryRequested = "delivery.requested"
)

// OutboxMessage is a durable record of work that must reach the job queue.
// The row is written in the same transaction as the state change it describes.
type OutboxMessage struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	AggregateID  uuid.UUID  `json:"aggregate_id" db:"aggregate_id"`
	MessageType  string     `json:"message_type" db:"message_type"`
	Payload      []byte     `json:"payload" db:"payload"`
	Status       string     `json:"status" db:"status"`
	Attempts     int        `json:"attempts" db:"attempts"`
	AvailableAt  time.Time  `json:"available_at" db:"available_at"`
	DispatchedAt *time.Time `json:"dispatched_at,omitempty" db:"dispatched_at"`
	LastError    *string    `json:"last_error,omitempty" db:"last_error"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

// OutboxDeliveryPayload is the message body for outbox delivery work.
type OutboxDeliveryPayload struct {
	DeliveryID string `json:"delivery_id"`
}
