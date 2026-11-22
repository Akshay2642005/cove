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
	projectID     uuid.UUID
	userID        uuid.UUID
}

func setupServiceEnv(t *testing.T) *serviceEnv {
	t.Helper()

	_, srv, cleanup := testutil.SetupTest(t)
	t.Cleanup(cleanup)

	repos := repository.NewRepositories(srv)
	services, err := service.NewServices(srv, repos)
	require.NoError(t, err)

	user, err := repos.User.EnsureByExternalID(context.Background(), "user_1", nil)
	require.NoError(t, err)
	project, err := repos.Project.CreateWithLimit(context.Background(), user.ID, "user_1", 20)
	// ignore name taken on repeated? fresh db so ok
	require.NoError(t, err)

	return &serviceEnv{
		ctx:           projectContext(user.ID.String(), project.ID.String()),
		server:        srv,
		repos:         repos,
		services:      services,
		endpoints:     services.Endpoint,
		events:        services.Event,
		subscriptions: services.Subscription,
		projectID:     project.ID,
		userID:        user.ID,
	}
}

func projectContext(userID, projectID string) context.Context {
	return propagation.WithPropagatedValues(context.Background(), &propagation.PropagatedValues{
		UserID:    userID,
		ProjectID: projectID,
	})
}

// createEndpoint seeds an endpoint directly through the repository so tests
// that are not about URL handling or secret generation do not depend on either.
func createEndpoint(t *testing.T, env *serviceEnv, owner string, enabled bool) *model.Endpoint {
	t.Helper()

	return createEndpointAt(t, env, owner, enabled, time.Now().UTC())
}

func createEndpointAt(t *testing.T, env *serviceEnv, owner string, enabled bool, createdAt time.Time) *model.Endpoint {
	t.Helper()

	pid := env.projectID
	if owner != "" && owner != "user_1" {
		user, err := env.repos.User.EnsureByExternalID(context.Background(), owner, nil)
		require.NoError(t, err)
		projects, err := env.repos.Project.ListByUser(context.Background(), user.ID)
		require.NoError(t, err)
		var found uuid.UUID
		for _, p := range projects {
			if p.Name == owner {
				found = p.ID
				break
			}
		}
		if found == uuid.Nil {
			project, createErr := env.repos.Project.CreateWithLimit(context.Background(), user.ID, owner, 20)
			require.NoError(t, createErr)
			found = project.ID
		}
		pid = found
	}

	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: createdAt},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: createdAt},
		},
		ProjectID:       pid,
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
