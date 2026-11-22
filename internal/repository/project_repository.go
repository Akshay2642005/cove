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

// ErrProjectNotFound is returned when a project does not exist or is not owned.
var ErrProjectNotFound = errors.New("project not found")

// ErrProjectNameTaken is returned when a project name already exists for the user.
var ErrProjectNameTaken = errors.New("project name already exists")

// ErrProjectLimitReached is returned when the user has reached the project cap.
var ErrProjectLimitReached = errors.New("project limit reached")

// ProjectRepository owns project persistence.
type ProjectRepository struct {
	pool *pgxpool.Pool
}

// NewProjectRepository creates a new ProjectRepository.
func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

// CreateWithLimit inserts a project within the per user cap using an advisory lock.
func (r *ProjectRepository) CreateWithLimit(ctx context.Context, userID uuid.UUID, name string, maxProjects int) (*model.Project, error) {
	var created *model.Project
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::text, 0))`, userID.String()); err != nil {
			return fmt.Errorf("acquire project lock: %w", err)
		}

		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE user_id = $1`, userID).Scan(&count); err != nil {
			return fmt.Errorf("count projects: %w", err)
		}
		if count >= maxProjects {
			return ErrProjectLimitReached
		}

		project := &model.Project{UserID: userID, Name: name}
		project.ID = uuid.New()
		now := time.Now().UTC()
		project.CreatedAt = now
		project.UpdatedAt = now

		_, err := tx.Exec(ctx,
			`INSERT INTO projects (id, user_id, name, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
			project.ID, project.UserID, project.Name, project.CreatedAt, project.UpdatedAt,
		)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrProjectNameTaken
			}
			return fmt.Errorf("insert project: %w", err)
		}
		created = project
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

// ListByUser returns all projects for a user, newest first.
func (r *ProjectRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.Project, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, name, created_at, updated_at FROM projects WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()
	projects := make([]model.Project, 0)
	for rows.Next() {
		var p model.Project
		if scanErr := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan project: %w", scanErr)
		}
		projects = append(projects, p)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate projects: %w", rowsErr)
	}
	return projects, nil
}

// GetByID retrieves a project by id.
func (r *ProjectRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Project, error) {
	var p model.Project
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, name, created_at, updated_at FROM projects WHERE id = $1`, id,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("get project: %w", err)
	}
	return &p, nil
}

// GetByIDAndUser retrieves a project only if owned by the user.
func (r *ProjectRepository) GetByIDAndUser(ctx context.Context, id, userID uuid.UUID) (*model.Project, error) {
	var p model.Project
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, name, created_at, updated_at FROM projects WHERE id = $1 AND user_id = $2`,
		id, userID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("get project by user: %w", err)
	}
	return &p, nil
}
