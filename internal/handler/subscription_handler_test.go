package handler_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
)

func TestSubscriptionHandlerList(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_sub_list"
	ep := seedEndpoint(t, env, userID, true)
	seedSubscription(t, env, ep.ID, "order.created")

	req := newJSONRequest(http.MethodGet, "/api/v1/endpoints/"+ep.ID.String()+"/subscriptions", "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String())
	err := env.api.Subscription.List(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.SubscriptionsResponse
	decodeJSON(t, rec, &resp)
	assert.Len(t, resp.Data, 1)
}

func TestSubscriptionHandlerReplace(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_sub_replace"
	ep := seedEndpoint(t, env, userID, true)

	body := `{"event_types":["order.created","payment.completed"]}`
	req := newJSONRequest(http.MethodPut, "/api/v1/endpoints/"+ep.ID.String()+"/subscriptions", body)
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String())
	err := env.api.Subscription.Replace(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp model.SubscriptionsResponse
	decodeJSON(t, rec, &resp)
	assert.Len(t, resp.Data, 2)
}

func TestSubscriptionHandlerReplaceInvalidEndpoint(t *testing.T) {
	env := setupHandlerEnv(t)

	body := `{"event_types":["order.created"]}`
	id := uuid.New().String()
	req := newJSONRequest(http.MethodPut, "/api/v1/endpoints/"+id+"/subscriptions", body)
	c := newAuthedContext(t, env.echo, req, "user_sub_replace")
	setParams(c, "id", id)
	err := env.api.Subscription.Replace(c)
	assertProblemStatus(t, err, http.StatusNotFound)
}

func TestSubscriptionHandlerDelete(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_sub_delete"
	ep := seedEndpoint(t, env, userID, true)
	subs := seedSubscription(t, env, ep.ID, "order.created")

	req := newJSONRequest(http.MethodDelete, "/api/v1/endpoints/"+ep.ID.String()+"/subscriptions/"+subs[0].ID.String(), "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String(), "subscription_id", subs[0].ID.String())
	err := env.api.Subscription.Delete(c)
	require.NoError(t, err)

	rec := responseRecorder(c)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestSubscriptionHandlerDeleteNotFound(t *testing.T) {
	env := setupHandlerEnv(t)

	userID := "user_sub_delete_nf"
	ep := seedEndpoint(t, env, userID, true)

	id := uuid.New().String()
	req := newJSONRequest(http.MethodDelete, "/api/v1/endpoints/"+ep.ID.String()+"/subscriptions/"+id, "")
	c := newAuthedContext(t, env.echo, req, userID)
	setParams(c, "id", ep.ID.String(), "subscription_id", id)
	err := env.api.Subscription.Delete(c)
	assertProblemStatus(t, err, http.StatusNotFound)
}
