package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/database"
	"backend/internal/model"
)

// ErrSubscriptionNotFound is returned when a subscription does not exist.
var ErrSubscriptionNotFound = errors.New("subscription not found")

// SubscriptionRepository owns endpoint subscription persistence.
type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

// NewSubscriptionRepository creates a new SubscriptionRepository.
func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

// ListByEndpoint returns an endpoint's subscriptions ordered by event type.
func (r *SubscriptionRepository) ListByEndpoint(ctx context.Context, endpointID uuid.UUID) ([]model.Subscription, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, endpoint_id, event_type, created_at
		 FROM endpoint_subscriptions
		 WHERE endpoint_id = $1
		 ORDER BY event_type ASC`, endpointID,
	)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	subscriptions := make([]model.Subscription, 0)
	for rows.Next() {
		var subscription model.Subscription
		if scanErr := rows.Scan(
			&subscription.ID,
			&subscription.EndpointID,
			&subscription.EventType,
			&subscription.CreatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("scan subscription: %w", scanErr)
		}
		subscriptions = append(subscriptions, subscription)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", rowsErr)
	}
	return subscriptions, nil
}

// ReplaceForEndpoint atomically replaces an endpoint's subscription set and
// returns the resulting subscriptions. Existing subscriptions for event types
// that are still requested keep their original identifiers and timestamps.
func (r *SubscriptionRepository) ReplaceForEndpoint(ctx context.Context, endpointID uuid.UUID, eventTypes []string) ([]model.Subscription, error) {
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if len(eventTypes) == 0 {
			_, err := tx.Exec(ctx, `DELETE FROM endpoint_subscriptions WHERE endpoint_id = $1`, endpointID)
			return err
		}

		_, err := tx.Exec(ctx,
			`DELETE FROM endpoint_subscriptions
			 WHERE endpoint_id = $1 AND event_type <> ALL($2::text[])`,
			endpointID, eventTypes,
		)
		if err != nil {
			return fmt.Errorf("delete removed subscriptions: %w", err)
		}

		now := time.Now().UTC()
		for _, eventType := range eventTypes {
			_, insertErr := tx.Exec(ctx,
				`INSERT INTO endpoint_subscriptions (id, endpoint_id, event_type, created_at)
				 VALUES ($1, $2, $3, $4)
				 ON CONFLICT (endpoint_id, event_type) DO NOTHING`,
				uuid.New(), endpointID, eventType, now,
			)
			if insertErr != nil {
				return fmt.Errorf("insert subscription: %w", insertErr)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.ListByEndpoint(ctx, endpointID)
}

// Delete removes a subscription that belongs to the given endpoint.
func (r *SubscriptionRepository) Delete(ctx context.Context, endpointID, subscriptionID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM endpoint_subscriptions WHERE id = $1 AND endpoint_id = $2`,
		subscriptionID, endpointID,
	)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSubscriptionNotFound
	}
	return nil
}
