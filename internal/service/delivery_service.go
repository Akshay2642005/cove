package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"backend/internal/config"
	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/lib/security"
	"backend/internal/lib/webhook"
	"backend/internal/model"
	coveotel "backend/internal/otel"
	"backend/internal/repository"
)

// DeliveryService executes persisted deliveries and records the outcome of
// each attempt. Retries are scheduled in the database and dispatched through
// the transactional outbox; Asynq is transport only.
type DeliveryService struct {
	deliveries *repository.DeliveryRepository
	outbox     *repository.OutboxRepository
	endpoints  *EndpointService
	users      *repository.UserRepository
	client     *webhook.Client
	cfg        config.DeliveryConfig
	logger     *zerolog.Logger
	metrics    *DeliveryMetrics

	// Now and RandFloat are injectable for deterministic tests.
	Now       func() time.Time
	RandFloat func() float64
}

func NewDeliveryService(
	deliveries *repository.DeliveryRepository,
	outbox *repository.OutboxRepository,
	endpoints *EndpointService,
	client *webhook.Client,
	cfg config.DeliveryConfig,
	logger *zerolog.Logger,
	metrics *DeliveryMetrics,
) *DeliveryService {
	cfg = config.NormalizeDeliveryConfig(cfg)
	return &DeliveryService{
		deliveries: deliveries,
		outbox:     outbox,
		endpoints:  endpoints,
		client:     client,
		cfg:        cfg,
		logger:     logger,
		metrics:    metrics,
		Now:        func() time.Time { return time.Now().UTC() },
		RandFloat:  rand.Float64,
	}
}

