package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/database"
	"backend/internal/model"
)

// ErrEventNotFound is returned when an event does not exist.
var ErrEventNotFound = errors.New("event not found")

// EventRepository owns event persistence.
type EventRepository struct {
	pool *pgxpool.Pool
}

// NewEventRepository creates a new EventRepository.
func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

const eventColumns = "id, project_id, event_type, payload, idempotency_key, request_hash, created_at"

// GetByID retrieves an event by its identifier.
func (r *EventRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Event, error) {
	var event model.Event
	err := r.pool.QueryRow(ctx,
		`SELECT `+eventColumns+` FROM events WHERE id = $1`, id,
	).Scan(
		&event.ID,
		&event.ProjectID,
		&event.EventType,
		&event.Payload,
		&event.IdempotencyKey,
		&event.RequestHash,
		&event.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, fmt.Errorf("get event by id: %w", err)
	}
	return &event, nil
}

// GetByProjectAndIdempotencyKey retrieves an event by its project scoped idempotency key.
func (r *EventRepository) GetByProjectAndIdempotencyKey(ctx context.Context, projectID uuid.UUID, key string) (*model.Event, error) {
	var event model.Event
	err := r.pool.QueryRow(ctx,
		`SELECT `+eventColumns+` FROM events WHERE project_id = $1 AND idempotency_key = $2`,
		projectID, key,
	).Scan(
		&event.ID,
		&event.ProjectID,
		&event.EventType,
		&event.Payload,
		&event.IdempotencyKey,
		&event.RequestHash,
		&event.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, fmt.Errorf("get event by idempotency key: %w", err)
	}
	return &event, nil
}

// ListByProject returns a page of the project's events and the total count.
// Payloads are intentionally omitted from listings.
func (r *EventRepository) ListByProject(ctx context.Context, projectID uuid.UUID, eventType string, limit, offset int) ([]model.Event, int, error) {
	var total int
	var countErr error
	if eventType == "" {
		countErr = r.pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM events WHERE project_id = $1`, projectID,
		).Scan(&total)
	} else {
		countErr = r.pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM events WHERE project_id = $1 AND event_type = $2`, projectID, eventType,
		).Scan(&total)
	}
	if countErr != nil {
		return nil, 0, fmt.Errorf("count events: %w", countErr)
	}

	var rows pgx.Rows
	var err error
	if eventType == "" {
		rows, err = r.pool.Query(ctx,
			`SELECT id, project_id, event_type, idempotency_key, request_hash, created_at
			 FROM events WHERE project_id = $1
			 ORDER BY created_at DESC, id DESC
			 LIMIT $2 OFFSET $3`, projectID, limit, offset,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			`SELECT id, project_id, event_type, idempotency_key, request_hash, created_at
			 FROM events WHERE project_id = $1 AND event_type = $2
			 ORDER BY created_at DESC, id DESC
			 LIMIT $3 OFFSET $4`, projectID, eventType, limit, offset,
		)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	events := make([]model.Event, 0)
	for rows.Next() {
		var event model.Event
		if scanErr := rows.Scan(
			&event.ID,
			&event.ProjectID,
			&event.EventType,
			&event.IdempotencyKey,
			&event.RequestHash,
			&event.CreatedAt,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("scan event: %w", scanErr)
		}
		events = append(events, event)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, 0, fmt.Errorf("iterate events: %w", rowsErr)
	}
	return events, total, nil
}

// CreateWithDeliveries inserts an event and one pending delivery per matching
// enabled endpoint in a single transaction. It returns the number of deliveries
// created.
func (r *EventRepository) CreateWithDeliveries(ctx context.Context, event *model.Event) (int, error) {
	created := 0

	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO events (id, project_id, event_type, payload, idempotency_key, request_hash, created_at)
			 VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7)`,
			event.ID,
			event.ProjectID,
			event.EventType,
			string(event.Payload),
			event.IdempotencyKey,
			event.RequestHash,
			event.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert event: %w", err)
		}

		rows, err := tx.Query(ctx,
			`SELECT DISTINCT e.id
			 FROM endpoints e
			 JOIN endpoint_subscriptions s ON s.endpoint_id = e.id
			 WHERE e.project_id = $1 AND e.enabled = TRUE AND s.event_type = $2
			 ORDER BY e.id`,
			event.ProjectID, event.EventType,
		)
		if err != nil {
			return fmt.Errorf("select subscribed endpoints: %w", err)
		}

		endpointIDs := make([]uuid.UUID, 0)
		for rows.Next() {
			var endpointID uuid.UUID
			if scanErr := rows.Scan(&endpointID); scanErr != nil {
				rows.Close()
				return fmt.Errorf("scan subscribed endpoint: %w", scanErr)
			}
			endpointIDs = append(endpointIDs, endpointID)
		}
		rows.Close()
		if rowsErr := rows.Err(); rowsErr != nil {
			return fmt.Errorf("iterate subscribed endpoints: %w", rowsErr)
		}

		now := time.Now().UTC()
		for _, endpointID := range endpointIDs {
			deliveryID := uuid.New()
			_, insertErr := tx.Exec(ctx,
				`INSERT INTO deliveries (id, event_id, endpoint_id, status, created_at, updated_at)
				 VALUES ($1, $2, $3, $4, $5, $5)`,
				deliveryID, event.ID, endpointID, model.DeliveryStatusPending, now,
			)
			if insertErr != nil {
				return fmt.Errorf("insert delivery: %w", insertErr)
			}

			payload, marshalErr := json.Marshal(model.OutboxDeliveryPayload{DeliveryID: deliveryID.String()})
			if marshalErr != nil {
				return fmt.Errorf("marshal outbox payload: %w", marshalErr)
			}
			_, insertErr = tx.Exec(ctx,
				`INSERT INTO outbox_messages (
					id, aggregate_id, message_type, payload, status, attempts,
					available_at, created_at
				 ) VALUES ($1, $2, $3, $4::jsonb, $5, 0, $6, $6)`,
				uuid.New(), deliveryID, model.OutboxMessageDeliveryRequested,
				string(payload), model.OutboxStatusPending, now,
			)
			if insertErr != nil {
				return fmt.Errorf("insert outbox message: %w", insertErr)
			}
		}

		created = len(endpointIDs)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return created, nil
}
