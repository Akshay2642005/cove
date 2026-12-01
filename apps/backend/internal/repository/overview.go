package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/model"
)

// OverviewRepository reads the aggregate delivery metrics behind the
// dashboard overview. It only reads; nothing here mutates state.
type OverviewRepository struct {
	pool *pgxpool.Pool
}

func NewOverviewRepository(pool *pgxpool.Pool) *OverviewRepository {
	return &OverviewRepository{pool: pool}
}

// Summary returns the delivery totals for the project and range.
func (r *OverviewRepository) Summary(ctx context.Context, projectID uuid.UUID, from, to time.Time) (model.OverviewTotals, error) {
	var totals model.OverviewTotals
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE d.status = 'delivered'),
			COUNT(*) FILTER (WHERE d.status = 'failed'),
			COUNT(*) FILTER (WHERE d.status IN ('pending', 'processing', 'retry_scheduled')),
			COUNT(*) FILTER (WHERE d.status = 'delivered' AND d.attempts = 1),
			COUNT(*) FILTER (WHERE d.status = 'delivered' AND d.attempts > 1)
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		WHERE e.project_id = $1
		  AND d.created_at >= $2
		  AND d.created_at < $3`, projectID, from, to,
	).Scan(
		&totals.Deliveries,
		&totals.Delivered,
		&totals.Failed,
		&totals.InFlight,
		&totals.DeliveredFirstTry,
		&totals.DeliveredAfterRetry,
	)
	if err != nil {
		return model.OverviewTotals{}, err
	}

	totals.SuccessRate = ratio(totals.Delivered, totals.Failed)

	p95, err := r.attemptP95(ctx, projectID, from, to, nil)
	if err != nil {
		return model.OverviewTotals{}, err
	}
	totals.P95DurationMS = p95

	backlog, err := r.Backlog(ctx, projectID)
	if err != nil {
		return model.OverviewTotals{}, err
	}
	totals.Backlog = backlog

	return totals, nil
}

// EventCount returns the number of events received for the project in range.
func (r *OverviewRepository) EventCount(ctx context.Context, projectID uuid.UUID, from, to time.Time) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM events
		WHERE project_id = $1
		  AND created_at >= $2
		  AND created_at < $3`, projectID, from, to,
	).Scan(&count)
	return count, err
}

// Backlog returns the current count of deliveries not yet terminal.
func (r *OverviewRepository) Backlog(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		WHERE e.project_id = $1
		  AND d.status IN ('pending', 'processing', 'retry_scheduled')`, projectID,
	).Scan(&count)
	return count, err
}

// DailySeries returns deliveries per day per endpoint for the range.
func (r *OverviewRepository) DailySeries(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]model.OverviewDailyPoint, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			to_char(date_trunc('day', d.created_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD'),
			ep.id,
			ep.url,
			COUNT(*)
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		JOIN endpoints ep ON ep.id = d.endpoint_id
		WHERE e.project_id = $1
		  AND d.created_at >= $2
		  AND d.created_at < $3
		GROUP BY 1, ep.id, ep.url
		ORDER BY 1 ASC, COUNT(*) DESC, ep.id ASC`, projectID, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]model.OverviewDailyPoint, 0)
	for rows.Next() {
		var point model.OverviewDailyPoint
		if scanErr := rows.Scan(&point.Date, &point.EndpointID, &point.EndpointURL, &point.Count); scanErr != nil {
			return nil, scanErr
		}
		points = append(points, point)
	}
	return points, rows.Err()
}

