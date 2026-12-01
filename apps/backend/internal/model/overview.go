package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	// OverviewDefaultRangeDays is the default window for the overview read model.
	OverviewDefaultRangeDays = 7
	// OverviewMaxRangeDays caps how far back a single overview request may read.
	OverviewMaxRangeDays = 90
)

// OverviewRequest is the query for GET /overview. Both bounds are RFC3339 and
// default to the last seven days when omitted.
type OverviewRequest struct {
	From string `query:"from"`
	To   string `query:"to"`
}

// Validate accepts the raw query strings; the service parses and bounds them
// so the default range can be derived from the current time.
func (r *OverviewRequest) Validate() error {
	return nil
}

// OverviewTotals is the summary block for the selected range. Backlog is the
// current queue depth and is deliberately independent of the range.
type OverviewTotals struct {
	EventsReceived      int64    `json:"events_received"`
	Deliveries          int64    `json:"deliveries"`
	Delivered           int64    `json:"delivered"`
	Failed              int64    `json:"failed"`
	InFlight            int64    `json:"in_flight"`
	SuccessRate         *float64 `json:"success_rate"`
	P95DurationMS       *float64 `json:"p95_duration_ms"`
	Backlog             int64    `json:"backlog"`
	DeliveredFirstTry   int64    `json:"delivered_first_try"`
	DeliveredAfterRetry int64    `json:"delivered_after_retry"`
}

// OverviewPrevious is the immediately preceding equal length window, limited to
// the metrics whose deltas the Overview screen shows.
type OverviewPrevious struct {
	EventsReceived int64    `json:"events_received"`
	SuccessRate    *float64 `json:"success_rate"`
	P95DurationMS  *float64 `json:"p95_duration_ms"`
}

// OverviewDailyPoint is one day of deliveries for one endpoint.
type OverviewDailyPoint struct {
	Date        string    `json:"date"`
	EndpointID  uuid.UUID `json:"endpoint_id"`
	EndpointURL string    `json:"endpoint_url"`
	Count       int64     `json:"count"`
}

// OverviewEndpointStat is one endpoint's delivery performance for the range.
type OverviewEndpointStat struct {
	EndpointID    uuid.UUID `json:"endpoint_id"`
	URL           string    `json:"url"`
	Enabled       bool      `json:"enabled"`
	Deliveries    int64     `json:"deliveries"`
	Delivered     int64     `json:"delivered"`
	Failed        int64     `json:"failed"`
	SuccessRate   *float64  `json:"success_rate"`
	P95DurationMS *float64  `json:"p95_duration_ms"`
}

// OverviewStatusCounts backs the delivery status tabs.
type OverviewStatusCounts struct {
	All         int64 `json:"all"`
	NeedsReplay int64 `json:"needs_replay"`
	Retrying    int64 `json:"retrying"`
	InFlight    int64 `json:"in_flight"`
	Delivered   int64 `json:"delivered"`
}

// OverviewAttentionItem is a failed delivery shown in the attention card.
type OverviewAttentionItem struct {
	ID               uuid.UUID `json:"id"`
	EventID          uuid.UUID `json:"event_id"`
	EventType        string    `json:"event_type"`
	EndpointID       uuid.UUID `json:"endpoint_id"`
	EndpointURL      string    `json:"endpoint_url"`
	Status           string    `json:"status"`
	Attempts         int       `json:"attempts"`
	LastError        *string   `json:"last_error,omitempty"`
	LastResponseCode *int      `json:"last_response_code,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// OverviewResponse is the full payload of GET /overview.
type OverviewResponse struct {
	From           time.Time               `json:"from"`
	To             time.Time               `json:"to"`
	Totals         OverviewTotals          `json:"totals"`
	Previous       OverviewPrevious        `json:"previous"`
	Daily          []OverviewDailyPoint    `json:"daily"`
	Endpoints      []OverviewEndpointStat  `json:"endpoints"`
	StatusCounts   OverviewStatusCounts    `json:"status_counts"`
	NeedsAttention []OverviewAttentionItem `json:"needs_attention"`
}
