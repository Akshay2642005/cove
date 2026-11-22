package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/database"
	"backend/internal/model"
)

var (
	// ErrDeliveryNotClaimable means the delivery is not due, already claimed,
	// terminal, or has exhausted its attempts.
	ErrDeliveryNotClaimable = errors.New("delivery is not claimable")
	ErrDeliveryNotFound     = errors.New("delivery not found")
)

const deliveryColumns = "id, event_id, endpoint_id, status, attempts, next_attempt_at, last_response_code, last_error, delivered_at, created_at, updated_at"

// DeliveryExecution is a delivery joined with the event and endpoint needed to
// perform an attempt.
type DeliveryExecution struct {
	Delivery model.Delivery
	Event    model.Event
	Endpoint model.Endpoint
}

type DeliveryRepository struct {
	pool *pgxpool.Pool
}

func NewDeliveryRepository(pool *pgxpool.Pool) *DeliveryRepository {
	return &DeliveryRepository{pool: pool}
}

func scanDelivery(row pgx.Row) (*model.Delivery, error) {
	var delivery model.Delivery
	if err := row.Scan(
		&delivery.ID,
		&delivery.EventID,
		&delivery.EndpointID,
		&delivery.Status,
		&delivery.Attempts,
		&delivery.NextAttemptAt,
		&delivery.LastResponseCode,
		&delivery.LastError,
		&delivery.DeliveredAt,
		&delivery.CreatedAt,
		&delivery.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &delivery, nil
}

// ClaimForAttempt atomically moves a due delivery into processing and
// increments its attempt counter.
func (r *DeliveryRepository) WithTx(ctx context.Context, fn database.TxFunc) error {
	return database.WithTx(ctx, r.pool, fn)
}

func (r *DeliveryRepository) ClaimForAttempt(ctx context.Context, id uuid.UUID, maxAttempts int) (*model.Delivery, error) {
	delivery, err := scanDelivery(r.pool.QueryRow(ctx, `
		UPDATE deliveries
		SET status = 'processing',
		    attempts = attempts + 1,
		    updated_at = now()
		WHERE id = $1
		  AND status IN ('pending', 'retry_scheduled')
		  AND attempts < $2
		  AND (next_attempt_at IS NULL OR next_attempt_at <= now())
		RETURNING `+deliveryColumns, id, maxAttempts))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDeliveryNotClaimable
	}
	if err != nil {
		return nil, err
	}
	return delivery, nil
}

// GetExecution loads the delivery with its event and endpoint.
func (r *DeliveryRepository) GetExecution(ctx context.Context, id uuid.UUID) (*DeliveryExecution, error) {
	var (
		execution DeliveryExecution
		d         = &execution.Delivery
		e         = &execution.Event
		ep        = &execution.Endpoint
	)
	err := r.pool.QueryRow(ctx, `
		SELECT
			d.id, d.event_id, d.endpoint_id, d.status, d.attempts,
			d.next_attempt_at, d.last_response_code, d.last_error,
			d.delivered_at, d.created_at, d.updated_at,
			e.id, e.project_id, e.event_type, e.payload, e.idempotency_key,
			e.request_hash, e.created_at,
			ep.id, ep.project_id, ep.url, ep.secret_encrypted, ep.enabled,
			ep.created_at, ep.updated_at
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		JOIN endpoints ep ON ep.id = d.endpoint_id
		WHERE d.id = $1`, id).Scan(
		&d.ID, &d.EventID, &d.EndpointID, &d.Status, &d.Attempts,
		&d.NextAttemptAt, &d.LastResponseCode, &d.LastError,
		&d.DeliveredAt, &d.CreatedAt, &d.UpdatedAt,
		&e.ID, &e.ProjectID, &e.EventType, &e.Payload, &e.IdempotencyKey,
		&e.RequestHash, &e.CreatedAt,
		&ep.ID, &ep.ProjectID, &ep.URL, &ep.SecretEncrypted, &ep.Enabled,
		&ep.CreatedAt, &ep.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDeliveryNotFound
	}
	if err != nil {
		return nil, err
	}
	return &execution, nil
}

