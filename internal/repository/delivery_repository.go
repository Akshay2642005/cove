package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/model"
)

// DeliveryRepository owns delivery persistence.
type DeliveryRepository struct {
	pool *pgxpool.Pool
}

// NewDeliveryRepository creates a new DeliveryRepository.
func NewDeliveryRepository(pool *pgxpool.Pool) *DeliveryRepository {
	return &DeliveryRepository{pool: pool}
}

// ListByEventID returns the deliveries created for an event.
func (r *DeliveryRepository) ListByEventID(ctx context.Context, eventID uuid.UUID) ([]model.Delivery, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, event_id, endpoint_id, status, created_at, updated_at
		 FROM deliveries
		 WHERE event_id = $1
		 ORDER BY created_at ASC, id ASC`, eventID,
	)
	if err != nil {
		return nil, fmt.Errorf("list deliveries by event: %w", err)
	}
	defer rows.Close()

	deliveries := make([]model.Delivery, 0)
	for rows.Next() {
		var delivery model.Delivery
		if scanErr := rows.Scan(
			&delivery.ID,
			&delivery.EventID,
			&delivery.EndpointID,
			&delivery.Status,
			&delivery.CreatedAt,
			&delivery.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("scan delivery: %w", scanErr)
		}
		deliveries = append(deliveries, delivery)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate deliveries: %w", rowsErr)
	}
	return deliveries, nil
}

// CountByEventID returns the number of deliveries created for an event.
func (r *DeliveryRepository) CountByEventID(ctx context.Context, eventID uuid.UUID) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM deliveries WHERE event_id = $1`, eventID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count deliveries by event: %w", err)
	}
	return count, nil
}
