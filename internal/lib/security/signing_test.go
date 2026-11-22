package security

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignWebhook_KnownVector(t *testing.T) {
	timestamp := time.Unix(1700000000, 0)
	body := []byte(`{"a":1}`)

	got := SignWebhook("secret", timestamp, body)

	assert.Equal(t, "v1=49f24e537407743fa4a0242bb63b94b9a47ee99cbbe071ccd8a22550ae411686", got)
}

func TestVerifyWebhook(t *testing.T) {
	timestamp := time.Unix(1700000000, 0)
	body := []byte(`{"a":1}`)
	signature := SignWebhook("secret", timestamp, body)

	require.True(t, VerifyWebhook("secret", timestamp, body, signature))
	require.False(t, VerifyWebhook("other-secret", timestamp, body, signature))
	require.False(t, VerifyWebhook("secret", timestamp, []byte(`{"a":2}`), signature))
	require.False(t, VerifyWebhook("secret", timestamp.Add(time.Second), body, signature))
}
