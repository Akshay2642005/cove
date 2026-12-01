package model

import (
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/internal/validation"
)

// Delivery status values. Phase 02 only creates pending deliveries; the
// remaining values are the documented lifecycle used by later phases.
const (
	DeliveryStatusPending        = "pending"
	DeliveryStatusProcessing     = "processing"
	DeliveryStatusDelivered      = "delivered"
	DeliveryStatusRetryScheduled = "retry_scheduled"
	DeliveryStatusFailed         = "failed"
)

// Delivery links an event to an endpoint that must receive it.
type Delivery struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	EventID            uuid.UUID  `json:"event_id" db:"event_id"`
	EndpointID         uuid.UUID  `json:"endpoint_id" db:"endpoint_id"`
	Status             string     `json:"status" db:"status"`
	Attempts           int        `json:"attempts" db:"attempts"`
	NextAttemptAt      *time.Time `json:"next_attempt_at,omitempty" db:"next_attempt_at"`
	LastResponseCode   *int       `json:"last_response_code,omitempty" db:"last_response_code"`
	LastError          *string    `json:"last_error,omitempty" db:"last_error"`
	DeliveredAt        *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
	ReplayOfDeliveryID *uuid.UUID `json:"replay_of_delivery_id,omitempty" db:"replay_of_delivery_id"`

	// EventType and EndpointURL are filled by queries that join the event and
	// endpoint rows for the management API. Plain delivery reads leave them empty.
	EventType   string `json:"event_type,omitempty" db:"event_type"`
	EndpointURL string `json:"endpoint_url,omitempty" db:"endpoint_url"`
}

// DeliveryAttempt is an immutable record of a single delivery attempt.
type DeliveryAttempt struct {
	ID             uuid.UUID `json:"id" db:"id"`
	DeliveryID     uuid.UUID `json:"delivery_id" db:"delivery_id"`
	AttemptNumber  int       `json:"attempt_number" db:"attempt_number"`
	ResponseStatus *int      `json:"response_status,omitempty" db:"response_status"`
	ResponseBody   *string   `json:"response_body,omitempty" db:"response_body"`
	DurationMS     int       `json:"duration_ms" db:"duration_ms"`
	Error          *string   `json:"error,omitempty" db:"error"`
	AttemptedAt    time.Time `json:"attempted_at" db:"attempted_at"`
	IsReplay       bool      `json:"is_replay" db:"is_replay"`
}

// DeliverySummaryResponse describes a delivery attached to an event.
type DeliverySummaryResponse struct {
	ID         uuid.UUID `json:"id"`
	EndpointID uuid.UUID `json:"endpoint_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// DeliverySummaryFromModel converts a stored delivery into a summary.
func DeliverySummaryFromModel(d *Delivery) DeliverySummaryResponse {
	return DeliverySummaryResponse{
		ID:         d.ID,
		EndpointID: d.EndpointID,
		Status:     d.Status,
		CreatedAt:  d.CreatedAt,
	}
}

// DeliveryDetailResponse describes a single delivery for the management API.
type DeliveryDetailResponse struct {
	ID                 uuid.UUID  `json:"id"`
	EventID            uuid.UUID  `json:"event_id"`
	EventType          string     `json:"event_type"`
	EndpointID         uuid.UUID  `json:"endpoint_id"`
	EndpointURL        string     `json:"endpoint_url"`
	Status             string     `json:"status"`
	Attempts           int        `json:"attempts"`
	NextAttemptAt      *time.Time `json:"next_attempt_at,omitempty"`
	LastResponseCode   *int       `json:"last_response_code,omitempty"`
	LastError          *string    `json:"last_error,omitempty"`
	DeliveredAt        *time.Time `json:"delivered_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ReplayOfDeliveryID *uuid.UUID `json:"replay_of_delivery_id,omitempty"`
}

// DeliveryAttemptResponse describes a single delivery attempt.
type DeliveryAttemptResponse struct {
	ID             uuid.UUID `json:"id"`
	DeliveryID     uuid.UUID `json:"delivery_id"`
	AttemptNumber  int       `json:"attempt_number"`
	ResponseStatus *int      `json:"response_status,omitempty"`
	ResponseBody   *string   `json:"response_body,omitempty"`
	DurationMS     int       `json:"duration_ms"`
	Error          *string   `json:"error,omitempty"`
	AttemptedAt    time.Time `json:"attempted_at"`
	IsReplay       bool      `json:"is_replay"`
}

// ReplayDeliveryResponse is returned when a replay is scheduled.
type ReplayDeliveryResponse struct {
	DeliveryID         uuid.UUID `json:"delivery_id"`
	OriginalDeliveryID uuid.UUID `json:"original_delivery_id"`
	Status             string    `json:"status"`
}

// ListDeliveriesRequest is the query for GET /deliveries.
type ListDeliveriesRequest struct {
	Status     string `query:"status"`
	EndpointID string `query:"endpoint_id"`
	EventID    string `query:"event_id"`
	Limit      int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Offset     int    `query:"offset" validate:"omitempty,min=0"`
}

