package service_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/lib/security"
	"backend/internal/model"
	testutil "backend/internal/testing"
)

func TestCreateEndpointEncryptsSecretAndDefaultsEnabled(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint, secret, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: testEndpointURL})
	require.NoError(t, err)
	require.NotNil(t, endpoint)

	assert.Equal(t, env.projectID, endpoint.ProjectID, "owner must come from the authenticated context")
	assert.Equal(t, testEndpointURL, endpoint.URL)
	assert.True(t, endpoint.Enabled, "enabled defaults to true")
	assert.NotEqual(t, uuid.Nil, endpoint.ID)
	assert.False(t, endpoint.CreatedAt.IsZero())
	assert.False(t, endpoint.UpdatedAt.IsZero())

	require.NotEmpty(t, secret)
	assert.Regexp(t, `^whsec_[0-9a-f]{64}$`, secret)

	stored, err := env.repos.Endpoint.GetByID(context.Background(), endpoint.ID)
	require.NoError(t, err)
	assert.NotEqual(t, []byte(secret), stored.SecretEncrypted, "plaintext secret must never be stored")
	assert.NotEmpty(t, stored.SecretEncrypted)

	key := security.DeriveKey(env.server.Config.Auth.EncryptionKey)
	decrypted, err := security.DecryptSecret(stored.SecretEncrypted, key)
	require.NoError(t, err)
	assert.Equal(t, secret, decrypted, "stored secret must decrypt with the configured key")

	_, err = security.DecryptSecret(stored.SecretEncrypted, security.DeriveKey("some-other-key"))
	require.Error(t, err, "the stored secret must not decrypt with a different key")

	disabled, _, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{
		URL:     testEndpointURL,
		Enabled: testutil.Ptr(false),
	})
	require.NoError(t, err)
	assert.False(t, disabled.Enabled, "explicit false must be honoured")

	enabled, _, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{
		URL:     testEndpointURL,
		Enabled: testutil.Ptr(true),
	})
	require.NoError(t, err)
	assert.True(t, enabled.Enabled)
}

func TestCreateEndpointRejectsInvalidURL(t *testing.T) {
	env := setupServiceEnv(t)

	invalid := []string{
		"",
		"ftp://example.com/webhook",
		"file:///etc/passwd",
		"http://localhost/webhook",
		"http://webhook.localhost/hook",
		"https://user:pass@93.184.216.34/webhook",
		"not a url at all",
	}
	for i, rawURL := range invalid {
		_, secret, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: rawURL})
		assertStatus(t, err, http.StatusBadRequest)
		assert.Empty(t, secret, "secret %d must not be generated for a rejected URL", i)
	}

	listed, total, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{})
	require.NoError(t, err)
	assert.Empty(t, listed)
	assert.Equal(t, 0, total, "rejected creates must not persist endpoints")
}

func TestListEndpointsDefaultsAndCapsLimit(t *testing.T) {
	env := setupServiceEnv(t)

	const endpoints = model.MaxListLimit + 1
	base := time.Now().UTC().Truncate(time.Microsecond)
	ids := make([]uuid.UUID, 0, endpoints)
	for i := range endpoints {
		endpoint := createEndpointAt(t, env, "user_1", true, base.Add(-time.Duration(i)*time.Second))
		ids = append(ids, endpoint.ID)
	}

	// Another user's endpoint must never appear.
	createEndpointAt(t, env, "user_2", true, base.Add(time.Hour))

	defaulted, total, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{})
	require.NoError(t, err)
	require.Len(t, defaulted, 20, "zero page and limit must fall back to page 1, limit 20")
	assert.Equal(t, endpoints, total)
	assert.Equal(t, ids[0], defaulted[0].ID, "endpoints are ordered by created_at descending")
	assert.Equal(t, ids[19], defaulted[19].ID)

	sameAsPageOne, _, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{Page: 0, Limit: 10})
	require.NoError(t, err)
	explicitPageOne, _, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{Page: 1, Limit: 10})
	require.NoError(t, err)
	require.Len(t, sameAsPageOne, 10)
	assert.Equal(t, ids[:10], endpointIDs(sameAsPageOne))
	assert.Equal(t, endpointIDs(explicitPageOne), endpointIDs(sameAsPageOne))

	secondPage, _, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{Page: 2, Limit: 10})
	require.NoError(t, err)
	require.Len(t, secondPage, 10)
	assert.Equal(t, ids[10:20], endpointIDs(secondPage))

	clamped, clampedTotal, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{Limit: 1000})
	require.NoError(t, err)
	assert.Len(t, clamped, model.MaxListLimit, "limit must be clamped to MaxListLimit")
	assert.Equal(t, endpoints, clampedTotal)

	outOfRange, outOfRangeTotal, err := env.endpoints.List(env.ctx, model.ListEndpointsRequest{Page: 100, Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, outOfRange)
	assert.Equal(t, endpoints, outOfRangeTotal)
}

func TestGetEndpointRejectsOtherUser(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint, _, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: testEndpointURL})
	require.NoError(t, err)

	_, err = env.endpoints.GetByID(projectContext("user_2", uuid.New().String()), endpoint.ID)
	assertStatus(t, err, http.StatusNotFound)

	otherUsers := createEndpoint(t, env, "user_2", true)
	_, err = env.endpoints.GetByID(env.ctx, otherUsers.ID)
	assertStatus(t, err, http.StatusNotFound)

	found, err := env.endpoints.GetByID(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, endpoint.ID, found.ID)
	assert.Equal(t, env.projectID, found.ProjectID)
}

func TestGetEndpointNotFound(t *testing.T) {
	env := setupServiceEnv(t)

	_, err := env.endpoints.GetByID(env.ctx, uuid.New())
	assertStatus(t, err, http.StatusNotFound)
}

