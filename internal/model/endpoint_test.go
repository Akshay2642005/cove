package model

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEndpointFromModelExcludesSecret(t *testing.T) {
	endpoint := &Endpoint{
		Base:            Base{BaseWithId: BaseWithId{ID: uuid.New()}},
		ProjectID:       uuid.New(),
		URL:             "https://example.com/webhook",
		SecretEncrypted: []byte("secret-bytes"),
		Enabled:         true,
	}
	resp := EndpointFromModel(endpoint)
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	s := string(b)
	assert.NotContains(t, s, "secret")
	assert.NotContains(t, s, "secret_encrypted")
	assert.Contains(t, s, endpoint.URL)
}

func TestEndpointWithSecretResponseJSON(t *testing.T) {
	resp := EndpointWithSecretResponse{
		EndpointResponse: EndpointResponse{ID: uuid.New(), URL: "https://example.com", Enabled: true},
		Secret:           "whsec_test",
	}
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.Contains(t, string(b), "whsec_test")
}

func TestEndpointResponseFieldNames(t *testing.T) {
	resp := EndpointResponse{ID: uuid.New(), URL: "https://example.com", Enabled: true}
	b, err := json.Marshal(resp)
	require.NoError(t, err)
	s := string(b)
	assert.Contains(t, s, "\"url\"")
	assert.Contains(t, s, "\"enabled\"")
	assert.Contains(t, s, "\"created_at\"")
	assert.Contains(t, s, "\"updated_at\"")
}
