package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/repository"
)

const (
	MaxProjectsPerUser = 20
	MaxProjectNameLen  = 100
)

// ProjectService handles project management.
type ProjectService struct {
	repo *repository.ProjectRepository
}

// NewProjectService creates a new ProjectService.
func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) currentUserID(ctx context.Context) (uuid.UUID, error) {
	userIDStr := propagation.UserIDFrom(ctx)
	if userIDStr == "" {
		return uuid.Nil, errs.NewUnauthorizedError("User must be authenticated", false)
	}
	id, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, errs.NewBadRequestError("invalid user id", false, nil, nil, nil)
	}
	return id, nil
}

func validateProjectName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errs.ProblemValidation("Validation failed", []errs.FieldError{{Field: "name", Error: "project name is required"}})
	}
	if len(trimmed) > MaxProjectNameLen {
		return "", errs.ProblemValidation("Validation failed", []errs.FieldError{{Field: "name", Error: "project name must be at most 100 characters"}})
	}
	return trimmed, nil
}

// Create creates a new project for the caller.
func (s *ProjectService) Create(ctx context.Context, req model.CreateProjectRequest) (*model.Project, error) {
	userID, err := s.currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	name, err := validateProjectName(req.Name)
	if err != nil {
		return nil, err
	}
	project, err := s.repo.CreateWithLimit(ctx, userID, name, MaxProjectsPerUser)
	if err != nil {
		if errors.Is(err, repository.ErrProjectNameTaken) {
			return nil, errs.ProblemConflict("Project", "name already exists")
		}
		if errors.Is(err, repository.ErrProjectLimitReached) {
			return nil, errs.ProblemConflict("Project", "project limit reached")
		}
		return nil, err
	}
	return project, nil
}

// List returns all projects for the caller, newest first.
func (s *ProjectService) List(ctx context.Context) ([]model.Project, error) {
	userID, err := s.currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListByUser(ctx, userID)
}

// GetByID returns a project owned by the caller.
func (s *ProjectService) GetByID(ctx context.Context, id uuid.UUID) (*model.Project, error) {
	userID, err := s.currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	project, err := s.repo.GetByIDAndUser(ctx, id, userID)
	if err != nil {
		if errors.Is(err, repository.ErrProjectNotFound) {
			return nil, errs.ProblemNotFound("Project")
		}
		return nil, err
	}
	return project, nil
}
