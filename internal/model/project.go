package model

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a tenant project owned by a user.
type Project struct {
	Base
	UserID uuid.UUID `json:"user_id" db:"user_id"`
	Name   string    `json:"name" db:"name"`
}

// CreateProjectRequest is the body of POST /projects.
type CreateProjectRequest struct {
	Name string `json:"name"`
}

func (r *CreateProjectRequest) Validate() error {
	return nil
}

// GetProjectRequest identifies a single project.
type GetProjectRequest struct {
	ID uuid.UUID `param:"id"`
}

func (r *GetProjectRequest) Validate() error { return nil }

// ListProjectsRequest is empty.
type ListProjectsRequest struct{}

func (r ListProjectsRequest) Validate() error { return nil }

// ProjectResponse is returned for project reads.
type ProjectResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ProjectFromModel(p *Project) ProjectResponse {
	return ProjectResponse{
		ID:        p.ID,
		Name:      p.Name,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

// AuthenticatedProject carries the resolved project and owning user.
type AuthenticatedProject struct {
	ProjectID uuid.UUID
	UserID    uuid.UUID
}
