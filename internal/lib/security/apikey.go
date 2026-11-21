// Package security provides helpers for generating and hashing API keys.
package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// APIKeyPrefix is the prefix used for all HookRelay project API keys.
const APIKeyPrefix = "hrk_"

// APIKeyRandomBytes is the number of random bytes in a key.
const APIKeyRandomBytes = 32

// APIKeyDisplayPrefixLength is how many characters of the plaintext key are
// stored as a display prefix.
const APIKeyDisplayPrefixLength = 12

// GeneratedAPIKey holds the result of generating a new API key.
type GeneratedAPIKey struct {
	Plaintext string
	Hash      string
	Prefix    string
}

// GenerateAPIKey creates a new plaintext API key along with its SHA 256 hash
// and display prefix. The plaintext must be returned to the caller once and
// never stored.
func GenerateAPIKey() (GeneratedAPIKey, error) {
	randomBytes := make([]byte, APIKeyRandomBytes)
	if _, err := rand.Read(randomBytes); err != nil {
		return GeneratedAPIKey{}, fmt.Errorf("generate api key: %w", err)
	}
	plaintext := APIKeyPrefix + base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := HashAPIKey(plaintext)
	prefix := plaintext
	if len(prefix) > APIKeyDisplayPrefixLength {
		prefix = prefix[:APIKeyDisplayPrefixLength]
	}
	return GeneratedAPIKey{Plaintext: plaintext, Hash: hash, Prefix: prefix}, nil
}

// HashAPIKey returns the SHA 256 hex digest of a plaintext API key.
func HashAPIKey(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// IsAPIKeyFormat reports whether the given token has the expected prefix.
func IsAPIKeyFormat(token string) bool {
	return len(token) > len(APIKeyPrefix) && token[:len(APIKeyPrefix)] == APIKeyPrefix
}