func TestUpdateEndpointValidatesURLAndOwnership(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint, _, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: testEndpointURL})
	require.NoError(t, err)

	updatedURL := "https://93.184.216.35/webhook"
	updated, err := env.endpoints.Update(env.ctx, endpoint.ID, model.UpdateEndpointRequest{
		URL:     updatedURL,
		Enabled: testutil.Ptr(false),
	})
	require.NoError(t, err)
	assert.Equal(t, updatedURL, updated.URL)
	assert.False(t, updated.Enabled)

	partial, err := env.endpoints.Update(env.ctx, endpoint.ID, model.UpdateEndpointRequest{})
	require.NoError(t, err)
	assert.Equal(t, updatedURL, partial.URL, "empty url keeps the existing value")
	assert.False(t, partial.Enabled, "nil enabled keeps the existing value")

	_, err = env.endpoints.Update(env.ctx, endpoint.ID, model.UpdateEndpointRequest{
		URL:     "ftp://example.com/webhook",
		Enabled: testutil.Ptr(true),
	})
	assertStatus(t, err, http.StatusBadRequest)

	unchanged, err := env.endpoints.GetByID(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, updatedURL, unchanged.URL, "a rejected update must not change the stored url")
	assert.False(t, unchanged.Enabled, "a rejected update must not change the stored enabled flag")

	_, err = env.endpoints.Update(projectContext("user_2", uuid.New().String()), endpoint.ID, model.UpdateEndpointRequest{
		URL: "https://93.184.216.36/webhook",
	})
	assertStatus(t, err, http.StatusNotFound)

	_, err = env.endpoints.Update(env.ctx, uuid.New(), model.UpdateEndpointRequest{
		URL: "https://93.184.216.36/webhook",
	})
	assertStatus(t, err, http.StatusNotFound)
}

func TestDeleteEndpointOwnership(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint, _, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: testEndpointURL})
	require.NoError(t, err)

	err = env.endpoints.Delete(projectContext("user_2", uuid.New().String()), endpoint.ID)
	assertStatus(t, err, http.StatusNotFound)

	stillThere, err := env.endpoints.GetByID(env.ctx, endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, endpoint.ID, stillThere.ID)

	require.NoError(t, env.endpoints.Delete(env.ctx, endpoint.ID))

	_, err = env.endpoints.GetByID(env.ctx, endpoint.ID)
	assertStatus(t, err, http.StatusNotFound)

	err = env.endpoints.Delete(env.ctx, endpoint.ID)
	assertStatus(t, err, http.StatusNotFound)
}

func TestRotateSecretChangesSecret(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint, originalSecret, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: testEndpointURL})
	require.NoError(t, err)

	before, err := env.repos.Endpoint.GetByID(context.Background(), endpoint.ID)
	require.NoError(t, err)
	beforeCiphertext := append([]byte(nil), before.SecretEncrypted...)

	key := security.DeriveKey(env.server.Config.Auth.EncryptionKey)

	rotatedSecret, err := env.endpoints.RotateSecret(env.ctx, endpoint.ID)
	require.NoError(t, err)
	require.NotEmpty(t, rotatedSecret)
	assert.NotEqual(t, originalSecret, rotatedSecret, "rotation must return a new plaintext secret")

	after, err := env.repos.Endpoint.GetByID(context.Background(), endpoint.ID)
	require.NoError(t, err)
	assert.NotEqual(t, beforeCiphertext, after.SecretEncrypted, "rotation must change the stored ciphertext")

	decrypted, err := security.DecryptSecret(after.SecretEncrypted, key)
	require.NoError(t, err)
	assert.Equal(t, rotatedSecret, decrypted)

	oldPlaintext, err := security.DecryptSecret(beforeCiphertext, key)
	require.NoError(t, err)
	assert.Equal(t, originalSecret, oldPlaintext)

	_, err = env.endpoints.RotateSecret(projectContext("user_2", uuid.New().String()), endpoint.ID)
	assertStatus(t, err, http.StatusNotFound)

	stillRotated, err := env.repos.Endpoint.GetByID(context.Background(), endpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, after.SecretEncrypted, stillRotated.SecretEncrypted)

	_, err = env.endpoints.RotateSecret(env.ctx, uuid.New())
	assertStatus(t, err, http.StatusNotFound)
}

func TestEndpointServiceRequiresAuthenticatedUser(t *testing.T) {
	env := setupServiceEnv(t)

	endpoint, _, err := env.endpoints.Create(env.ctx, model.CreateEndpointRequest{URL: testEndpointURL})
	require.NoError(t, err)

	unauthenticated := context.Background()

	_, _, err = env.endpoints.Create(unauthenticated, model.CreateEndpointRequest{URL: testEndpointURL})
	assertStatus(t, err, http.StatusUnauthorized)

	_, err = env.endpoints.GetByID(unauthenticated, endpoint.ID)
	assertStatus(t, err, http.StatusUnauthorized)

	_, _, err = env.endpoints.List(unauthenticated, model.ListEndpointsRequest{})
	assertStatus(t, err, http.StatusUnauthorized)

	_, err = env.endpoints.Update(unauthenticated, endpoint.ID, model.UpdateEndpointRequest{})
	assertStatus(t, err, http.StatusUnauthorized)

	err = env.endpoints.Delete(unauthenticated, endpoint.ID)
	assertStatus(t, err, http.StatusUnauthorized)

	_, err = env.endpoints.RotateSecret(unauthenticated, endpoint.ID)
	assertStatus(t, err, http.StatusUnauthorized)
}

func endpointIDs(endpoints []model.Endpoint) []uuid.UUID {
	ids := make([]uuid.UUID, len(endpoints))
	for i, endpoint := range endpoints {
		ids[i] = endpoint.ID
	}
	return ids
}
