package handler_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func overviewURL(from, to string) string {
	values := url.Values{}
	if from != "" {
		values.Set("from", from)
	}
	if to != "" {
		values.Set("to", to)
	}
	if encoded := values.Encode(); encoded != "" {
		return "/api/v1/overview?" + encoded
	}
	return "/api/v1/overview"
}

func TestOverviewHandlerDefaultRange(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_overview_default"
	seedDeliveryForHandler(t, env, userID, "")

	req := newJSONRequest(http.MethodGet, overviewURL("", ""), "")
	c := newAuthedContext(t, env.echo, req, userID)
	require.NoError(t, env.api.Overview.GetOverview(c))

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.OverviewResponse
	decodeJSON(t, rec, &resp)

	assert.Equal(t, int64(1), resp.Totals.Deliveries)
	assert.Nil(t, resp.Totals.SuccessRate)
	assert.Nil(t, resp.Totals.P95DurationMS)
	assert.NotNil(t, resp.Daily)
	assert.NotNil(t, resp.Endpoints)
	assert.NotNil(t, resp.NeedsAttention)
	assert.WithinDuration(t, time.Now().UTC(), resp.To, 2*time.Minute)
	assert.InDelta(t, (7 * 24 * time.Hour).Seconds(), resp.To.Sub(resp.From).Seconds(), 60)
}

func TestOverviewHandlerRejectsInvalidRanges(t *testing.T) {
	env := setupHandlerEnv(t)
	userID := "user_overview_ranges"
	now := time.Now().UTC()

	tests := []struct {
		name string
		from string
		to   string
	}{
		{name: "longer than ninety days", from: now.AddDate(0, 0, -91).Format(time.RFC3339), to: now.Format(time.RFC3339)},
		{name: "from equals to", from: now.Format(time.RFC3339), to: now.Format(time.RFC3339)},
		{name: "from after to", from: now.Add(time.Hour).Format(time.RFC3339), to: now.Format(time.RFC3339)},
		{name: "malformed from", from: "not-a-time", to: now.Format(time.RFC3339)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := newJSONRequest(http.MethodGet, overviewURL(test.from, test.to), "")
			c := newAuthedContext(t, env.echo, req, userID)
			err := env.api.Overview.GetOverview(c)
			_ = assertProblemStatus(t, err, http.StatusBadRequest)
		})
	}
}

func TestOverviewHandlerScopesToSelectedProject(t *testing.T) {
	env := setupHandlerEnv(t)
	selected := "user_overview_selected"
	other := "user_overview_other"
	seedDeliveryForHandler(t, env, selected, "")
	seedDeliveryForHandler(t, env, other, "")

	req := newJSONRequest(http.MethodGet, overviewURL("", ""), "")
	c := newAuthedContext(t, env.echo, req, selected)
	require.NoError(t, env.api.Overview.GetOverview(c))

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.OverviewResponse
	decodeJSON(t, rec, &resp)
	assert.Equal(t, int64(1), resp.Totals.Deliveries)
}