// ExecuteDelivery claims and performs one delivery attempt. It returns nil for
// duplicate tasks, terminal deliveries, and every persisted HTTP outcome. A
// non-nil error means the outcome could not be persisted.
func (s *DeliveryService) ExecuteDelivery(ctx context.Context, deliveryID uuid.UUID) error {
	ctx, span := otel.Tracer(coveotel.TracerName).Start(ctx, "delivery.execute")
	defer span.End()
	span.SetAttributes(attribute.String("delivery.id", deliveryID.String()))

	claimCtx, claimSpan := otel.Tracer(coveotel.TracerName).Start(ctx, "delivery.claim")
	claimSpan.SetAttributes(attribute.String("delivery.id", deliveryID.String()))
	delivery, err := s.deliveries.ClaimForAttempt(claimCtx, deliveryID, s.cfg.MaxAttempts)
	if err != nil {
		recordSpanError(claimSpan, err)
	}
	claimSpan.End()
	if err != nil {
		if errors.Is(err, repository.ErrDeliveryNotClaimable) {
			span.SetAttributes(attribute.String("delivery.outcome", "not_claimable"))
			return nil
		}
		recordSpanError(span, err)
		return fmt.Errorf("claim delivery: %w", err)
	}

	loadCtx, loadSpan := otel.Tracer(coveotel.TracerName).Start(ctx, "delivery.load_execution")
	loadSpan.SetAttributes(attribute.String("delivery.id", deliveryID.String()))
	execution, err := s.deliveries.GetExecution(loadCtx, deliveryID)
	if err != nil {
		recordSpanError(loadSpan, err)
	}
	loadSpan.End()
	if err != nil {
		if errors.Is(err, repository.ErrDeliveryNotFound) {
			span.SetAttributes(attribute.String("delivery.outcome", "not_found"))
			return nil
		}
		recordSpanError(span, err)
		return fmt.Errorf("load delivery execution: %w", err)
	}

	span.SetAttributes(
		attribute.String("event.id", execution.Event.ID.String()),
		attribute.String("endpoint.id", execution.Endpoint.ID.String()),
		attribute.String("project.id", execution.Event.ProjectID.String()),
	)

	if !execution.Endpoint.Enabled {
		return s.fail(ctx, delivery, execution.Event.ProjectID, nil, "endpoint disabled", 0)
	}
	if execution.Endpoint.ProjectID != execution.Event.ProjectID {
		return s.fail(ctx, delivery, execution.Event.ProjectID, nil, "event and endpoint project mismatch", 0)
	}

	secret, err := s.endpoints.DecryptSecret(execution.Endpoint.SecretEncrypted)
	if err != nil {
		s.logger.Error().Err(err).
			Str("delivery_id", deliveryID.String()).
			Str("endpoint_id", execution.Endpoint.ID.String()).
			Str("trace_id", coveotel.TraceID(ctx)).
			Msg("Failed to decrypt endpoint secret")
		return s.fail(ctx, delivery, execution.Event.ProjectID, nil, "failed to decrypt endpoint secret", 0)
	}

	now := s.Now().UTC()
	timestamp := now.Unix()
	signature := security.SignWebhook(secret, now, execution.Event.Payload)

	headers := http.Header{}
	headers.Set("Content-Type", "application/json")
	headers.Set("User-Agent", s.cfg.UserAgent)
	headers.Set("X-Cove-Event", execution.Event.ID.String())
	headers.Set("X-Cove-Delivery", deliveryID.String())
	headers.Set("X-Cove-Timestamp", strconv.FormatInt(timestamp, 10))
	headers.Set("X-Cove-Signature", signature)

	started := time.Now()
	response, deliverErr := s.client.Deliver(ctx, webhook.Request{
		URL:     execution.Endpoint.URL,
		Headers: headers,
		Body:    execution.Event.Payload,
	})
	durationMS := int(time.Since(started).Milliseconds())

	if deliverErr != nil {
		outcome := webhookOutcome{
			projectID:  execution.Event.ProjectID,
			durationMS: durationMS,
			errorText:  fmt.Sprintf("request failed: %v", deliverErr),
		}
		permanent := errors.Is(deliverErr, webhook.ErrDestinationRejected)
		if permanent {
			return s.failWithOutcome(ctx, delivery, outcome)
		}
		return s.retryOrFail(ctx, delivery, outcome)
	}

	status := response.StatusCode
	outcome := webhookOutcome{
		projectID:  execution.Event.ProjectID,
		durationMS: durationMS,
		statusCode: &status,
		body:       sanitizeBody(response.Body),
	}

	switch {
	case status >= 200 && status < 300:
		return s.deliver(ctx, delivery, outcome)
	case status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= 500:
		return s.retryOrFail(ctx, delivery, outcome)
	default:
		outcome.errorText = fmt.Sprintf("non-retryable response status %d", status)
		return s.failWithOutcome(ctx, delivery, outcome)
	}
}

// RecoverStale re-drives deliveries whose worker lease expired.
func (s *DeliveryService) RecoverStale(ctx context.Context) (int, error) {
	rows, err := s.deliveries.ListStaleProcessing(ctx, s.cfg.ProcessingLease)
	if err != nil {
		return 0, fmt.Errorf("list stale deliveries: %w", err)
	}

	recovered := 0
	for _, delivery := range rows {
		txErr := s.deliveries.WithTx(ctx, func(tx pgx.Tx) error {
			if delivery.Attempts >= s.cfg.MaxAttempts {
				return s.deliveries.MarkFailed(ctx, tx, delivery.ID, nil, "delivery lease expired")
			}
			// Schedule slightly in the past so a retry is immediately claimable
			// even when the service clock is ahead of the database clock.
			next := s.Now().UTC().Add(-time.Second)
			if schedErr := s.deliveries.MarkRetryScheduled(ctx, tx, delivery.ID, next, nil, "delivery lease expired"); schedErr != nil {
				return schedErr
			}
			return s.enqueueOutbox(ctx, tx, delivery.ID, next)
		})
		if txErr != nil {
			s.logger.Error().Err(txErr).
				Str("delivery_id", delivery.ID.String()).
				Msg("Failed to recover stale delivery")
			continue
		}
		recovered++
	}
	return recovered, nil
}

type webhookOutcome struct {
	projectID  uuid.UUID
	durationMS int
	statusCode *int
	body       *string
	errorText  string
}

