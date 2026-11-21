package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/repository"
)

func TestEndpointRepositoryCreateAndGet(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	createdAt := time.Now().UTC().Truncate(time.Microsecond)
	endpoint := newEndpoint(seedProject(t, store.Repos, "user_endpoint_crud"), true, createdAt)

	require.NoError(t, store.Repos.Endpoint.Create(ctx, endpoint))

	got, err := store.Repos.Endpoint.GetByID(ctx, endpoint.ID)
	require.NoError(t, err)
	require.NotNil(t, got)

	assert.Equal(t, endpoint.ID, got.ID)
	assert.Equal(t, endpoint.ProjectID, got.ProjectID)
	assert.Equal(t, endpoint.URL, got.URL)
	assert.Equal(t, endpoint.SecretEncrypted, got.SecretEncrypted)
	assert.Equal(t, endpoint.Enabled, got.Enabled)
	assert.Equal(t, createdAt.UnixMicro(), got.CreatedAt.UnixMicro())
	assert.Equal(t, createdAt.UnixMicro(), got.UpdatedAt.UnixMicro())
}

func TestEndpointRepositoryGetNotFound(t *testing.T) {
	store := newTestStore(t)

	_, err := store.Repos.Endpoint.GetByID(context.Background(), uuid.New())
	require.Error(t, err)
	require.ErrorIs(t, err, repository.ErrEndpointNotFound)
}

func TestEndpointRepositoryListByUserOrdersAndPaginates(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	userID := "user_endpoint_list"
	base := time.Now().UTC().Add(-time.Hour)

	oldest := seedEndpointAt(t, store.Repos, seedProject(t, store.Repos, userID), true, base)
	middle := seedEndpointAt(t, store.Repos, seedProject(t, store.Repos, userID), false, base.Add(time.Second))
	newest := seedEndpointAt(t, store.Repos, seedProject(t, store.Repos, userID), true, base.Add(2*time.Second))
	seedEndpointAt(t, store.Repos, seedProject(t, store.Repos, userID+"_other"), true, base.Add(3*time.Second))

	page1, total, err := store.Repos.Endpoint.ListByProject(ctx, seedProject(t, store.Repos, userID), 2, 0)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	require.Len(t, page1, 2)
	assert.Equal(t, newest.ID, page1[0].ID)
	assert.Equal(t, middle.ID, page1[1].ID)

	page2, total, err := store.Repos.Endpoint.ListByProject(ctx, seedProject(t, store.Repos, userID), 2, 2)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	require.Len(t, page2, 1)
	assert.Equal(t, oldest.ID, page2[0].ID)

	beyond, total, err := store.Repos.Endpoint.ListByProject(ctx, seedProject(t, store.Repos, userID), 2, 10)
	require.NoError(t, err)
	assert.Equal(t, 3, total)
	assert.NotNil(t, beyond)
	assert.Empty(t, beyond)
}

func TestEndpointRepositoryListReturnsEmptySlice(t *testing.T) {
	store := newTestStore(t)

	endpoints, total, err := store.Repos.Endpoint.ListByProject(context.Background(), seedProject(t, store.Repos, "user_without_endpoints"), 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.NotNil(t, endpoints)
	assert.Empty(t, endpoints)
}

func TestEndpointRepositoryUpdate(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_endpoint_update", true)
	newURL := "https://example.com/updated-webhook"

	require.NoError(t, store.Repos.Endpoint.Update(ctx, endpoint.ID, newURL, false))

	got, err := store.Repos.Endpoint.GetByID(ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, newURL, got.URL)
	assert.False(t, got.Enabled)

	err = store.Repos.Endpoint.Update(ctx, uuid.New(), "https://example.com/missing", true)
	require.Error(t, err)
}

func TestEndpointRepositoryDelete(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_endpoint_delete", true)

	require.NoError(t, store.Repos.Endpoint.Delete(ctx, endpoint.ID))

	_, err := store.Repos.Endpoint.GetByID(ctx, endpoint.ID)
	require.Error(t, err)
	require.ErrorIs(t, err, repository.ErrEndpointNotFound)

	require.Error(t, store.Repos.Endpoint.Delete(ctx, uuid.New()))
}

func TestEndpointRepositoryRotateSecret(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	endpoint := seedEndpoint(t, store.Repos, "user_endpoint_rotate", true)
	rotated := []byte("rotated-secret")

	require.NoError(t, store.Repos.Endpoint.RotateSecret(ctx, endpoint.ID, rotated))

	got, err := store.Repos.Endpoint.GetByID(ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, rotated, got.SecretEncrypted)
}

func TestEndpointRepositoryPreservesQuotesAndUnicode(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	url := `https://example.com/webhook?q="hello"&city=Zürich&emoji=🚀`
	secret := []byte(`secret with "quotes" and 日本語`)

	endpoint := newEndpoint(seedProject(t, store.Repos, "user_endpoint_unicode"), true, time.Now().UTC())
	endpoint.URL = url
	endpoint.SecretEncrypted = secret
	require.NoError(t, store.Repos.Endpoint.Create(ctx, endpoint))

	got, err := store.Repos.Endpoint.GetByID(ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, url, got.URL)
	assert.Equal(t, secret, got.SecretEncrypted)
}
