package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/server"
	"backend/internal/service"
	testutil "backend/internal/testing"
)

// testEndpointURL passes URL validation without performing DNS: the host is a
// public IP literal, which net.Resolver resolves to itself.
const testEndpointURL = "https://93.184.216.34/webhook"

type serviceEnv struct {
	ctx           context.Context
	server        *server.Server
	repos         *repository.Repositories
	services      *service.Services
	endpoints     *service.EndpointService
	events        *service.EventService
	subscriptions *service.SubscriptionService
}

func setupServiceEnv(t *testing.T) *serviceEnv {
	t.Helper()

	_, srv, cleanup := testutil.SetupTest(t)
	t.Cleanup(cleanup)

	repos := repository.NewRepositories(srv)
	services, err := service.NewServices(srv, repos)
	require.NoError(t, err)

	return &serviceEnv{
		ctx:           userContext("user_1"),
		server:        srv,
		repos:         repos,
		services:      services,
		endpoints:     services.Endpoint,
		events:        services.Event,
		subscriptions: services.Subscription,
	}
}

func userContext(userID string) context.Context {
	return propagation.WithPropagatedValues(context.Background(), &propagation.PropagatedValues{
		UserID: userID,
	})
}

// createEndpoint seeds an endpoint directly through the repository so tests
// that are not about URL handling or secret generation do not depend on either.
func createEndpoint(t *testing.T, env *serviceEnv, userID string, enabled bool) *model.Endpoint {
	t.Helper()

	return createEndpointAt(t, env, userID, enabled, time.Now().UTC())
}

func createEndpointAt(t *testing.T, env *serviceEnv, userID string, enabled bool, createdAt time.Time) *model.Endpoint {
	t.Helper()

	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: createdAt},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: createdAt},
		},
		UserID:          userID,
		URL:             "https://example.com/webhook",
		SecretEncrypted: []byte("encrypted-secret"),
		Enabled:         enabled,
	}
	require.NoError(t, env.repos.Endpoint.Create(context.Background(), endpoint))
	return endpoint
}

func subscribe(t *testing.T, env *serviceEnv, endpointID uuid.UUID, eventTypes ...string) {
	t.Helper()

	_, err := env.subscriptions.Replace(env.ctx, endpointID, model.SetSubscriptionsRequest{EventTypes: eventTypes})
	require.NoError(t, err)
}

func ingest(t *testing.T, env *serviceEnv, key, eventType, payload string) *model.CreateEventResponse {
	t.Helper()

	resp, err := env.events.Ingest(env.ctx, key, model.CreateEventRequest{
		Type: eventType,
		Data: json.RawMessage(payload),
	})
	require.NoError(t, err)
	return resp
}

func assertStatus(t *testing.T, err error, status int) {
	t.Helper()

	require.Error(t, err)
	var httpErr *errs.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, status, httpErr.Status)
}