// EndpointStats returns per endpoint delivery counts and p95 for the range.
func (r *OverviewRepository) EndpointStats(ctx context.Context, projectID uuid.UUID, from, to time.Time) ([]model.OverviewEndpointStat, error) {
	rows, err := r.pool.Query(ctx, `
		WITH stats AS (
			SELECT
				d.endpoint_id,
				COUNT(*) AS deliveries,
				COUNT(*) FILTER (WHERE d.status = 'delivered') AS delivered,
				COUNT(*) FILTER (WHERE d.status = 'failed') AS failed
			FROM deliveries d
			JOIN events e ON e.id = d.event_id
			WHERE e.project_id = $1
			  AND d.created_at >= $2
			  AND d.created_at < $3
			GROUP BY d.endpoint_id
		), latency AS (
			SELECT
				d.endpoint_id,
				percentile_cont(0.95) WITHIN GROUP (ORDER BY a.duration_ms) AS p95
			FROM delivery_attempts a
			JOIN deliveries d ON d.id = a.delivery_id
			JOIN events e ON e.id = d.event_id
			WHERE e.project_id = $1
			  AND a.attempted_at >= $2
			  AND a.attempted_at < $3
			GROUP BY d.endpoint_id
		)
		SELECT
			ep.id,
			ep.url,
			ep.enabled,
			s.deliveries,
			s.delivered,
			s.failed,
			l.p95
		FROM stats s
		JOIN endpoints ep ON ep.id = s.endpoint_id
		LEFT JOIN latency l ON l.endpoint_id = s.endpoint_id
		ORDER BY s.deliveries DESC, ep.url ASC`, projectID, from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]model.OverviewEndpointStat, 0)
	for rows.Next() {
		var stat model.OverviewEndpointStat
		if scanErr := rows.Scan(
			&stat.EndpointID,
			&stat.URL,
			&stat.Enabled,
			&stat.Deliveries,
			&stat.Delivered,
			&stat.Failed,
			&stat.P95DurationMS,
		); scanErr != nil {
			return nil, scanErr
		}
		stat.SuccessRate = ratio(stat.Delivered, stat.Failed)
		stats = append(stats, stat)
	}
	return stats, rows.Err()
}

// StatusCounts returns the delivery tab counts for the range.
func (r *OverviewRepository) StatusCounts(ctx context.Context, projectID uuid.UUID, from, to time.Time) (model.OverviewStatusCounts, error) {
	var counts model.OverviewStatusCounts
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE d.status = 'failed'),
			COUNT(*) FILTER (WHERE d.status = 'retry_scheduled'),
			COUNT(*) FILTER (WHERE d.status IN ('pending', 'processing')),
			COUNT(*) FILTER (WHERE d.status = 'delivered')
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		WHERE e.project_id = $1
		  AND d.created_at >= $2
		  AND d.created_at < $3`, projectID, from, to,
	).Scan(
		&counts.All,
		&counts.NeedsReplay,
		&counts.Retrying,
		&counts.InFlight,
		&counts.Delivered,
	)
	return counts, err
}

// NeedsAttention returns the newest failed deliveries in the range.
func (r *OverviewRepository) NeedsAttention(ctx context.Context, projectID uuid.UUID, from, to time.Time, limit int) ([]model.OverviewAttentionItem, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := r.pool.Query(ctx, `
		SELECT
			d.id,
			d.event_id,
			e.event_type,
			d.endpoint_id,
			ep.url,
			d.status,
			d.attempts,
			d.last_error,
			d.last_response_code,
			d.created_at
		FROM deliveries d
		JOIN events e ON e.id = d.event_id
		JOIN endpoints ep ON ep.id = d.endpoint_id
		WHERE e.project_id = $1
		  AND d.created_at >= $2
		  AND d.created_at < $3
		  AND d.status = 'failed'
		ORDER BY d.created_at DESC, d.id DESC
		LIMIT $4`, projectID, from, to, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.OverviewAttentionItem, 0)
	for rows.Next() {
		var item model.OverviewAttentionItem
		if scanErr := rows.Scan(
			&item.ID,
			&item.EventID,
			&item.EventType,
			&item.EndpointID,
			&item.EndpointURL,
			&item.Status,
			&item.Attempts,
			&item.LastError,
			&item.LastResponseCode,
			&item.CreatedAt,
		); scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// attemptP95 returns the p95 attempt duration for the project range. When
// endpointID is nil the value covers the whole project.
func (r *OverviewRepository) attemptP95(ctx context.Context, projectID uuid.UUID, from, to time.Time, endpointID *uuid.UUID) (*float64, error) {
	query := `
		SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY a.duration_ms)
		FROM delivery_attempts a
		JOIN deliveries d ON d.id = a.delivery_id
		JOIN events e ON e.id = d.event_id
		WHERE e.project_id = $1
		  AND a.attempted_at >= $2
		  AND a.attempted_at < $3`
	args := []any{projectID, from, to}
	if endpointID != nil {
		query += " AND d.endpoint_id = $4"
		args = append(args, *endpointID)
	}

	var p95 *float64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&p95); err != nil {
		return nil, err
	}
	return p95, nil
}

func ratio(delivered, failed int64) *float64 {
	denominator := delivered + failed
	if denominator == 0 {
		return nil
	}
	value := float64(delivered) / float64(denominator)
	return &value
}
