package model

import (
	"time"

	"github.com/google/uuid"
)

// MaxListLimit caps page size for list endpoints. The request validation
// tag enforces the same bound for HTTP callers; the service clamps
// defensively so direct callers (jobs, future code) can't dump the table.
const MaxListLimit = 100

// Endpoint represents a webhook destination owned by a project.
type Endpoint struct {
	Base
	ProjectID       uuid.UUID `json:"project_id" db:"project_id"`
	URL             string    `json:"url" db:"url"`
	SecretEncrypted []byte    `json:"-" db:"secret_encrypted"`
	Enabled         bool      `json:"enabled" db:"enabled"`
}

// CreateEndpointRequest is the request body for creating an endpoint.
type CreateEndpointRequest struct {
	URL     string `json:"url" validate:"required"`
	Enabled *bool  `json:"enabled" validate:"omitempty"`
}

func (r CreateEndpointRequest) Validate() error {
	return nil
}

// UpdateEndpointRequest is the request body for updating an endpoint.
type UpdateEndpointRequest struct {
	URL     string `json:"url" validate:"omitempty"`
	Enabled *bool  `json:"enabled" validate:"omitempty"`
}

func (r UpdateEndpointRequest) Validate() error {
	return nil
}

// ListEndpointsRequest is the request query parameters for listing endpoints.
type ListEndpointsRequest struct {
	Page  int `query:"page" validate:"omitempty,min=1"`
	Limit int `query:"limit" validate:"omitempty,min=1,max=100"`
}

func (r ListEndpointsRequest) Validate() error {
	return nil
}

// EmptyRequest is used for routes that take no request body.
type EmptyRequest struct{}

func (r EmptyRequest) Validate() error {
	return nil
}

// EndpointResponse is the response body for an endpoint (never includes secret).
type EndpointResponse struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`
	URL       string    `json:"url"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func EndpointFromModel(e *Endpoint) EndpointResponse {
	return EndpointResponse{
		ID:        e.ID,
		ProjectID: e.ProjectID,
		URL:       e.URL,
		Enabled:   e.Enabled,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

// EndpointWithSecretResponse includes the plaintext secret (only at create/rotate).
type EndpointWithSecretResponse struct {
	EndpointResponse
	Secret string `json:"secret"`
}
