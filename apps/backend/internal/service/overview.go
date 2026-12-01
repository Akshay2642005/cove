package service

import (
	"backend/internal/cache"
	"backend/internal/errs"
	"backend/internal/model"
	"backend/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	overviewCacheTTL       = 30 * time.Second
	overviewCacheKeyPrefix = "overview"
	overviewAttentionLimit = 5
)

// overviewCacheKey scopes one cached overview to a single project and range so
// a cached row can never be served to another project.
func overviewCacheKey(projectID uuid.UUID, from, to time.Time) string {
	return cache.Key(overviewCacheKeyPrefix, projectID, from.Format(time.RFC3339), to.Format(time.RFC3339))
}

// OverviewService assembles the project overview read model and caches it for
// a short window so tab loads and polls do not hit Postgres every time.
type OverviewService struct {
	repo  *repository.OverviewRepository
	cache *cache.Cache
	now   func() time.Time
}

func NewOverviewService(repo *repository.OverviewRepository, cacheClient *cache.Cache) *OverviewService {
	return &OverviewService{
		repo:  repo,
		cache: cacheClient,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// GetOverview validates the requested range and returns the aggregate payload.
func (s *OverviewService) GetOverview(ctx context.Context, req model.OverviewRequest) (*model.OverviewResponse, error) {
	projectID, err := authenticatedProjectID(ctx)
	if err != nil {
		return nil, err
	}

	from, to, err := s.resolveRange(req)
	if err != nil {
		return nil, err
	}

	if s.cache == nil {
		return s.load(ctx, projectID, from, to)
	}

	key := overviewCacheKey(projectID, from, to)
	return cache.GetOrSet(s.cache, ctx, key, overviewCacheTTL, func() (*model.OverviewResponse, error) {
		return s.load(ctx, projectID, from, to)
	})
}

// resolveRange parses the request bounds, applies the seven day default and
// enforces a positive span no longer than the ninety day cap.
func (s *OverviewService) resolveRange(req model.OverviewRequest) (time.Time, time.Time, error) {
	now := s.now().UTC()

	to := now
	if req.To != "" {
		parsed, err := time.Parse(time.RFC3339, req.To)
		if err != nil {
			return time.Time{}, time.Time{}, errs.NewBadRequestError("invalid to timestamp", false, nil, nil, nil)
		}
		to = parsed.UTC()
	}

	from := to.AddDate(0, 0, -model.OverviewDefaultRangeDays)
	if req.From != "" {
		parsed, err := time.Parse(time.RFC3339, req.From)
		if err != nil {
			return time.Time{}, time.Time{}, errs.NewBadRequestError("invalid from timestamp", false, nil, nil, nil)
		}
		from = parsed.UTC()
	}

	if !from.Before(to) {
		return time.Time{}, time.Time{}, errs.NewBadRequestError("from must be before to", false, nil, nil, nil)
	}
	if to.Sub(from) > model.OverviewMaxRangeDays*24*time.Hour {
		return time.Time{}, time.Time{}, errs.NewBadRequestError("range must not exceed 90 days", false, nil, nil, nil)
	}

	return from, to, nil
}

func (s *OverviewService) load(ctx context.Context, projectID uuid.UUID, from, to time.Time) (*model.OverviewResponse, error) {
	span := to.Sub(from)

	totals, err := s.repo.Summary(ctx, projectID, from, to)
	if err != nil {
		return nil, err
	}

	eventsReceived, err := s.repo.EventCount(ctx, projectID, from, to)
	if err != nil {
		return nil, err
	}
	totals.EventsReceived = eventsReceived

	daily, err := s.repo.DailySeries(ctx, projectID, from, to)
	if err != nil {
		return nil, err
	}

	endpoints, err := s.repo.EndpointStats(ctx, projectID, from, to)
	if err != nil {
		return nil, err
	}

	statusCounts, err := s.repo.StatusCounts(ctx, projectID, from, to)
	if err != nil {
		return nil, err
	}

	attention, err := s.repo.NeedsAttention(ctx, projectID, from, to, overviewAttentionLimit)
	if err != nil {
		return nil, err
	}

	previous, err := s.loadPrevious(ctx, projectID, from.Add(-span), from)
	if err != nil {
		return nil, err
	}

	return &model.OverviewResponse{
		From:           from,
		To:             to,
		Totals:         totals,
		Previous:       previous,
		Daily:          daily,
		Endpoints:      endpoints,
		StatusCounts:   statusCounts,
		NeedsAttention: attention,
	}, nil
}

func (s *OverviewService) loadPrevious(ctx context.Context, projectID uuid.UUID, from, to time.Time) (model.OverviewPrevious, error) {
	previous := model.OverviewPrevious{}

	eventsReceived, err := s.repo.EventCount(ctx, projectID, from, to)
	if err != nil {
		return previous, err
	}
	previous.EventsReceived = eventsReceived

	totals, err := s.repo.Summary(ctx, projectID, from, to)
	if err != nil {
		return previous, err
	}
	previous.SuccessRate = totals.SuccessRate
	previous.P95DurationMS = totals.P95DurationMS

	return previous, nil
}
