package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/lib/security"
	"backend/internal/model"
	"backend/internal/repository"
)

// EndpointService handles business logic for endpoints.
type EndpointService struct {
	repo     *repository.EndpointRepository
	keyBytes []byte
}

// NewEndpointService creates a new EndpointService. An optional encryption key
// may be provided; when omitted a development default is used.
func NewEndpointService(repo *repository.EndpointRepository, encryptionKeys ...string) *EndpointService {
	key := ""
	if len(encryptionKeys) > 0 {
		key = encryptionKeys[0]
	}
	if key == "" {
		key = "dev-only-endpoint-encryption-key"
	}
	return &EndpointService{
		repo:     repo,
		keyBytes: security.DeriveKey(key),
	}
}

func (s *EndpointService) currentUserID(ctx context.Context) (string, error) {
	userID := propagation.UserIDFrom(ctx)
	if userID == "" {
		return "", errs.NewUnauthorizedError("User must be authenticated", false)
	}
	return userID, nil
}

// Create creates a new endpoint.
func (s *EndpointService) Create(ctx context.Context, req model.CreateEndpointRequest) (*model.Endpoint, string, error) { //nolint:lll // lint exception
	userID, err := s.currentUserID(ctx)
	if err != nil {
		return nil, "", err
	}

	if err := security.ValidateDestinationURL(ctx, req.URL); err != nil { //nolint:govet // lint exception
		return nil, "", errs.NewBadRequestError(err.Error(), false, nil, nil, nil)
	}

	secret, err := security.GenerateSecret()
	if err != nil {
		return nil, "", err
	}
	encrypted, err := security.EncryptSecret(secret, s.keyBytes)
	if err != nil {
		return nil, "", err
	}

	now := time.Now().UTC()
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: now},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: now},
		},
		UserID:          userID,
		URL:             req.URL,
		SecretEncrypted: encrypted,
		Enabled:         enabled,
	}

	if err := s.repo.Create(ctx, endpoint); err != nil { //nolint:govet // lint exception
		return nil, "", err
	}
	return endpoint, secret, nil
}

// GetByID retrieves an endpoint by ID, enforcing ownership.
func (s *EndpointService) GetByID(ctx context.Context, id uuid.UUID) (*model.Endpoint, error) {
	endpoint, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if endpoint == nil {
		return nil, errs.ProblemNotFound("Endpoint")
	}
	userID, err := s.currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if endpoint.UserID != userID {
		return nil, errs.NewForbiddenError("you do not have permission to access this endpoint", false)
	}
	return endpoint, nil
}

// List returns a paginated list of endpoints owned by the caller.
func (s *EndpointService) List(ctx context.Context, req model.ListEndpointsRequest) ([]model.Endpoint, int, error) {
	userID, err := s.currentUserID(ctx)
	if err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > model.MaxListLimit {
		limit = model.MaxListLimit
	}
	offset := (page - 1) * limit

	return s.repo.ListByUser(ctx, userID, limit, offset)
}

// Update modifies an endpoint.
func (s *EndpointService) Update(ctx context.Context, id uuid.UUID, req model.UpdateEndpointRequest) (*model.Endpoint, error) { //nolint:lll // lint exception
	endpoint, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	url := endpoint.URL
	if req.URL != "" {
		if err := security.ValidateDestinationURL(ctx, req.URL); err != nil { //nolint:govet // lint exception
			return nil, errs.NewBadRequestError(err.Error(), false, nil, nil, nil)
		}
		url = req.URL
	}
	enabled := endpoint.Enabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	if err := s.repo.Update(ctx, id, url, enabled); err != nil { //nolint:govet // lint exception
		return nil, err
	}
	return s.GetByID(ctx, id)
}

// Delete removes an endpoint.
func (s *EndpointService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.GetByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

// RotateSecret generates and stores a new signing secret.
func (s *EndpointService) RotateSecret(ctx context.Context, id uuid.UUID) (string, error) {
	if _, err := s.GetByID(ctx, id); err != nil {
		return "", err
	}

	secret, err := security.GenerateSecret()
	if err != nil {
		return "", err
	}
	encrypted, err := security.EncryptSecret(secret, s.keyBytes)
	if err != nil {
		return "", err
	}
	if err := s.repo.RotateSecret(ctx, id, encrypted); err != nil { //nolint:govet // lint exception
		return "", err
	}
	return secret, nil
}
