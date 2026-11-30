package model

import (
	"time"

	"github.com/google/uuid"
)

// APIKey represents a project API key. Only the hash and prefix are stored.
type APIKey struct {
	BaseWithId
	ProjectID uuid.UUID  `json:"project_id" db:"project_id"`
	KeyHash   string     `json:"-" db:"key_hash"`
	KeyPrefix string     `json:"key_prefix" db:"key_prefix"`
	Name      string     `json:"name" db:"name"`
	RevokedAt *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// CreateAPIKeyRequest is the body of POST /api-keys.
type CreateAPIKeyRequest struct {
	Name string `json:"name"`
}

func (r *CreateAPIKeyRequest) Validate() error {
	return nil
}

// GetAPIKeyRequest identifies a single key.
type GetAPIKeyRequest struct {
	ID uuid.UUID `param:"id"`
}

func (r *GetAPIKeyRequest) Validate() error { return nil }

// ListAPIKeysRequest is empty.
type ListAPIKeysRequest struct{}

func (r ListAPIKeysRequest) Validate() error { return nil }

// DeleteAPIKeyRequest identifies a key to revoke.
type DeleteAPIKeyRequest struct {
	ID uuid.UUID `param:"id"`
}

func (r *DeleteAPIKeyRequest) Validate() error { return nil }

// APIKeyResponse is returned for key reads (never includes plaintext or hash).
type APIKeyResponse struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	KeyPrefix string     `json:"key_prefix"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

func APIKeyFromModel(k *APIKey) APIKeyResponse {
	return APIKeyResponse{
		ID:        k.ID,
		Name:      k.Name,
		KeyPrefix: k.KeyPrefix,
		CreatedAt: k.CreatedAt,
		RevokedAt: k.RevokedAt,
	}
}

// CreateAPIKeyResponse includes the plaintext key exactly once.
type CreateAPIKeyResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	KeyPrefix string    `json:"key_prefix"`
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
}
