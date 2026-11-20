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

// newTestRepositories returns all four repositories over one test pool.
func newTestRepositories(t *testing.T) *repository.Repositories {
	t.Helper()

	return newTestStore(t).Repos
}

// newEndpoint is a factory for endpoints with an explicit owner, enabled flag
// and timestamps. The secret and URL are fixed so tests never trigger URL
// validation or DNS resolution.
func newEndpoint(userID string, enabled bool, createdAt time.Time) *model.Endpoint {
	return &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: createdAt},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: createdAt},
		},
		UserID:          userID,
		URL:             "https://example.com/webhook/" + uuid.NewString(),
		SecretEncrypted: []byte("x"),
		Enabled:         enabled,
	}
}

// newEvent is a factory for events with an explicit owner, idempotency key and
// timestamp. An empty key leaves the event unkeyed, which allows several
// unkeyed events for the same user.
func newEvent(userID, eventType, key string, createdAt time.Time) *model.Event {
	event := &model.Event{
		ID:          uuid.New(),
		UserID:      userID,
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

// seedEndpoint inserts an endpoint directly through the repository.
func seedEndpoint(t *testing.T, repos *repository.Repositories, userID string, enabled bool) *model.Endpoint {
	t.Helper()

	return seedEndpointAt(t, repos, userID, enabled, time.Now().UTC())
}

// seedEndpointAt inserts an endpoint with an explicit creation timestamp.
func seedEndpointAt(t *testing.T, repos *repository.Repositories, userID string, enabled bool, createdAt time.Time) *model.Endpoint {
	t.Helper()

	endpoint := newEndpoint(userID, enabled, createdAt)
	require.NoError(t, repos.Endpoint.Create(context.Background(), endpoint))
	return endpoint
}

// seedEvent inserts an event (and any matching deliveries) through the
// repository.
func seedEvent(t *testing.T, repos *repository.Repositories, userID, eventType, key string) *model.Event {
	t.Helper()

	return seedEventAt(t, repos, userID, eventType, key, time.Now().UTC())
}

// seedEventAt inserts an event with an explicit creation timestamp.
func seedEventAt(t *testing.T, repos *repository.Repositories, userID, eventType, key string, createdAt time.Time) *model.Event {
	t.Helper()

	event := newEvent(userID, eventType, key, createdAt)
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
