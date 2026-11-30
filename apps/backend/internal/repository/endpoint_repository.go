package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/model"
)

// ErrEndpointNotFound is returned when an endpoint does not exist.
var ErrEndpointNotFound = errors.New("endpoint not found")

// EndpointRepository handles database operations for endpoints.
type EndpointRepository struct {
	pool *pgxpool.Pool
}

// NewEndpointRepository creates a new EndpointRepository.
func NewEndpointRepository(pool *pgxpool.Pool) *EndpointRepository {
	return &EndpointRepository{pool: pool}
}

// Create inserts a new endpoint and returns nil on success.
func (r *EndpointRepository) Create(ctx context.Context, endpoint *model.Endpoint) error {
	query := `
		INSERT INTO endpoints (id, project_id, url, secret_encrypted, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.pool.Exec(ctx, query,
		endpoint.ID, endpoint.ProjectID, endpoint.URL, endpoint.SecretEncrypted,
		endpoint.Enabled, endpoint.CreatedAt, endpoint.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert endpoint: %w", err)
	}
	return nil
}

// GetByID retrieves an endpoint by its UUID.
func (r *EndpointRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Endpoint, error) {
	query := `
		SELECT id, project_id, url, secret_encrypted, enabled, created_at, updated_at
		FROM endpoints WHERE id = $1`

	endpoint := &model.Endpoint{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&endpoint.ID, &endpoint.ProjectID, &endpoint.URL, &endpoint.SecretEncrypted,
		&endpoint.Enabled, &endpoint.CreatedAt, &endpoint.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEndpointNotFound
		}
		return nil, fmt.Errorf("get endpoint by id: %w", err)
	}
	return endpoint, nil
}

// ListByProject returns a paginated list of endpoints owned by the given project.
func (r *EndpointRepository) ListByProject(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]model.Endpoint, int, error) {
	countQuery := "SELECT COUNT(*) FROM endpoints WHERE project_id = $1"
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, projectID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count endpoints: %w", err)
	}

	dataQuery := `
		SELECT id, project_id, url, secret_encrypted, enabled, created_at, updated_at
		FROM endpoints
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, dataQuery, projectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list endpoints: %w", err)
	}
	defer rows.Close()

	var endpoints []model.Endpoint
	for rows.Next() {
		var e model.Endpoint
		if scanErr := rows.Scan(
			&e.ID, &e.ProjectID, &e.URL, &e.SecretEncrypted,
			&e.Enabled, &e.CreatedAt, &e.UpdatedAt,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("scan endpoint: %w", scanErr)
		}
		endpoints = append(endpoints, e)
	}
	if endpoints == nil {
		endpoints = []model.Endpoint{}
	}
	return endpoints, total, nil
}

// Update modifies an existing endpoint.
func (r *EndpointRepository) Update(ctx context.Context, id uuid.UUID, url string, enabled bool) error {
	query := `
		UPDATE endpoints
		SET url = $2, enabled = $3, updated_at = now()
		WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id, url, enabled)
	if err != nil {
		return fmt.Errorf("update endpoint: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("endpoint not found")
	}
	return nil
}

// Delete removes an endpoint by ID.
func (r *EndpointRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM endpoints WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete endpoint: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("endpoint not found")
	}
	return nil
}

// RotateSecret replaces the stored encrypted secret.
func (r *EndpointRepository) RotateSecret(ctx context.Context, id uuid.UUID, secretEncrypted []byte) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE endpoints SET secret_encrypted = $2, updated_at = now() WHERE id = $1`,
		id, secretEncrypted)
	if err != nil {
		return fmt.Errorf("rotate endpoint secret: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("endpoint not found")
	}
	return nil
}
