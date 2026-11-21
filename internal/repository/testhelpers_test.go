package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"backend/internal/model"
	"backend/internal/repository"
	testutil "backend/internal/testing"
)

// testStore bundles the repositories with the test database so tests that need
// direct SQL (for example cascade assertions) can reach the pool.
type testStore struct {
	Repos *repository.Repositories
	DB    *testutil.TestDB
}

// newTestStore starts a fresh database and wires every repository over it.
func newTestStore(t *testing.T) *testStore {
	t.Helper()

	db, srv, cleanup := testutil.SetupTest(t)
	t.Cleanup(cleanup)

	return &testStore{
		Repos: repository.NewRepositories(srv),
		DB:    db,
	}
}

// newEndpoint is a factory for endpoints with an explicit owner, enabled flag
// and timestamps. The secret and URL are fixed so tests never trigger URL
// validation or DNS resolution.
func newEndpoint(projectID uuid.UUID, enabled bool, createdAt time.Time) *model.Endpoint {
	return &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: createdAt},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: createdAt},
		},
		ProjectID:       projectID,
		URL:             "https://example.com/webhook/" + uuid.NewString(),
		SecretEncrypted: []byte("x"),
		Enabled:         enabled,
	}
}

// newEvent is a factory for events with an explicit owner, idempotency key and
// timestamp. An empty key leaves the event unkeyed, which allows several
// unkeyed events for the same user.
func newEvent(projectID uuid.UUID, eventType, key string, createdAt time.Time) *model.Event {
	event := &model.Event{
		ID:          uuid.New(),
		ProjectID:   projectID,
		EventType:   eventType,
		Payload:     []byte(`{"seed":true}`),
		RequestHash: "seed-request-hash",
		CreatedAt:   createdAt,
	}
	if key != "" {
		event.IdempotencyKey = &key
	}
	return event
}

// seedProject ensures a user and project exist for the given owner label and
// returns the project id. It is idempotent within a test database.
func seedProject(t *testing.T, repos *repository.Repositories, owner string) uuid.UUID {
	t.Helper()
	user, err := repos.User.EnsureByExternalID(context.Background(), owner, nil)
	require.NoError(t, err)
	projects, err := repos.Project.ListByUser(context.Background(), user.ID)
	require.NoError(t, err)
	for _, p := range projects {
		if p.Name == owner {
			return p.ID
		}
	}
	project, err := repos.Project.CreateWithLimit(context.Background(), user.ID, owner, 20)
	require.NoError(t, err)
	return project.ID
}

// seedEndpoint inserts an endpoint directly through the repository.
func seedEndpoint(t *testing.T, repos *repository.Repositories, owner string, enabled bool) *model.Endpoint {
	t.Helper()

	return seedEndpointAt(t, repos, seedProject(t, repos, owner), enabled, time.Now().UTC())
}

// seedEndpointAt inserts an endpoint with an explicit creation timestamp.
func seedEndpointAt(t *testing.T, repos *repository.Repositories, projectID uuid.UUID, enabled bool, createdAt time.Time) *model.Endpoint {
	t.Helper()

	endpoint := newEndpoint(projectID, enabled, createdAt)
	require.NoError(t, repos.Endpoint.Create(context.Background(), endpoint))
	return endpoint
}

// seedEvent inserts an event (and any matching deliveries) through the
// repository.
func seedEvent(t *testing.T, repos *repository.Repositories, owner string, key string) *model.Event {
	t.Helper()

	return seedEventAt(t, repos, seedProject(t, repos, owner), "order.created", key, time.Now().UTC())
}

// seedEventAt inserts an event with an explicit creation timestamp.
func seedEventAt(t *testing.T, repos *repository.Repositories, projectID uuid.UUID, eventType, key string, createdAt time.Time) *model.Event {
	t.Helper()

	event := newEvent(projectID, eventType, key, createdAt)
	_, err := repos.Event.CreateWithDeliveries(context.Background(), event)
	require.NoError(t, err)
	return event
}

// seedSubscription replaces an endpoint's subscription set.
func seedSubscription(t *testing.T, repos *repository.Repositories, endpointID uuid.UUID, eventTypes ...string) []model.Subscription {
	t.Helper()

	subscriptions, err := repos.Subscription.ReplaceForEndpoint(context.Background(), endpointID, eventTypes)
	require.NoError(t, err)
	return subscriptions
}
