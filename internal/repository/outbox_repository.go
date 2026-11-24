package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/model"
)

const outboxColumns = "id, aggregate_id, message_type, payload, status, attempts, available_at, dispatched_at, last_error, created_at"

// OutboxRepository persists the transactional outbox that decouples the
// database from the Asynq queue.
type OutboxRepository struct {
	pool *pgxpool.Pool
}

func NewOutboxRepository(pool *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{pool: pool}
}

// Enqueue inserts a message using the caller's transaction so it commits or
// rolls back with the delivery it describes.
func (r *OutboxRepository) Enqueue(ctx context.Context, tx pgx.Tx, message *model.OutboxMessage) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox_messages (
			id, aggregate_id, message_type, payload, status, attempts,
			available_at, dispatched_at, last_error, created_at
		) VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9, $10)`,
		message.ID,
		message.AggregateID,
		message.MessageType,
		string(message.Payload),
		message.Status,
		message.Attempts,
		message.AvailableAt,
		message.DispatchedAt,
		message.LastError,
		message.CreatedAt,
	)
	return err
}

// ClaimPending atomically leases due pending messages. The lease is stored in
// available_at so a crashed dispatcher can be recovered without another column.
func (r *OutboxRepository) ClaimPending(ctx context.Context, batchSize int, lease time.Duration) ([]model.OutboxMessage, error) {
	rows, err := r.pool.Query(ctx, `
		UPDATE outbox_messages
		SET status = 'processing',
		    available_at = now() + ($2 * interval '1 second')
		WHERE id IN (
			SELECT id
			FROM outbox_messages
			WHERE status = 'pending' AND available_at <= now()
			ORDER BY available_at, created_at, id
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING `+outboxColumns,
		batchSize,
		lease.Seconds(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]model.OutboxMessage, 0, batchSize)
	for rows.Next() {
		var message model.OutboxMessage
		if scanErr := rows.Scan(
			&message.ID,
			&message.AggregateID,
			&message.MessageType,
			&message.Payload,
			&message.Status,
			&message.Attempts,
			&message.AvailableAt,
			&message.DispatchedAt,
			&message.LastError,
			&message.CreatedAt,
		); scanErr != nil {
			return nil, scanErr
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (r *OutboxRepository) MarkDispatched(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE outbox_messages
		SET status = 'dispatched', dispatched_at = now(), last_error = NULL
		WHERE id = $1`, id)
	return err
}

func (r *OutboxRepository) Reschedule(ctx context.Context, id uuid.UUID, availableAt time.Time, lastError string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE outbox_messages
		SET status = 'pending',
		    attempts = attempts + 1,
		    available_at = $2,
		    last_error = $3
		WHERE id = $1`, id, availableAt, lastError)
	return err
}

// PendingStats returns the number of pending outbox messages and the earliest
// available_at among them. Used for observability.
func (r *OutboxRepository) PendingStats(ctx context.Context) (int64, *time.Time, error) {
	var (
		count  int64
		oldest *time.Time
	)
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*), MIN(available_at)
		FROM outbox_messages
		WHERE status = 'pending'`).Scan(&count, &oldest)
	if err != nil {
		return 0, nil, err
	}
	return count, oldest, nil
}

// ResetStaleProcessing returns leased messages to the pending queue.
func (r *OutboxRepository) ResetStaleProcessing(ctx context.Context) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE outbox_messages
		SET status = 'pending', available_at = now()
		WHERE status = 'processing' AND available_at < now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