func (s *DeliveryService) deliver(ctx context.Context, delivery *model.Delivery, outcome webhookOutcome) error {
	err := s.deliveries.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.createAttempt(ctx, tx, delivery, outcome); err != nil {
			return err
		}
		return s.deliveries.MarkDelivered(ctx, tx, delivery.ID, *outcome.statusCode)
	})
	if err != nil {
		s.logger.Error().Err(err).
			Str("delivery_id", delivery.ID.String()).
			Str("trace_id", coveotel.TraceID(ctx)).
			Msg("Failed to persist delivered outcome")
		return err
	}
	s.metrics.recordAttempt(ctx, model.DeliveryStatusDelivered, outcome.statusCode, delivery.ReplayOfDeliveryID != nil, outcome.durationMS)
	s.logOutcome(ctx, delivery, outcome, model.DeliveryStatusDelivered)
	return nil
}

func (s *DeliveryService) retryOrFail(ctx context.Context, delivery *model.Delivery, outcome webhookOutcome) error {
	if delivery.Attempts >= s.cfg.MaxAttempts {
		if outcome.errorText == "" && outcome.statusCode != nil {
			outcome.errorText = fmt.Sprintf("retryable response status %d", *outcome.statusCode)
		}
		return s.failWithOutcome(ctx, delivery, outcome)
	}

	next := s.Now().UTC().Add(s.backoff(delivery.Attempts))
	if outcome.errorText == "" && outcome.statusCode != nil {
		outcome.errorText = fmt.Sprintf("retryable response status %d", *outcome.statusCode)
	}

	err := s.deliveries.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.createAttempt(ctx, tx, delivery, outcome); err != nil {
			return err
		}
		if err := s.deliveries.MarkRetryScheduled(ctx, tx, delivery.ID, next, outcome.statusCode, truncateError(outcome.errorText)); err != nil {
			return err
		}
		return s.enqueueOutbox(ctx, tx, delivery.ID, next)
	})
	if err != nil {
		s.logger.Error().Err(err).
			Str("delivery_id", delivery.ID.String()).
			Str("trace_id", coveotel.TraceID(ctx)).
			Msg("Failed to persist retry outcome")
		return err
	}
	s.metrics.recordAttempt(ctx, model.DeliveryStatusRetryScheduled, outcome.statusCode, delivery.ReplayOfDeliveryID != nil, outcome.durationMS)
	s.metrics.recordRetry(ctx, delivery.ReplayOfDeliveryID != nil)
	s.logOutcome(ctx, delivery, outcome, model.DeliveryStatusRetryScheduled)
	return nil
}

func (s *DeliveryService) fail(ctx context.Context, delivery *model.Delivery, projectID uuid.UUID, statusCode *int, message string, durationMS int) error {
	return s.failWithOutcome(ctx, delivery, webhookOutcome{
		projectID:  projectID,
		durationMS: durationMS,
		statusCode: statusCode,
		errorText:  message,
	})
}

func (s *DeliveryService) failWithOutcome(ctx context.Context, delivery *model.Delivery, outcome webhookOutcome) error {
	err := s.deliveries.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.createAttempt(ctx, tx, delivery, outcome); err != nil {
			return err
		}
		return s.deliveries.MarkFailed(ctx, tx, delivery.ID, outcome.statusCode, truncateError(outcome.errorText))
	})
	if err != nil {
		s.logger.Error().Err(err).
			Str("delivery_id", delivery.ID.String()).
			Str("trace_id", coveotel.TraceID(ctx)).
			Msg("Failed to persist failed outcome")
		return err
	}
	s.metrics.recordAttempt(ctx, model.DeliveryStatusFailed, outcome.statusCode, delivery.ReplayOfDeliveryID != nil, outcome.durationMS)
	s.metrics.recordDeadLetter(ctx, delivery.ReplayOfDeliveryID != nil)
	s.logOutcome(ctx, delivery, outcome, model.DeliveryStatusFailed)
	return nil
}

