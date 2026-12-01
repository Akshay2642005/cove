package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
	ErrDeliveryNotClaimable   = errors.New("delivery is not claimable")
	ErrDeliveryNotFound       = errors.New("delivery not found")
	ErrDeliveryNotFailed      = errors.New("delivery is not failed")
	ErrReplayAlreadyScheduled = errors.New("replay already scheduled")
)

const deliveryColumns = "id, event_id, endpoint_id, status, attempts, next_attempt_at, last_response_code, last_error, delivered_at, created_at, updated_at, replay_of_delivery_id"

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
		&delivery.ReplayOfDeliveryID,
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
			d.replay_of_delivery_id,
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
		&d.ReplayOfDeliveryID,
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
			duration_ms, error, attempted_at, is_replay
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		attempt.ID,
		attempt.DeliveryID,
		attempt.AttemptNumber,
		attempt.ResponseStatus,
		attempt.ResponseBody,
		attempt.DurationMS,
		attempt.Error,
		attempt.AttemptedAt,
		attempt.IsReplay,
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
		if scanErr := rows.Scan(
			&d.ID, &d.EventID, &d.EndpointID, &d.Status, &d.Attempts,
			&d.NextAttemptAt, &d.LastResponseCode, &d.LastError,
			&d.DeliveredAt, &d.CreatedAt, &d.UpdatedAt,
			&d.ReplayOfDeliveryID,
		); scanErr != nil {
			return nil, scanErr
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, rows.Err()
}

