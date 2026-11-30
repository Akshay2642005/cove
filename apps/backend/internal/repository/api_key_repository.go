package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/database"
	"backend/internal/model"
)

// ErrAPIKeyNotFound is returned when an API key does not exist or is revoked.
var ErrAPIKeyNotFound = errors.New("api key not found")

// ErrAPIKeyNameTaken is returned when an active key name already exists for the project.
var ErrAPIKeyNameTaken = errors.New("api key name already exists")

// ErrAPIKeyLimitReached is returned when the project has reached the key cap.
var ErrAPIKeyLimitReached = errors.New("api key limit reached")

// APIKeyRepository owns API key persistence.
type APIKeyRepository struct {
	pool *pgxpool.Pool
}

// NewAPIKeyRepository creates a new APIKeyRepository.
func NewAPIKeyRepository(pool *pgxpool.Pool) *APIKeyRepository {
	return &APIKeyRepository{pool: pool}
}

// CreateWithLimit inserts an API key within the per project cap using an advisory lock.
func (r *APIKeyRepository) CreateWithLimit(ctx context.Context, projectID uuid.UUID, name, keyHash, keyPrefix string, maxKeys int) (*model.APIKey, error) {
	var created *model.APIKey
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::text, 0))`, projectID.String()); err != nil {
			return fmt.Errorf("acquire api key lock: %w", err)
		}

		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM api_keys WHERE project_id = $1 AND revoked_at IS NULL`, projectID).Scan(&count); err != nil {
			return fmt.Errorf("count api keys: %w", err)
		}
		if count >= maxKeys {
			return ErrAPIKeyLimitReached
		}

		now := time.Now().UTC()
		key := &model.APIKey{
			BaseWithId: model.BaseWithId{ID: uuid.New()},
			ProjectID:  projectID,
			KeyHash:    keyHash,
			KeyPrefix:  keyPrefix,
			Name:       name,
			CreatedAt:  now,
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO api_keys (id, project_id, key_hash, key_prefix, name, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
			key.ID, key.ProjectID, key.KeyHash, key.KeyPrefix, key.Name, key.CreatedAt,
		)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				// Could be hash collision or name collision. Treat name collision as named error.
				return ErrAPIKeyNameTaken
			}
			return fmt.Errorf("insert api key: %w", err)
		}
		created = key
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// ListActiveByProject returns active keys for a project, newest first.
func (r *APIKeyRepository) ListActiveByProject(ctx context.Context, projectID uuid.UUID) ([]model.APIKey, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, project_id, key_hash, key_prefix, name, revoked_at, created_at
		 FROM api_keys WHERE project_id = $1 AND revoked_at IS NULL ORDER BY created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	defer rows.Close()
	keys := make([]model.APIKey, 0)
	for rows.Next() {
		var k model.APIKey
		if scanErr := rows.Scan(&k.ID, &k.ProjectID, &k.KeyHash, &k.KeyPrefix, &k.Name, &k.RevokedAt, &k.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan api key: %w", scanErr)
		}
		keys = append(keys, k)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate api keys: %w", rowsErr)
	}
	return keys, nil
}

// GetActiveByHash retrieves an active key by its hash.
func (r *APIKeyRepository) GetActiveByHash(ctx context.Context, hash string) (*model.APIKey, error) {
	var k model.APIKey
	err := r.pool.QueryRow(ctx,
		`SELECT id, project_id, key_hash, key_prefix, name, revoked_at, created_at
		 FROM api_keys WHERE key_hash = $1 AND revoked_at IS NULL`, hash,
	).Scan(&k.ID, &k.ProjectID, &k.KeyHash, &k.KeyPrefix, &k.Name, &k.RevokedAt, &k.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("get api key by hash: %w", err)
	}
	return &k, nil
}

// Revoke marks a key as revoked. Returns true if a row was updated.
func (r *APIKeyRepository) Revoke(ctx context.Context, projectID, keyID uuid.UUID) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND project_id = $2 AND revoked_at IS NULL`,
		keyID, projectID,
	)
	if err != nil {
		return false, fmt.Errorf("revoke api key: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