func (r *ListDeliveriesRequest) Validate() error {
	if r.Status != "" {
		switch r.Status {
		case DeliveryStatusPending, DeliveryStatusProcessing,
			DeliveryStatusDelivered, DeliveryStatusRetryScheduled,
			DeliveryStatusFailed:
		default:
			return validation.CustomValidationErrors{{
				Field:   "status",
				Message: "invalid status filter",
			}}
		}
	}
	if r.EndpointID != "" && !validation.IsValidUUID(r.EndpointID) {
		return validation.CustomValidationErrors{{
			Field:   "endpoint_id",
			Message: "invalid endpoint id",
		}}
	}
	if r.EventID != "" && !validation.IsValidUUID(r.EventID) {
		return validation.CustomValidationErrors{{
			Field:   "event_id",
			Message: "invalid event id",
		}}
	}
	return nil
}

// DeliveryListFilter filters project-scoped delivery listings.
type DeliveryListFilter struct {
	Status     string
	EndpointID *uuid.UUID
	EventID    *uuid.UUID
	Limit      int
	Offset     int
}

// DeliveryReplay is an audit record for a manual replay request.
type DeliveryReplay struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	OriginalDeliveryID uuid.UUID  `json:"original_delivery_id" db:"original_delivery_id"`
	ReplayDeliveryID   uuid.UUID  `json:"replay_delivery_id" db:"replay_delivery_id"`
	ProjectID          uuid.UUID  `json:"project_id" db:"project_id"`
	RequestedByUserID  *uuid.UUID `json:"requested_by_user_id,omitempty" db:"requested_by_user_id"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
}

// DeliveryDetailFromModel converts a stored delivery into a detail response.
func DeliveryDetailFromModel(d *Delivery) DeliveryDetailResponse {
	return DeliveryDetailResponse{
		ID:                 d.ID,
		EventID:            d.EventID,
		EventType:          d.EventType,
		EndpointID:         d.EndpointID,
		EndpointURL:        d.EndpointURL,
		Status:             d.Status,
		Attempts:           d.Attempts,
		NextAttemptAt:      d.NextAttemptAt,
		LastResponseCode:   d.LastResponseCode,
		LastError:          d.LastError,
		DeliveredAt:        d.DeliveredAt,
		CreatedAt:          d.CreatedAt,
		UpdatedAt:          d.UpdatedAt,
		ReplayOfDeliveryID: d.ReplayOfDeliveryID,
	}
}

// DeliveryAttemptFromModel converts a stored attempt into a response.
func DeliveryAttemptFromModel(a *DeliveryAttempt) DeliveryAttemptResponse {
	return DeliveryAttemptResponse{
		ID:             a.ID,
		DeliveryID:     a.DeliveryID,
		AttemptNumber:  a.AttemptNumber,
		ResponseStatus: a.ResponseStatus,
		ResponseBody:   a.ResponseBody,
		DurationMS:     a.DurationMS,
		Error:          a.Error,
		AttemptedAt:    a.AttemptedAt,
		IsReplay:       a.IsReplay,
	}
}

// SetSubscriptionsRequest replaces the full subscription set of an endpoint.
type SetSubscriptionsRequest struct {
	EventTypes []string `json:"event_types"`
}

// Validate normalizes and validates the requested event types.
func (r *SetSubscriptionsRequest) Validate() error {
	return normalizeEventTypes(r)
}

// SubscriptionsResponse is the response for subscription listing.
type SubscriptionsResponse struct {
	Data []SubscriptionResponse `json:"data"`
}

// Subscription is an endpoint subscription to a single event type.
type Subscription struct {
	ID         uuid.UUID `json:"id" db:"id"`
	EndpointID uuid.UUID `json:"endpoint_id" db:"endpoint_id"`
	EventType  string    `json:"event_type" db:"event_type"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// SubscriptionResponse describes a single subscription.
type SubscriptionResponse struct {
	ID         uuid.UUID `json:"id"`
	EndpointID uuid.UUID `json:"endpoint_id"`
	EventType  string    `json:"event_type"`
	CreatedAt  time.Time `json:"created_at"`
}

// SubscriptionFromModel converts a stored subscription into a response.
func SubscriptionFromModel(s *Subscription) SubscriptionResponse {
	return SubscriptionResponse{
		ID:         s.ID,
		EndpointID: s.EndpointID,
		EventType:  s.EventType,
		CreatedAt:  s.CreatedAt,
	}
}

// SubscriptionsFromModels converts stored subscriptions into responses.
func SubscriptionsFromModels(subs []Subscription) []SubscriptionResponse {
	out := make([]SubscriptionResponse, len(subs))
	for i, sub := range subs {
		out[i] = SubscriptionFromModel(&sub)
	}
	return out
}

// normalizeEventTypes trims, validates, deduplicates and sorts event types in place.
func normalizeEventTypes(r *SetSubscriptionsRequest) error {
	var fieldErrors validation.CustomValidationErrors

	if len(r.EventTypes) > MaxSubscriptionsPerEndpoint {
		return validation.CustomValidationErrors{{
			Field:   "event_types",
			Message: "an endpoint may subscribe to at most 100 event types",
		}}
	}

	seen := make(map[string]struct{}, len(r.EventTypes))
	normalized := make([]string, 0, len(r.EventTypes))
	for _, raw := range r.EventTypes {
		eventType := strings.TrimSpace(raw)
		if !IsValidEventType(eventType) {
			fieldErrors = append(fieldErrors, validation.CustomValidationError{
				Field:   "event_types",
				Message: "invalid event type: " + raw,
			})
			continue
		}
		if _, ok := seen[eventType]; ok {
			continue
		}
		seen[eventType] = struct{}{}
		normalized = append(normalized, eventType)
	}

	if len(fieldErrors) > 0 {
		return fieldErrors
	}
	sort.Strings(normalized)
	r.EventTypes = normalized
	return nil
}