func (r *DeliveryRepository) ListAttempts(ctx context.Context, deliveryID uuid.UUID) ([]model.DeliveryAttempt, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, delivery_id, attempt_number, response_status, response_body,
		       duration_ms, error, attempted_at, is_replay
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
		if scanErr := rows.Scan(
			&a.ID, &a.DeliveryID, &a.AttemptNumber, &a.ResponseStatus,
			&a.ResponseBody, &a.DurationMS, &a.Error, &a.AttemptedAt,
			&a.IsReplay,
		); scanErr != nil {
			return nil, scanErr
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
		if scanErr := rows.Scan(
			&d.ID, &d.EventID, &d.EndpointID, &d.Status, &d.Attempts,
			&d.NextAttemptAt, &d.LastResponseCode, &d.LastError,
			&d.DeliveredAt, &d.CreatedAt, &d.UpdatedAt,
			&d.ReplayOfDeliveryID,
		); scanErr != nil {
			return nil, scanErr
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

// GetByIDAndProject returns a delivery only when it belongs to the given
// project. The ownership check is performed through the event row.
func (r *DeliveryRepository) GetByIDAndProject(ctx context.Context, deliveryID, projectID uuid.UUID) (*model.Delivery, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+deliveryColumnsQualified()+`
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		JOIN endpoints e2 ON e2.id = d.endpoint_id
		WHERE d.id = $1 AND e.project_id = $2`, deliveryID, projectID)
	delivery, err := scanDeliveryWithContext(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDeliveryNotFound
	}
	if err != nil {
		return nil, err
	}
	return delivery, nil
}

// ListByProject returns deliveries for a project with optional filters.
func (r *DeliveryRepository) ListByProject(ctx context.Context, projectID uuid.UUID, filter model.DeliveryListFilter) ([]model.Delivery, int, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	where := "e.project_id = $1"
	args := []any{projectID}
	idx := 2
	if filter.Status != "" {
		where += fmt.Sprintf(" AND d.status = $%d", idx)
		args = append(args, filter.Status)
		idx++
	}
	if filter.EndpointID != nil {
		where += fmt.Sprintf(" AND d.endpoint_id = $%d", idx)
		args = append(args, *filter.EndpointID)
		idx++
	}
	if filter.EventID != nil {
		where += fmt.Sprintf(" AND d.event_id = $%d", idx)
		args = append(args, *filter.EventID)
		idx++
	}

	countQuery := "SELECT COUNT(*) FROM deliveries d JOIN events e ON e.id = d.event_id WHERE " + where
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	dataQuery := "SELECT " + deliveryColumnsQualified() + " FROM deliveries d JOIN events e ON e.id = d.event_id JOIN endpoints e2 ON e2.id = d.endpoint_id WHERE " + where +
		" ORDER BY d.created_at DESC, d.id DESC LIMIT $" + strconvI(idx) + " OFFSET $" + strconvI(idx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	deliveries := make([]model.Delivery, 0)
	for rows.Next() {
		delivery, scanErr := scanDeliveryWithContext(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		deliveries = append(deliveries, *delivery)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, 0, rowsErr
	}
	return deliveries, total, nil
}

func deliveryColumnsQualified() string {
	return "d.id, d.event_id, d.endpoint_id, d.status, d.attempts, d.next_attempt_at, d.last_response_code, d.last_error, d.delivered_at, d.created_at, d.updated_at, d.replay_of_delivery_id, e.event_type, e2.url AS endpoint_url"
}

// scanDeliveryWithContext scans a delivery row that also selected the joined
// event type and endpoint URL.
func scanDeliveryWithContext(row pgx.Row) (*model.Delivery, error) {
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
		&delivery.ReplayOfDeliveryID,
		&delivery.EventType,
		&delivery.EndpointURL,
	); err != nil {
		return nil, err
	}
	return &delivery, nil
}

func strconvI(i int) string {
	return strconv.Itoa(i)
}

// HasPendingReplay reports whether a replay is already scheduled for the
// original delivery.
func (r *DeliveryRepository) HasPendingReplay(ctx context.Context, originalDeliveryID uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM deliveries
			WHERE replay_of_delivery_id = $1
			  AND status IN ('pending', 'processing', 'retry_scheduled')
		)`, originalDeliveryID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// CreateReplayAudit inserts an audit row for a replay request.
func (r *DeliveryRepository) CreateReplayAudit(ctx context.Context, tx pgx.Tx, replay *model.DeliveryReplay) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO delivery_replays (
			id, original_delivery_id, replay_delivery_id, project_id,
			requested_by_user_id, created_at
		) VALUES ($1, $2, $3, $4, $5, $6)`,
		replay.ID,
		replay.OriginalDeliveryID,
		replay.ReplayDeliveryID,
		replay.ProjectID,
		replay.RequestedByUserID,
		replay.CreatedAt,
	)
	return err
}

// ScheduleReplay transactionally creates a replay delivery, its outbox row and
// an audit record. It returns the new delivery id.
func (r *DeliveryRepository) ScheduleReplay(ctx context.Context, originalDeliveryID, projectID, userID uuid.UUID) (uuid.UUID, error) {
	var newDeliveryID uuid.UUID
	err := r.WithTx(ctx, func(tx pgx.Tx) error {
		// Lock the original delivery together with its event and endpoint.
		var (
			status     string
			eventID    uuid.UUID
			endpointID uuid.UUID
			eventProj  uuid.UUID
		)
		err := tx.QueryRow(ctx, `
			SELECT d.status, d.event_id, d.endpoint_id, e.project_id
			FROM deliveries d
			JOIN events e ON e.id = d.event_id
			JOIN endpoints ep ON ep.id = d.endpoint_id
			WHERE d.id = $1
			FOR UPDATE OF d`, originalDeliveryID).Scan(&status, &eventID, &endpointID, &eventProj)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDeliveryNotFound
		}
		if err != nil {
			return err
		}
		if eventProj != projectID {
			return ErrDeliveryNotFound
		}
		if status != model.DeliveryStatusFailed {
			return ErrDeliveryNotFailed
		}

		pending, err := r.hasPendingReplayTx(ctx, tx, originalDeliveryID)
		if err != nil {
			return err
		}
		if pending {
			return ErrReplayAlreadyScheduled
		}

		now := time.Now().UTC()
		newDeliveryID = uuid.New()
		if _, execErr := tx.Exec(ctx, `
			INSERT INTO deliveries (
				id, event_id, endpoint_id, status, attempts, created_at, updated_at,
				replay_of_delivery_id
			) VALUES ($1, $2, $3, 'pending', 0, $4, $4, $5)`,
			newDeliveryID, eventID, endpointID, now, originalDeliveryID,
		); execErr != nil {
			return execErr
		}

		payload, err := json.Marshal(model.OutboxDeliveryPayload{DeliveryID: newDeliveryID.String()})
		if err != nil {
			return err
		}
		outboxID := uuid.New()
		if callErr := r.outboxEnqueueTx(ctx, tx, outboxID, newDeliveryID, payload, now); callErr != nil {
			return callErr
		}

		var requestedBy *uuid.UUID
		if userID != uuid.Nil {
			id := userID
			requestedBy = &id
		}
		audit := &model.DeliveryReplay{
			ID:                 uuid.New(),
			OriginalDeliveryID: originalDeliveryID,
			ReplayDeliveryID:   newDeliveryID,
			ProjectID:          projectID,
			RequestedByUserID:  requestedBy,
			CreatedAt:          now,
		}
		if auditErr := r.CreateReplayAudit(ctx, tx, audit); auditErr != nil {
			return auditErr
		}
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	return newDeliveryID, nil
}

func (r *DeliveryRepository) hasPendingReplayTx(ctx context.Context, tx pgx.Tx, originalDeliveryID uuid.UUID) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM deliveries
			WHERE replay_of_delivery_id = $1
			  AND status IN ('pending', 'processing', 'retry_scheduled')
		)`, originalDeliveryID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *DeliveryRepository) outboxEnqueueTx(ctx context.Context, tx pgx.Tx, id, deliveryID uuid.UUID, payload []byte, now time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox_messages (
			id, aggregate_id, message_type, payload, status, attempts,
			available_at, dispatched_at, last_error, created_at
		) VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10)`,
		id,
		deliveryID,
		model.OutboxMessageDeliveryRequested,
		string(payload),
		model.OutboxStatusPending,
		0,
		now,
		nil,
		nil,
		now,
	)
	return err
}