func (r *DeliveryRepository) CreateAttempt(ctx context.Context, tx pgx.Tx, attempt *model.DeliveryAttempt) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO delivery_attempts (
			id, delivery_id, attempt_number, response_status, response_body,
			duration_ms, error, attempted_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		attempt.ID,
		attempt.DeliveryID,
		attempt.AttemptNumber,
		attempt.ResponseStatus,
		attempt.ResponseBody,
		attempt.DurationMS,
		attempt.Error,
		attempt.AttemptedAt,
	)
	return err
}

func (r *DeliveryRepository) MarkDelivered(ctx context.Context, tx pgx.Tx, id uuid.UUID, code int) error {
	_, err := tx.Exec(ctx, `
		UPDATE deliveries
		SET status = 'delivered',
		    delivered_at = now(),
		    last_response_code = $2,
		    last_error = NULL,
		    next_attempt_at = NULL,
		    updated_at = now()
		WHERE id = $1`, id, code)
	return err
}

func (r *DeliveryRepository) MarkRetryScheduled(ctx context.Context, tx pgx.Tx, id uuid.UUID, nextAttemptAt time.Time, code *int, lastError string) error {
	_, err := tx.Exec(ctx, `
		UPDATE deliveries
		SET status = 'retry_scheduled',
		    next_attempt_at = $2,
		    last_response_code = COALESCE($3, last_response_code),
		    last_error = $4,
		    updated_at = now()
		WHERE id = $1`, id, nextAttemptAt, code, lastError)
	return err
}

func (r *DeliveryRepository) MarkFailed(ctx context.Context, tx pgx.Tx, id uuid.UUID, code *int, lastError string) error {
	_, err := tx.Exec(ctx, `
		UPDATE deliveries
		SET status = 'failed',
		    next_attempt_at = NULL,
		    last_response_code = COALESCE($2, last_response_code),
		    last_error = $3,
		    updated_at = now()
		WHERE id = $1`, id, code, lastError)
	return err
}

// ListStaleProcessing returns deliveries whose processing lease expired.
func (r *DeliveryRepository) ListStaleProcessing(ctx context.Context, lease time.Duration) ([]model.Delivery, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+deliveryColumns+`
		FROM deliveries
		WHERE status = 'processing' AND updated_at < now() - ($1 * interval '1 second')
		ORDER BY updated_at`, lease.Seconds())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	deliveries := make([]model.Delivery, 0)
	for rows.Next() {
		var d model.Delivery
		if err := rows.Scan(
			&d.ID, &d.EventID, &d.EndpointID, &d.Status, &d.Attempts,
			&d.NextAttemptAt, &d.LastResponseCode, &d.LastError,
			&d.DeliveredAt, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, rows.Err()
}

func (r *DeliveryRepository) ListAttempts(ctx context.Context, deliveryID uuid.UUID) ([]model.DeliveryAttempt, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, delivery_id, attempt_number, response_status, response_body,
		       duration_ms, error, attempted_at
		FROM delivery_attempts
		WHERE delivery_id = $1
		ORDER BY attempt_number`, deliveryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attempts := make([]model.DeliveryAttempt, 0)
	for rows.Next() {
		var a model.DeliveryAttempt
		if err := rows.Scan(
			&a.ID, &a.DeliveryID, &a.AttemptNumber, &a.ResponseStatus,
			&a.ResponseBody, &a.DurationMS, &a.Error, &a.AttemptedAt,
		); err != nil {
			return nil, err
		}
		attempts = append(attempts, a)
	}
	return attempts, rows.Err()
}

func (r *DeliveryRepository) ListByEventID(ctx context.Context, eventID uuid.UUID) ([]model.Delivery, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+deliveryColumns+`
		FROM deliveries
		WHERE event_id = $1
		ORDER BY created_at ASC, id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	deliveries := make([]model.Delivery, 0)
	for rows.Next() {
		var d model.Delivery
		if err := rows.Scan(
			&d.ID, &d.EventID, &d.EndpointID, &d.Status, &d.Attempts,
			&d.NextAttemptAt, &d.LastResponseCode, &d.LastError,
			&d.DeliveredAt, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, rows.Err()
}

func (r *DeliveryRepository) CountByEventID(ctx context.Context, eventID uuid.UUID) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM deliveries WHERE event_id = $1`, eventID,
	).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