func (s *DeliveryService) createAttempt(ctx context.Context, tx pgx.Tx, delivery *model.Delivery, outcome webhookOutcome) error {
	attempt := &model.DeliveryAttempt{
		ID:             uuid.New(),
		DeliveryID:     delivery.ID,
		AttemptNumber:  delivery.Attempts,
		ResponseStatus: outcome.statusCode,
		ResponseBody:   outcome.body,
		DurationMS:     outcome.durationMS,
		AttemptedAt:    s.Now().UTC(),
		IsReplay:       delivery.ReplayOfDeliveryID != nil,
	}
	if outcome.errorText != "" {
		text := truncateError(outcome.errorText)
		attempt.Error = &text
	}
	return s.deliveries.CreateAttempt(ctx, tx, attempt)
}

func truncateError(text string) string {
	const maxErrorBytes = 1024
	if len(text) <= maxErrorBytes {
		return text
	}
	return text[:maxErrorBytes]
}

func (s *DeliveryService) enqueueOutbox(ctx context.Context, tx pgx.Tx, deliveryID uuid.UUID, availableAt time.Time) error {
	payload, err := json.Marshal(model.OutboxDeliveryPayload{DeliveryID: deliveryID.String()})
	if err != nil {
		return fmt.Errorf("marshal outbox payload: %w", err)
	}
	return s.outbox.Enqueue(ctx, tx, &model.OutboxMessage{
		ID:          uuid.New(),
		AggregateID: deliveryID,
		MessageType: model.OutboxMessageDeliveryRequested,
		Payload:     payload,
		Status:      model.OutboxStatusPending,
		AvailableAt: availableAt,
		CreatedAt:   s.Now().UTC(),
	})
}

func (s *DeliveryService) logOutcome(ctx context.Context, delivery *model.Delivery, outcome webhookOutcome, status string) {
	event := s.logger.Info()
	if status == model.DeliveryStatusFailed {
		event = s.logger.Warn()
	}
	statusCode := 0
	if outcome.statusCode != nil {
		statusCode = *outcome.statusCode
	}
	event = event.
		Str("delivery_id", delivery.ID.String()).
		Str("event_id", delivery.EventID.String()).
		Str("endpoint_id", delivery.EndpointID.String()).
		Int("attempt", delivery.Attempts).
		Int("status_code", statusCode).
		Int("duration_ms", outcome.durationMS).
		Str("outcome", status).
		Bool("is_replay", delivery.ReplayOfDeliveryID != nil)
	if outcome.projectID != uuid.Nil {
		event = event.Str("project_id", outcome.projectID.String())
	}
	if outcome.errorText != "" {
		event = event.Str("error", truncateError(outcome.errorText))
	}
	if traceID := coveotel.TraceID(ctx); traceID != "" {
		event = event.Str("trace_id", traceID)
	}
	event.Msg("Delivery attempt finished")
}

// backoff returns the retry delay for a completed attempt, using exponential
// growth with full jitter.
func (s *DeliveryService) backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	base := float64(s.cfg.InitialBackoff) * math.Pow(s.cfg.BackoffMultiplier, float64(attempt-1))
	capped := math.Min(base, float64(s.cfg.MaxBackoff))
	if capped <= 0 {
		return 0
	}
	return time.Duration(s.RandFloat() * capped)
}

func sanitizeBody(body []byte) *string {
	if len(body) == 0 {
		return nil
	}
	value := strings.ToValidUTF8(string(body), "\uFFFD")
	return &value
}

