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

	"backend/internal/config"
	"backend/internal/lib/security"
	"backend/internal/lib/webhook"
	"backend/internal/model"
	"backend/internal/repository"
)

// DeliveryService executes persisted deliveries and records the outcome of
// each attempt. Retries are scheduled in the database and dispatched through
// the transactional outbox; Asynq is transport only.
type DeliveryService struct {
	deliveries *repository.DeliveryRepository
	outbox     *repository.OutboxRepository
	endpoints  *EndpointService
	client     *webhook.Client
	cfg        config.DeliveryConfig
	logger     *zerolog.Logger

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
) *DeliveryService {
	cfg = config.NormalizeDeliveryConfig(cfg)
	return &DeliveryService{
		deliveries: deliveries,
		outbox:     outbox,
		endpoints:  endpoints,
		client:     client,
		cfg:        cfg,
		logger:     logger,
		Now:        func() time.Time { return time.Now().UTC() },
		RandFloat:  rand.Float64,
	}
}

// ExecuteDelivery claims and performs one delivery attempt. It returns nil for
// duplicate tasks, terminal deliveries, and every persisted HTTP outcome. A
// non-nil error means the outcome could not be persisted.
func (s *DeliveryService) ExecuteDelivery(ctx context.Context, deliveryID uuid.UUID) error {
	delivery, err := s.deliveries.ClaimForAttempt(ctx, deliveryID, s.cfg.MaxAttempts)
	if err != nil {
		if errors.Is(err, repository.ErrDeliveryNotClaimable) {
			return nil
		}
		return fmt.Errorf("claim delivery: %w", err)
	}

	execution, err := s.deliveries.GetExecution(ctx, deliveryID)
	if err != nil {
		if errors.Is(err, repository.ErrDeliveryNotFound) {
			return nil
		}
		return fmt.Errorf("load delivery execution: %w", err)
	}

	if !execution.Endpoint.Enabled {
		return s.fail(ctx, delivery, nil, "endpoint disabled", 0)
	}
	if execution.Endpoint.ProjectID != execution.Event.ProjectID {
		return s.fail(ctx, delivery, nil, "event and endpoint project mismatch", 0)
	}

	secret, err := s.endpoints.DecryptSecret(execution.Endpoint.SecretEncrypted)
	if err != nil {
		s.logger.Error().Err(err).
			Str("delivery_id", deliveryID.String()).
			Str("endpoint_id", execution.Endpoint.ID.String()).
			Msg("Failed to decrypt endpoint secret")
		return s.fail(ctx, delivery, nil, "failed to decrypt endpoint secret", 0)
	}

	now := s.Now().UTC()
	timestamp := now.Unix()
	signature := security.SignWebhook(secret, now, execution.Event.Payload)

	headers := http.Header{}
	headers.Set("Content-Type", "application/json")
	headers.Set("User-Agent", s.cfg.UserAgent)
	headers.Set("X-HookRelay-Event", execution.Event.ID.String())
	headers.Set("X-HookRelay-Delivery", deliveryID.String())
	headers.Set("X-HookRelay-Timestamp", strconv.FormatInt(timestamp, 10))
	headers.Set("X-HookRelay-Signature", signature)

	started := time.Now()
	response, deliverErr := s.client.Deliver(ctx, webhook.Request{
		URL:     execution.Endpoint.URL,
		Headers: headers,
		Body:    execution.Event.Payload,
	})
	durationMS := int(time.Since(started).Milliseconds())

	if deliverErr != nil {
		outcome := webhookOutcome{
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
		delivery := delivery
		err := s.deliveries.WithTx(ctx, func(tx pgx.Tx) error {
			if delivery.Attempts >= s.cfg.MaxAttempts {
				return s.deliveries.MarkFailed(ctx, tx, delivery.ID, nil, "delivery lease expired")
			}
			next := s.Now().UTC()
			if err := s.deliveries.MarkRetryScheduled(ctx, tx, delivery.ID, next, nil, "delivery lease expired"); err != nil {
				return err
			}
			return s.enqueueOutbox(ctx, tx, delivery.ID, next)
		})
		if err != nil {
			s.logger.Error().Err(err).
				Str("delivery_id", delivery.ID.String()).
				Msg("Failed to recover stale delivery")
			continue
		}
		recovered++
	}
	return recovered, nil
}

type webhookOutcome struct {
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
	s.logOutcome(delivery, outcome, model.DeliveryStatusDelivered)
	return err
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
	s.logOutcome(delivery, outcome, model.DeliveryStatusRetryScheduled)
	return err
}

func (s *DeliveryService) fail(ctx context.Context, delivery *model.Delivery, statusCode *int, message string, durationMS int) error {
	return s.failWithOutcome(ctx, delivery, webhookOutcome{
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
	s.logOutcome(delivery, outcome, model.DeliveryStatusFailed)
	return err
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

func (s *DeliveryService) logOutcome(delivery *model.Delivery, outcome webhookOutcome, status string) {
	event := s.logger.Info()
	if status == model.DeliveryStatusFailed {
		event = s.logger.Warn()
	}
	statusCode := 0
	if outcome.statusCode != nil {
		statusCode = *outcome.statusCode
	}
	event.
		Str("delivery_id", delivery.ID.String()).
		Str("event_id", delivery.EventID.String()).
		Str("endpoint_id", delivery.EndpointID.String()).
		Int("attempt", delivery.Attempts).
		Int("status_code", statusCode).
		Int("duration_ms", outcome.durationMS).
		Str("outcome", status).
		Msg("Delivery attempt finished")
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
