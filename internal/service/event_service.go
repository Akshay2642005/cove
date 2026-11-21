package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/validation"
)

// EventService handles event ingestion and retrieval.
type EventService struct {
	repo         *repository.EventRepository
	deliveryRepo *repository.DeliveryRepository
}

// NewEventService creates a new EventService.
func NewEventService(repo *repository.EventRepository, deliveryRepo *repository.DeliveryRepository) *EventService {
	return &EventService{repo: repo, deliveryRepo: deliveryRepo}
}

func authenticatedProjectID(ctx context.Context) (uuid.UUID, error) {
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

func validationProblem(err error) error {
	var custom validation.CustomValidationErrors
	if errors.As(err, &custom) {
		fields := make([]errs.FieldError, len(custom))
		for i, fieldErr := range custom {
			fields[i] = errs.FieldError{Field: fieldErr.Field, Error: fieldErr.Message}
		}
		return errs.ProblemValidation("Validation failed", fields)
	}
	return errs.NewBadRequestError(err.Error(), false, nil, nil, nil)
}

// Ingest persists an event and its pending delivery records idempotently.
func (s *EventService) Ingest(ctx context.Context, idempotencyKey string, req model.CreateEventRequest) (*model.CreateEventResponse, error) {
	projectID, err := authenticatedProjectID(ctx)
	if err != nil {
		return nil, err
	}

	if validateErr := req.Validate(); validateErr != nil {
		return nil, validationProblem(validateErr)
	}

	key, err := normalizeIdempotencyKey(idempotencyKey)
	if err != nil {
		return nil, err
	}

	canonicalPayload, err := canonicalizePayload(req.Data)
	if err != nil {
		return nil, err
	}
	requestHash := eventRequestHash(req.Type, canonicalPayload)

	existing, getErr := s.repo.GetByProjectAndIdempotencyKey(ctx, projectID, key)
	switch {
	case getErr == nil:
		return s.existingEventResponse(ctx, existing, requestHash)
	case !errors.Is(getErr, repository.ErrEventNotFound):
		return nil, getErr
	}

	event := &model.Event{
		ID:             uuid.New(),
		ProjectID:      projectID,
		EventType:      req.Type,
		Payload:        canonicalPayload,
		IdempotencyKey: &key,
		RequestHash:    requestHash,
		CreatedAt:      time.Now().UTC(),
	}

	deliveriesCreated, createErr := s.repo.CreateWithDeliveries(ctx, event)
	if createErr != nil {
		// A concurrent request may have committed the same idempotency key
		// between our lookup and insert. Resolve the committed event instead
		// of surfacing the database error.
		if isUniqueViolation(createErr) {
			committed, fetchErr := s.repo.GetByProjectAndIdempotencyKey(ctx, projectID, key)
			if fetchErr == nil {
				return s.existingEventResponse(ctx, committed, requestHash)
			}
		}
		return nil, createErr
	}

	return &model.CreateEventResponse{
		ID:                event.ID,
		ProjectID:         event.ProjectID,
		Type:              event.EventType,
		CreatedAt:         event.CreatedAt,
		DeliveriesCreated: deliveriesCreated,
	}, nil
}

// List returns a page of the caller's events and the total count.
func (s *EventService) List(ctx context.Context, req model.ListEventsRequest) ([]model.Event, int, error) {
	projectID, err := authenticatedProjectID(ctx)
	if err != nil {
		return nil, 0, err
	}
	if validateErr := req.Validate(); validateErr != nil {
		return nil, 0, validationProblem(validateErr)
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

	return s.repo.ListByProject(ctx, projectID, req.Type, limit, offset)
}

// GetByID returns an event with its delivery summaries, enforcing ownership.
func (s *EventService) GetByID(ctx context.Context, id uuid.UUID) (*model.EventDetailResponse, error) {
	projectID, err := authenticatedProjectID(ctx)
	if err != nil {
		return nil, err
	}

	event, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEventNotFound) {
			return nil, errs.ProblemNotFound("Event")
		}
		return nil, err
	}
	if event.ProjectID != projectID {
		return nil, errs.ProblemNotFound("Event")
	}

	deliveries, err := s.deliveryRepo.ListByEventID(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	summaries := make([]model.DeliverySummaryResponse, len(deliveries))
	for i, delivery := range deliveries {
		summaries[i] = model.DeliverySummaryFromModel(&delivery)
	}

	response := model.EventDetailFromModel(event, summaries)
	return &response, nil
}

func (s *EventService) existingEventResponse(ctx context.Context, event *model.Event, requestHash string) (*model.CreateEventResponse, error) {
	if event.RequestHash != requestHash {
		return nil, errs.NewConflictError("Idempotency-Key has already been used with a different request", false)
	}

	deliveriesCreated, err := s.deliveryRepo.CountByEventID(ctx, event.ID)
	if err != nil {
		return nil, err
	}

	return &model.CreateEventResponse{
		ID:                event.ID,
		ProjectID:         event.ProjectID,
		Type:              event.EventType,
		CreatedAt:         event.CreatedAt,
		DeliveriesCreated: deliveriesCreated,
	}, nil
}

// normalizeIdempotencyKey trims and validates an Idempotency-Key header value.
func normalizeIdempotencyKey(key string) (string, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return "", errs.NewBadRequestError("Idempotency-Key header is required", false, nil, nil, nil)
	}
	if len(trimmed) > model.MaxIdempotencyKeyLength {
		return "", errs.NewBadRequestError("Idempotency-Key must be at most 255 characters", false, nil, nil, nil)
	}
	for _, r := range trimmed {
		if r < 0x21 || r > 0x7e {
			return "", errs.NewBadRequestError("Idempotency-Key must contain only printable ASCII characters", false, nil, nil, nil)
		}
	}
	return trimmed, nil
}

// canonicalizePayload decodes the payload and re-encodes it so that whitespace
// and object key ordering do not affect request equivalence.
func canonicalizePayload(raw json.RawMessage) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, errs.NewBadRequestError("payload must be valid JSON", false, nil, nil, nil)
	}
	if _, ok := value.(map[string]any); !ok {
		return nil, errs.NewBadRequestError("payload must be a JSON object", false, nil, nil, nil)
	}

	canonical, err := json.Marshal(value)
	if err != nil {
		return nil, errs.NewBadRequestError("payload could not be encoded", false, nil, nil, nil)
	}
	return canonical, nil
}

// eventRequestHash returns a stable hash of the logical event request.
func eventRequestHash(eventType string, canonicalPayload []byte) string {
	hasher := sha256.New()
	_, _ = hasher.Write([]byte(eventType))
	_, _ = hasher.Write([]byte{0})
	_, _ = hasher.Write(canonicalPayload)
	return hex.EncodeToString(hasher.Sum(nil))
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
