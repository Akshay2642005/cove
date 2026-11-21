package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/repository"
)

// UserService handles user provisioning.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a new UserService.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// EnsureUser provisions or updates a user from Clerk claims.
func (s *UserService) EnsureUser(ctx context.Context, externalAuthID string, email *string) (*model.User, error) {
	if externalAuthID == "" {
		return nil, errs.NewUnauthorizedError("missing user identity", false)
	}
	user, err := s.repo.EnsureByExternalID(ctx, externalAuthID, email)
	if err != nil {
		return nil, err
	}
	// keep propagation in sync for callers that read it
	_ = propagation.UserIDFrom(ctx)
	return user, nil
}

// GetByID retrieves a user by internal id.
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, errs.ProblemNotFound("User")
		}
		return nil, err
	}
	return user, nil
}
