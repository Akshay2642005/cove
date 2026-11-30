package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/lib/security"
	"backend/internal/model"
	"backend/internal/repository"
)

const (
	MaxAPIKeysPerProject = 10
	MaxAPIKeyNameLen     = 100
)

// APIKeyService handles project API keys.
type APIKeyService struct {
	repo        *repository.APIKeyRepository
	projectRepo *repository.ProjectRepository
}

// NewAPIKeyService creates a new APIKeyService.
func NewAPIKeyService(repo *repository.APIKeyRepository, projectRepo *repository.ProjectRepository) *APIKeyService {
	return &APIKeyService{repo: repo, projectRepo: projectRepo}
}

func (s *APIKeyService) currentProjectID(ctx context.Context) (uuid.UUID, error) {
	projectIDStr := propagation.ProjectIDFrom(ctx)
	if projectIDStr == "" {
		return uuid.Nil, errs.NewUnauthorizedError("Project must be selected", false)
	}
	id, err := uuid.Parse(projectIDStr)
	if err != nil {
		return uuid.Nil, errs.NewBadRequestError("invalid project id", false, nil, nil, nil)
	}
	return id, nil
}

func validateAPIKeyName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", errs.ProblemValidation("Validation failed", []errs.FieldError{{Field: "name", Error: "api key name is required"}})
	}
	if len(trimmed) > MaxAPIKeyNameLen {
		return "", errs.ProblemValidation("Validation failed", []errs.FieldError{{Field: "name", Error: "api key name must be at most 100 characters"}})
	}
	return trimmed, nil
}

// Create creates a new API key and returns the plaintext once.
func (s *APIKeyService) Create(ctx context.Context, req model.CreateAPIKeyRequest) (*model.CreateAPIKeyResponse, error) {
	projectID, err := s.currentProjectID(ctx)
	if err != nil {
		return nil, err
	}
	name, err := validateAPIKeyName(req.Name)
	if err != nil {
		return nil, err
	}
	generated, err := security.GenerateAPIKey()
	if err != nil {
		return nil, err
	}
	key, err := s.repo.CreateWithLimit(ctx, projectID, name, generated.Hash, generated.Prefix, MaxAPIKeysPerProject)
	if err != nil {
		if errors.Is(err, repository.ErrAPIKeyNameTaken) {
			return nil, errs.ProblemConflict("API key", "name already exists")
		}
		if errors.Is(err, repository.ErrAPIKeyLimitReached) {
			return nil, errs.ProblemConflict("API key", "key limit reached")
		}
		return nil, err
	}
	return &model.CreateAPIKeyResponse{
		ID:        key.ID,
		Name:      key.Name,
		KeyPrefix: key.KeyPrefix,
		Key:       generated.Plaintext,
		CreatedAt: key.CreatedAt,
	}, nil
}

// List returns active keys for the project, without plaintext or hash.
func (s *APIKeyService) List(ctx context.Context) ([]model.APIKey, error) {
	projectID, err := s.currentProjectID(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListActiveByProject(ctx, projectID)
}

// Revoke marks a key as revoked. Returns an error if not found or already revoked.
func (s *APIKeyService) Revoke(ctx context.Context, id uuid.UUID) error {
	projectID, err := s.currentProjectID(ctx)
	if err != nil {
		return err
	}
	ok, err := s.repo.Revoke(ctx, projectID, id)
	if err != nil {
		return err
	}
	if !ok {
		return errs.ProblemNotFound("API key")
	}
	return nil
}

// Authenticate validates a plaintext API key and returns the resolved project.
func (s *APIKeyService) Authenticate(ctx context.Context, token string) (*model.AuthenticatedProject, error) {
	if !security.IsAPIKeyFormat(token) {
		return nil, errs.NewUnauthorizedError("Invalid API key", false)
	}
	hash := security.HashAPIKey(token)
	key, err := s.repo.GetActiveByHash(ctx, hash)
	if err != nil {
		return nil, errs.NewUnauthorizedError("Invalid API key", false)
	}
	project, err := s.projectRepo.GetByID(ctx, key.ProjectID)
	if err != nil {
		return nil, errs.NewUnauthorizedError("Invalid API key", false)
	}
	return &model.AuthenticatedProject{ProjectID: project.ID, UserID: project.UserID}, nil
}