// ListDeliveries returns project-scoped deliveries with filters applied.
func (s *DeliveryService) ListDeliveries(ctx context.Context, projectID uuid.UUID, filter model.DeliveryListFilter) ([]model.DeliveryDetailResponse, int, error) {
	if projectID == uuid.Nil {
		pid, err := authenticatedProjectID(ctx)
		if err != nil {
			return nil, 0, err
		}
		projectID = pid
	}

	if filter.Status != "" {
		switch filter.Status {
		case model.DeliveryStatusPending, model.DeliveryStatusProcessing,
			model.DeliveryStatusDelivered, model.DeliveryStatusRetryScheduled,
			model.DeliveryStatusFailed:
		default:
			return nil, 0, errs.NewBadRequestError("invalid status filter", false, nil, nil, nil)
		}
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > model.MaxListLimit {
		filter.Limit = model.MaxListLimit
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	deliveries, total, err := s.deliveries.ListByProject(ctx, projectID, filter)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.DeliveryDetailResponse, len(deliveries))
	for i := range deliveries {
		out[i] = model.DeliveryDetailFromModel(&deliveries[i])
	}
	return out, total, nil
}

// GetDelivery returns a single delivery, enforcing project ownership.
func (s *DeliveryService) GetDelivery(ctx context.Context, projectID uuid.UUID, deliveryID uuid.UUID) (*model.DeliveryDetailResponse, error) {
	if projectID == uuid.Nil {
		pid, err := authenticatedProjectID(ctx)
		if err != nil {
			return nil, err
		}
		projectID = pid
	}
	delivery, err := s.deliveries.GetByIDAndProject(ctx, deliveryID, projectID)
	if err != nil {
		if errors.Is(err, repository.ErrDeliveryNotFound) {
			return nil, errs.ProblemNotFound("Delivery")
		}
		return nil, err
	}
	resp := model.DeliveryDetailFromModel(delivery)
	return &resp, nil
}

// ListDeliveryAttempts returns the immutable attempt history for a delivery.
func (s *DeliveryService) ListDeliveryAttempts(ctx context.Context, projectID uuid.UUID, deliveryID uuid.UUID) ([]model.DeliveryAttemptResponse, error) {
	if projectID == uuid.Nil {
		pid, err := authenticatedProjectID(ctx)
		if err != nil {
			return nil, err
		}
		projectID = pid
	}
	delivery, err := s.deliveries.GetByIDAndProject(ctx, deliveryID, projectID)
	if err != nil {
		if errors.Is(err, repository.ErrDeliveryNotFound) {
			return nil, errs.ProblemNotFound("Delivery")
		}
		return nil, err
	}
	attempts, err := s.deliveries.ListAttempts(ctx, delivery.ID)
	if err != nil {
		return nil, err
	}
	out := make([]model.DeliveryAttemptResponse, len(attempts))
	for i := range attempts {
		out[i] = model.DeliveryAttemptFromModel(&attempts[i])
	}
	return out, nil
}

// ReplayDelivery schedules a replay of a failed delivery.
func (s *DeliveryService) ReplayDelivery(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, deliveryID uuid.UUID) (*model.ReplayDeliveryResponse, error) {
	if projectID == uuid.Nil {
		pid, err := authenticatedProjectID(ctx)
		if err != nil {
			return nil, err
		}
		projectID = pid
	}
	newID, err := s.deliveries.ScheduleReplay(ctx, deliveryID, projectID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDeliveryNotFound):
			return nil, errs.ProblemNotFound("Delivery")
		case errors.Is(err, repository.ErrDeliveryNotFailed):
			return nil, errs.NewConflictError("delivery is not failed", false)
		case errors.Is(err, repository.ErrReplayAlreadyScheduled):
			return nil, errs.NewConflictError("replay already scheduled", false)
		default:
			return nil, err
		}
	}
	return &model.ReplayDeliveryResponse{
		DeliveryID:         newID,
		OriginalDeliveryID: deliveryID,
		Status:             model.DeliveryStatusPending,
	}, nil
}

// ResolveUserID maps the authenticated external user id to a database user id.
func (s *DeliveryService) ResolveUserID(ctx context.Context) uuid.UUID {
	if s.users == nil {
		return uuid.Nil
	}
	ext := propagation.UserIDFrom(ctx)
	if ext == "" {
		return uuid.Nil
	}
	user, err := s.users.EnsureByExternalID(ctx, ext, nil)
	if err != nil || user == nil {
		return uuid.Nil
	}
	return user.ID
}
