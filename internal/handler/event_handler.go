package handler

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"backend/internal/errs"
	"backend/internal/model"
	"backend/internal/server"
	"backend/internal/service"
)

// EventHandler handles HTTP requests for events.
type EventHandler struct {
	Handler
	eventService *service.EventService
}

// NewEventHandler creates a new EventHandler.
func NewEventHandler(s *server.Server, eventService *service.EventService) *EventHandler {
	return &EventHandler{
		Handler:      NewHandler(s),
		eventService: eventService,
	}
}

// Create ingests a new event for the authenticated user.
func (h *EventHandler) Create(c echo.Context) error {
	if err := limitRequestBody(c, model.MaxEventRequestBytes); err != nil {
		return err
	}

	idempotencyKey := c.Request().Header.Get("Idempotency-Key")

	return Handle(h.Handler, func(ctx context.Context, req *model.CreateEventRequest) (any, error) {
		return h.eventService.Ingest(ctx, idempotencyKey, *req)
	}, http.StatusAccepted, &model.CreateEventRequest{})(c)
}

// List returns a paginated list of the caller's events.
func (h *EventHandler) List(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.ListEventsRequest) (any, error) {
		events, total, err := h.eventService.List(ctx, *req)
		if err != nil {
			return nil, err
		}

		page := req.Page
		if page <= 0 {
			page = 1
		}
		limit := req.Limit
		if limit <= 0 {
			limit = 20
		}

		data := make([]model.EventSummaryResponse, len(events))
		for i, event := range events {
			data[i] = model.EventSummaryFromModel(&event)
		}

		return model.PaginatedResponse[model.EventSummaryResponse]{
			Data:       data,
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: (total + limit - 1) / limit,
		}, nil
	}, http.StatusOK, &model.ListEventsRequest{})(c)
}

// GetByID returns a single event with its delivery summaries.
func (h *EventHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid event ID", false, nil, nil, nil)
	}

	event, err := h.eventService.GetByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, event)
}

// limitRequestBody bounds the request body before validation and binding.
func limitRequestBody(c echo.Context, maxBytes int64) error {
	if c.Request().ContentLength > maxBytes {
		return errs.NewBadRequestError("request body is too large", false, nil, nil, nil)
	}

	body, err := io.ReadAll(io.LimitReader(c.Request().Body, maxBytes+1))
	if err != nil {
		return errs.NewBadRequestError("could not read request body", false, nil, nil, nil)
	}
	if int64(len(body)) > maxBytes {
		return errs.NewBadRequestError("request body is too large", false, nil, nil, nil)
	}

	c.Request().Body = io.NopCloser(bytes.NewReader(body))
	return nil
}
