package model

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsValidEventType(t *testing.T) {
	cases := []struct {
		name      string
		eventType string
		want      bool
	}{
		{"simple", "order.created", true},
		{"with colon", "order:created", true},
		{"with hyphen", "order-created", true},
		{"with underscore", "order_created", true},
		{"numeric start", "1order.created", true},
		{"empty", "", false},
		{"leading dot", ".order.created", false},
		{"space", "order created", false},
		{"unicode", "order.créé", false},
		{"too long", strings.Repeat("a", MaxEventTypeLength+1), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsValidEventType(tc.eventType))
		})
	}
}

func TestCreateEventRequestValidate(t *testing.T) {
	t.Run("valid request trims type", func(t *testing.T) {
		req := &CreateEventRequest{
			Type: "  order.created  ",
			Data: json.RawMessage(`{"order_id":"order_123","amount":1499}`),
		}
		require.NoError(t, req.Validate())
		assert.Equal(t, "order.created", req.Type)
	})

	t.Run("missing type", func(t *testing.T) {
		req := &CreateEventRequest{Data: json.RawMessage(`{}`)}
		err := req.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Validation failed")
	})

	t.Run("type too long", func(t *testing.T) {
		req := &CreateEventRequest{
			Type: strings.Repeat("a", MaxEventTypeLength+1),
			Data: json.RawMessage(`{}`),
		}
		require.Error(t, req.Validate())
	})

	t.Run("invalid type characters", func(t *testing.T) {
		req := &CreateEventRequest{Type: "order created", Data: json.RawMessage(`{}`)}
		require.Error(t, req.Validate())
	})

	t.Run("missing payload", func(t *testing.T) {
		req := &CreateEventRequest{Type: "order.created"}
		require.Error(t, req.Validate())
	})

	t.Run("invalid JSON payload", func(t *testing.T) {
		req := &CreateEventRequest{Type: "order.created", Data: json.RawMessage(`{not json`)}
		require.Error(t, req.Validate())
	})

	t.Run("non object payload", func(t *testing.T) {
		req := &CreateEventRequest{Type: "order.created", Data: json.RawMessage(`[1,2,3]`)}
		require.Error(t, req.Validate())
	})

	t.Run("oversized payload", func(t *testing.T) {
		big := `{"value":"` + strings.Repeat("a", MaxEventPayloadBytes) + `"}`
		req := &CreateEventRequest{Type: "order.created", Data: json.RawMessage(big)}
		require.Error(t, req.Validate())
	})

	t.Run("multiple errors are reported", func(t *testing.T) {
		req := &CreateEventRequest{}
		require.Error(t, req.Validate())
	})
}

func TestListEventsRequestValidate(t *testing.T) {
	t.Run("empty filter is valid", func(t *testing.T) {
		req := &ListEventsRequest{}
		require.NoError(t, req.Validate())
		assert.Empty(t, req.Type)
	})

	t.Run("valid filter is trimmed", func(t *testing.T) {
		req := &ListEventsRequest{Type: " order.created "}
		require.NoError(t, req.Validate())
		assert.Equal(t, "order.created", req.Type)
	})

	t.Run("invalid filter", func(t *testing.T) {
		req := &ListEventsRequest{Type: "order created"}
		require.Error(t, req.Validate())
	})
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

func TestEventDetailFromModelHandlesNilDeliveries(t *testing.T) {
	event := &Event{
		EventType: "order.created",
		Payload:   []byte(`{"order_id":"order_123"}`),
	}
	detail := EventDetailFromModel(event, nil)
	require.NotNil(t, detail.Deliveries)
	assert.Empty(t, detail.Deliveries)
	assert.JSONEq(t, `{"order_id":"order_123"}`, string(detail.Payload))
}
