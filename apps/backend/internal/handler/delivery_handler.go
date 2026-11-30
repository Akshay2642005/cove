package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/model"
	"backend/internal/service"
)

// DeliveryHandler handles HTTP requests for deliveries.
type DeliveryHandler struct {
	Handler
	service *service.DeliveryService
	logger  *zerolog.Logger
}

// NewDeliveryHandler creates a new DeliveryHandler.
func NewDeliveryHandler(service *service.DeliveryService, logger *zerolog.Logger) *DeliveryHandler {
	return &DeliveryHandler{
		service: service,
		logger:  logger,
	}
}

// ListDeliveries returns a paginated list of deliveries for the selected project.
func (h *DeliveryHandler) ListDeliveries(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.ListDeliveriesRequest) (any, error) {
		projectID, err := parseProjectID(ctx)
		if err != nil {
			return nil, err
		}
		filter := model.DeliveryListFilter{
			Status: req.Status,
			Limit:  req.Limit,
			Offset: req.Offset,
		}
		if req.EndpointID != "" {
			id, parseErr := uuid.Parse(req.EndpointID)
			if parseErr != nil {
				return nil, errs.NewBadRequestError("invalid endpoint_id", false, nil, nil, nil)
			}
			filter.EndpointID = &id
		}
		if req.EventID != "" {
			id, parseErr := uuid.Parse(req.EventID)
			if parseErr != nil {
				return nil, errs.NewBadRequestError("invalid event_id", false, nil, nil, nil)
			}
			filter.EventID = &id
		}

		deliveries, total, err := h.service.ListDeliveries(ctx, projectID, filter)
		if err != nil {
			return nil, err
		}

		limit := req.Limit
		if limit <= 0 {
			limit = 20
		}
		if limit > model.MaxListLimit {
			limit = model.MaxListLimit
		}
		offset := req.Offset
		if offset < 0 {
			offset = 0
		}

		data := make([]model.DeliveryDetailResponse, len(deliveries))
		copy(data, deliveries)

		page := 1
		if limit > 0 {
			page = (offset / limit) + 1
		}

		return model.PaginatedResponse[model.DeliveryDetailResponse]{
			Data:       data,
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: (total + limit - 1) / limit,
		}, nil
	}, http.StatusOK, &model.ListDeliveriesRequest{})(c)
}

// GetDelivery returns a single delivery.
func (h *DeliveryHandler) GetDelivery(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid delivery ID", false, nil, nil, nil)
	}
	projectID, err := parseProjectID(c.Request().Context())
	if err != nil {
		return err
	}
	delivery, err := h.service.GetDelivery(c.Request().Context(), projectID, id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, delivery)
}

// GetDeliveryAttempts returns attempt history.
func (h *DeliveryHandler) GetDeliveryAttempts(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid delivery ID", false, nil, nil, nil)
	}
	projectID, err := parseProjectID(c.Request().Context())
	if err != nil {
		return err
	}
	attempts, err := h.service.ListDeliveryAttempts(c.Request().Context(), projectID, id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, attempts)
}

// ReplayDelivery schedules a replay and returns 202.
func (h *DeliveryHandler) ReplayDelivery(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid delivery ID", false, nil, nil, nil)
	}
	ctx := c.Request().Context()
	projectID, err := parseProjectID(ctx)
	if err != nil {
		return err
	}
	userID := h.service.ResolveUserID(ctx)
	resp, err := h.service.ReplayDelivery(ctx, projectID, userID, id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusAccepted, resp)
}

func parseProjectID(ctx context.Context) (uuid.UUID, error) {
	projectIDStr := propagation.ProjectIDFrom(ctx)
	if projectIDStr == "" {
		return uuid.Nil, errs.NewUnauthorizedError("Project must be selected", false)
	}
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		return uuid.Nil, errs.NewBadRequestError("invalid project id", false, nil, nil, nil)
	}
	return projectID, nil
}
