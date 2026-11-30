package model

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/validation"
)

func TestDeliveryStatusConstants(t *testing.T) {
	assert.Equal(t, "pending", DeliveryStatusPending)
	assert.Equal(t, "processing", DeliveryStatusProcessing)
	assert.Equal(t, "delivered", DeliveryStatusDelivered)
	assert.Equal(t, "retry_scheduled", DeliveryStatusRetryScheduled)
	assert.Equal(t, "failed", DeliveryStatusFailed)
}

func TestDeliverySummaryFromModel(t *testing.T) {
	id := uuid.New()
	endpointID := uuid.New()
	d := &Delivery{
		ID:         id,
		EndpointID: endpointID,
		Status:     DeliveryStatusPending,
	}
	summary := DeliverySummaryFromModel(d)
	assert.Equal(t, id, summary.ID)
	assert.Equal(t, endpointID, summary.EndpointID)
	assert.Equal(t, DeliveryStatusPending, summary.Status)
}

func TestSubscriptionFromModel(t *testing.T) {
	id := uuid.New()
	endpointID := uuid.New()
	s := &Subscription{
		ID:         id,
		EndpointID: endpointID,
		EventType:  "order.created",
	}
	resp := SubscriptionFromModel(s)
	assert.Equal(t, id, resp.ID)
	assert.Equal(t, endpointID, resp.EndpointID)
	assert.Equal(t, "order.created", resp.EventType)
}

func TestSubscriptionsFromModelsReturnsEmptySlice(t *testing.T) {
	out := SubscriptionsFromModels(nil)
	assert.NotNil(t, out)
	assert.Empty(t, out)
}

func TestSetSubscriptionsRequestValidate(t *testing.T) {
	t.Run("normalizes sort and dedupe", func(t *testing.T) {
		req := &SetSubscriptionsRequest{
			EventTypes: []string{"payment.completed", " order.created ", "order.created"},
		}
		require.NoError(t, req.Validate())
		assert.Equal(t, []string{"order.created", "payment.completed"}, req.EventTypes)
	})

	t.Run("empty list is valid", func(t *testing.T) {
		req := &SetSubscriptionsRequest{}
		require.NoError(t, req.Validate())
		assert.Empty(t, req.EventTypes)
	})

	t.Run("invalid event type", func(t *testing.T) {
		req := &SetSubscriptionsRequest{EventTypes: []string{"order created"}}
		require.Error(t, req.Validate())
	})

	t.Run("too many subscriptions", func(t *testing.T) {
		types := make([]string, 0, MaxSubscriptionsPerEndpoint+1)
		for i := 0; i <= MaxSubscriptionsPerEndpoint; i++ {
			types = append(types, "event.type")
		}
		req := &SetSubscriptionsRequest{EventTypes: types}
		require.Error(t, req.Validate())
	})
}

func TestNormalizeEventTypesReturnsFieldErrors(t *testing.T) {
	req := &SetSubscriptionsRequest{EventTypes: []string{"bad type"}}
	err := req.Validate()
	require.Error(t, err)
	var verr validation.CustomValidationErrors
	ok := errors.As(err, &verr)
	assert.True(t, ok)
}
