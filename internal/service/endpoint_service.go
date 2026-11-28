package service

import (
	"context"
	"errors"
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
	policy   *security.DestinationPolicy
}

// NewEndpointService creates a new EndpointService. An optional encryption key
// may be provided; when omitted a development default is used.
func NewEndpointService(repo *repository.EndpointRepository, encryptionKeys ...string) *EndpointService {
	return NewEndpointServiceWithPolicy(repo, nil, encryptionKeys...)
}

// NewEndpointServiceWithPolicy creates an EndpointService with an SSRF policy.
func NewEndpointServiceWithPolicy(repo *repository.EndpointRepository, policy *security.DestinationPolicy, encryptionKeys ...string) *EndpointService {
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
		policy:   policy,
	}
}

// SetDestinationPolicy replaces the SSRF policy used for endpoint validation.
func (s *EndpointService) SetDestinationPolicy(policy *security.DestinationPolicy) {
	s.policy = policy
}

func (s *EndpointService) validateDestination(ctx context.Context, raw string) error {
	if s.policy == nil {
		return security.ValidateDestinationURL(ctx, raw)
	}
	return security.ValidateDestinationURLWithPolicy(ctx, raw, s.policy)
}

func (s *EndpointService) currentProjectID(ctx context.Context) (uuid.UUID, error) {
	projectIDStr := propagation.ProjectIDFrom(ctx)
	if projectIDStr == "" {
		return uuid.Nil, errs.NewUnauthorizedError("Project must be selected", false)
	}
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return uuid.Nil, errs.NewBadRequestError("invalid project id", false, nil, nil, nil)
	}
	return projectID, nil
}

// Create creates a new endpoint.
func (s *EndpointService) Create(ctx context.Context, req model.CreateEndpointRequest) (*model.Endpoint, string, error) {
	projectID, err := s.currentProjectID(ctx)
	if err != nil {
		return nil, "", err
	}

	if validateErr := s.validateDestination(ctx, req.URL); validateErr != nil {
		return nil, "", errs.NewBadRequestError(validateErr.Error(), false, nil, nil, nil)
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
		ProjectID:       projectID,
		URL:             req.URL,
		SecretEncrypted: encrypted,
		Enabled:         enabled,
	}

	if createErr := s.repo.Create(ctx, endpoint); createErr != nil {
		return nil, "", createErr
	}
	return endpoint, secret, nil
}

// GetByID retrieves an endpoint by ID, enforcing ownership.
func (s *EndpointService) GetByID(ctx context.Context, id uuid.UUID) (*model.Endpoint, error) {
	endpoint, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEndpointNotFound) {
			return nil, errs.ProblemNotFound("Endpoint")
		}
		return nil, err
	}
	if endpoint == nil {
		return nil, errs.ProblemNotFound("Endpoint")
	}
	projectID, err := s.currentProjectID(ctx)
	if err != nil {
		return nil, err
	}
	if endpoint.ProjectID != projectID {
		return nil, errs.ProblemNotFound("Endpoint")
	}
	return endpoint, nil
}

// List returns a paginated list of endpoints owned by the caller.
func (s *EndpointService) List(ctx context.Context, req model.ListEndpointsRequest) ([]model.Endpoint, int, error) {
	projectID, err := s.currentProjectID(ctx)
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

	return s.repo.ListByProject(ctx, projectID, limit, offset)
}

// Update modifies an endpoint.
func (s *EndpointService) Update(ctx context.Context, id uuid.UUID, req model.UpdateEndpointRequest) (*model.Endpoint, error) {
	endpoint, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	url := endpoint.URL
	if req.URL != "" {
		if validateErr := s.validateDestination(ctx, req.URL); validateErr != nil {
			return nil, errs.NewBadRequestError(validateErr.Error(), false, nil, nil, nil)
		}
		url = req.URL
	}
	enabled := endpoint.Enabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	if updateErr := s.repo.Update(ctx, id, url, enabled); updateErr != nil {
		return nil, updateErr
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
	if rotateErr := s.repo.RotateSecret(ctx, id, encrypted); rotateErr != nil {
		return "", rotateErr
	}
	return secret, nil
}

// DecryptSecret decrypts an endpoint signing secret for delivery signing.
func (s *EndpointService) DecryptSecret(ciphertext []byte) (string, error) {
	return security.DecryptSecret(ciphertext, s.keyBytes)
}
