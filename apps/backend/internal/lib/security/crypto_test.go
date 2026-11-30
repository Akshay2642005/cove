package security

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeriveKeyIsDeterministic(t *testing.T) {
	a := DeriveKey("passphrase")
	b := DeriveKey("passphrase")
	assert.Equal(t, a, b)
	assert.Len(t, a, 32)
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := DeriveKey("key")
	ciphertext, err := EncryptSecret("secret value", key)
	require.NoError(t, err)
	plaintext, err := DecryptSecret(ciphertext, key)
	require.NoError(t, err)
	assert.Equal(t, "secret value", plaintext)
}

func TestDecryptWithWrongKeyFails(t *testing.T) {
	key := DeriveKey("key")
	ciphertext, err := EncryptSecret("secret value", key)
	require.NoError(t, err)
	_, err = DecryptSecret(ciphertext, DeriveKey("other"))
	assert.Error(t, err)
}

func TestDecryptTamperedCiphertextFails(t *testing.T) {
	key := DeriveKey("key")
	ciphertext, err := EncryptSecret("secret value", key)
	require.NoError(t, err)
	ciphertext[len(ciphertext)-1] ^= 0xff
	_, err = DecryptSecret(ciphertext, key)
	assert.Error(t, err)
}

func TestGenerateSecretLengthAndUniqueness(t *testing.T) {
	a, err := GenerateSecret()
	require.NoError(t, err)
	b, err := GenerateSecret()
	require.NoError(t, err)
	assert.NotEqual(t, a, b)
	assert.Contains(t, a, "whsec_")
}
