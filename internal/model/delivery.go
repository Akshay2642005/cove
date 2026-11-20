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
	ID         uuid.UUID `json:"id" db:"id"`
	EventID    uuid.UUID `json:"event_id" db:"event_id"`
	EndpointID uuid.UUID `json:"endpoint_id" db:"endpoint_id"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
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
