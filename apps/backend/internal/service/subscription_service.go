package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"backend/internal/errs"
	"backend/internal/model"
	"backend/internal/repository"
)

// SubscriptionService handles endpoint subscription business rules.
type SubscriptionService struct {
	repo            *repository.SubscriptionRepository
	endpointService *EndpointService
}

// NewSubscriptionService creates a new SubscriptionService.
func NewSubscriptionService(repo *repository.SubscriptionRepository, endpointService *EndpointService) *SubscriptionService {
	return &SubscriptionService{repo: repo, endpointService: endpointService}
}

// List returns an endpoint's subscriptions after enforcing endpoint ownership.
func (s *SubscriptionService) List(ctx context.Context, endpointID uuid.UUID) ([]model.Subscription, error) {
	if _, err := s.endpointService.GetByID(ctx, endpointID); err != nil {
		return nil, err
	}
	return s.repo.ListByEndpoint(ctx, endpointID)
}

// Replace atomically replaces an endpoint's subscription set.
func (s *SubscriptionService) Replace(ctx context.Context, endpointID uuid.UUID, req model.SetSubscriptionsRequest) ([]model.Subscription, error) {
	if _, err := s.endpointService.GetByID(ctx, endpointID); err != nil {
		return nil, err
	}
	if validateErr := req.Validate(); validateErr != nil {
		return nil, validationProblem(validateErr)
	}
	return s.repo.ReplaceForEndpoint(ctx, endpointID, req.EventTypes)
}

// Delete removes a single subscription after enforcing endpoint ownership.
func (s *SubscriptionService) Delete(ctx context.Context, endpointID, subscriptionID uuid.UUID) error {
	if _, err := s.endpointService.GetByID(ctx, endpointID); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, endpointID, subscriptionID); err != nil {
		if errors.Is(err, repository.ErrSubscriptionNotFound) {
			return errs.ProblemNotFound("Subscription")
		}
		return err
	}
	return nil
}
