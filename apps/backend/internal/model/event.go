package model

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/internal/validation"
)

const (
	// MaxEventTypeLength is the maximum length of an event type.
	MaxEventTypeLength = 255
	// MaxIdempotencyKeyLength is the maximum length of an Idempotency-Key value.
	MaxIdempotencyKeyLength = 255
	// MaxEventPayloadBytes is the maximum size of an event payload in bytes.
	MaxEventPayloadBytes = 256 << 10 // 256 KiB
	// MaxEventRequestBytes is the maximum size of an event ingestion request body.
	MaxEventRequestBytes = 300 << 10 // 300 KiB
	// MaxSubscriptionsPerEndpoint is the maximum number of subscriptions an endpoint may have.
	MaxSubscriptionsPerEndpoint = 100
)

// eventTypePattern restricts event types to a documented, URL and log friendly shape.
var eventTypePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]*$`)

// Event is a persisted webhook event owned by a project.
type Event struct {
	ID             uuid.UUID `json:"id" db:"id"`
	ProjectID      uuid.UUID `json:"project_id" db:"project_id"`
	EventType      string    `json:"event_type" db:"event_type"`
	Payload        []byte    `json:"payload" db:"payload"`
	IdempotencyKey *string   `json:"-" db:"idempotency_key"`
	RequestHash    string    `json:"-" db:"request_hash"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// IsValidEventType reports whether an event type matches the supported format.
func IsValidEventType(eventType string) bool {
	return eventType != "" && len(eventType) <= MaxEventTypeLength && eventTypePattern.MatchString(eventType)
}

// CreateEventRequest is the body of a POST /events request.
type CreateEventRequest struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// Validate checks the event type and payload.
func (r *CreateEventRequest) Validate() error {
	var fieldErrors validation.CustomValidationErrors

	eventType := strings.TrimSpace(r.Type)
	switch {
	case eventType == "":
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "type",
			Message: "event type is required",
		})

	case len(eventType) > MaxEventTypeLength:
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "type",
			Message: "event type must be at most 255 characters",
		})

	case !eventTypePattern.MatchString(eventType):
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "type",
			Message: "event type must match ^[A-Za-z0-9][A-Za-z0-9._:-]*$",
		})
	}
	r.Type = eventType

	payload := r.Data
	if len(payload) == 0 {
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "data",
			Message: "payload is required",
		})
	} else if len(payload) > MaxEventPayloadBytes {
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "data",
			Message: "payload must be at most 256 KiB",
		})
	} else if !json.Valid(payload) {
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "data",
			Message: "payload must be valid JSON",
		})
	} else if trimmed := strings.TrimSpace(string(payload)); trimmed == "" || trimmed[0] != '{' {
		fieldErrors = append(fieldErrors, validation.CustomValidationError{
			Field:   "data",
			Message: "payload must be a JSON object",
		})
	}

	if len(fieldErrors) > 0 {
		return fieldErrors
	}
	return nil
}

// ListEventsRequest is the query for GET /events.
type ListEventsRequest struct {
	Page  int    `query:"page" validate:"omitempty,min=1"`
	Limit int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Type  string `query:"type"`
}

// Validate checks the optional event type filter.
func (r *ListEventsRequest) Validate() error {
	if r.Type != "" && !IsValidEventType(strings.TrimSpace(r.Type)) {
		return validation.CustomValidationErrors{{
			Field:   "type",
			Message: "invalid event type filter",
		}}
	}
	r.Type = strings.TrimSpace(r.Type)
	return nil
}

// GetEventRequest identifies a single event.
type GetEventRequest struct {
	ID uuid.UUID `param:"id"`
}

// Validate implements validation.Validatable.
func (r *GetEventRequest) Validate() error { return nil }

// CreateEventResponse is returned when an event is accepted.
type CreateEventResponse struct {
	ID                uuid.UUID `json:"id"`
	ProjectID         uuid.UUID `json:"project_id"`
	Type              string    `json:"type"`
	CreatedAt         time.Time `json:"created_at"`
	DeliveriesCreated int       `json:"deliveries_created"`
}

// EventSummaryResponse is a list item for GET /events.
type EventSummaryResponse struct {
	ID             uuid.UUID `json:"id"`
	ProjectID      uuid.UUID `json:"project_id"`
	Type           string    `json:"type"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// EventDetailResponse is returned for GET /events/:id.
type EventDetailResponse struct {
	ID             uuid.UUID                 `json:"id"`
	ProjectID      uuid.UUID                 `json:"project_id"`
	Type           string                    `json:"type"`
	Payload        json.RawMessage           `json:"payload"`
	IdempotencyKey string                    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time                 `json:"created_at"`
	Deliveries     []DeliverySummaryResponse `json:"deliveries"`
}

// EventSummaryFromModel converts a stored event into a list item.
func EventSummaryFromModel(e *Event) EventSummaryResponse {
	key := ""
	if e.IdempotencyKey != nil {
		key = *e.IdempotencyKey
	}
	return EventSummaryResponse{
		ID:             e.ID,
		ProjectID:      e.ProjectID,
		Type:           e.EventType,
		IdempotencyKey: key,
		CreatedAt:      e.CreatedAt,
	}
}

// EventDetailFromModel converts a stored event into a detail response.
func EventDetailFromModel(e *Event, deliveries []DeliverySummaryResponse) EventDetailResponse {
	key := ""
	if e.IdempotencyKey != nil {
		key = *e.IdempotencyKey
	}
	if deliveries == nil {
		deliveries = []DeliverySummaryResponse{}
	}
	return EventDetailResponse{
		ID:             e.ID,
		ProjectID:      e.ProjectID,
		Type:           e.EventType,
		Payload:        json.RawMessage(e.Payload),
		IdempotencyKey: key,
		CreatedAt:      e.CreatedAt,
		Deliveries:     deliveries,
	}
}
