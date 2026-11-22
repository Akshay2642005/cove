package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"

	"backend/internal/config"
	"backend/internal/lib/email"
)

func (j *JobService) InitHandlers(config *config.Config, logger *zerolog.Logger) {
	j.emailClient = email.NewClient(config, logger)
}

func (j *JobService) handleWelcomeEmailTask(ctx context.Context, t *asynq.Task) error {
	// Extract request metadata from the task envelope
	_, rawPayload := ExtractMetadata(ctx, t)

	var p WelcomeEmailPayload
	if err := json.Unmarshal(rawPayload, &p); err != nil {
		return fmt.Errorf("failed to unmarshal welcome email payload: %w", err)
	}

	j.logger.Info().
		Str("type", "welcome").
		Str("to", p.To).
		Msg("Processing welcome email task")

	err := j.emailClient.SendWelcomeEmail(
		p.To,
		p.FirstName,
	)
	if err != nil {
		j.logger.Error().
			Str("type", "welcome").
			Str("to", p.To).
			Err(err).
			Msg("Failed to send welcome email")
		return err
	}

	j.logger.Info().
		Str("type", "welcome").
		Str("to", p.To).
		Msg("Successfully sent welcome email")
	return nil
}

func (j *JobService) handleDeliveryTask(ctx context.Context, t *asynq.Task) error {
	ctx, rawPayload := ExtractMetadata(ctx, t)

	var p DeliveryPayload
	if err := json.Unmarshal(rawPayload, &p); err != nil {
		return fmt.Errorf("failed to unmarshal delivery payload: %w", err)
	}

	deliveryID, err := uuid.Parse(p.DeliveryID)
	if err != nil {
		return fmt.Errorf("invalid delivery id: %w", err)
	}

	if j.deliveryExecutor == nil {
		return errors.New("delivery executor is not registered")
	}

	if execErr := j.deliveryExecutor.ExecuteDelivery(ctx, deliveryID); execErr != nil {
		j.logger.Error().
			Str("type", "delivery").
			Str("delivery_id", deliveryID.String()).
			Err(execErr).
			Msg("Delivery attempt failed to persist")
		return execErr
	}

	return nil
}
