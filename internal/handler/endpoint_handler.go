package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"backend/internal/errs"
	"backend/internal/model"
	"backend/internal/server"
	"backend/internal/service"
)

// EndpointHandler handles HTTP requests for endpoints.
type EndpointHandler struct {
	Handler
	endpointService *service.EndpointService
}

// NewEndpointHandler creates a new EndpointHandler.
func NewEndpointHandler(s *server.Server, endpointService *service.EndpointService) *EndpointHandler {
	return &EndpointHandler{
		Handler:         NewHandler(s),
		endpointService: endpointService,
	}
}

// List returns a paginated list of endpoints.
func (h *EndpointHandler) List(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.ListEndpointsRequest) (any, error) {
		endpoints, total, err := h.endpointService.List(ctx, *req)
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

		data := make([]model.EndpointResponse, len(endpoints))
		for i, e := range endpoints {
			data[i] = model.EndpointFromModel(&e)
		}

		return model.PaginatedResponse[model.EndpointResponse]{
			Data:       data,
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: (total + limit - 1) / limit,
		}, nil
	}, 200, &model.ListEndpointsRequest{})(c)
}

// GetByID returns a single endpoint by ID.
func (h *EndpointHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}

	endpoint, err := h.endpointService.GetByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(200, model.EndpointFromModel(endpoint))
}

// Create creates a new endpoint.
func (h *EndpointHandler) Create(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.CreateEndpointRequest) (any, error) {
		endpoint, secret, err := h.endpointService.Create(ctx, *req)
		if err != nil {
			return nil, err
		}

		resp := model.EndpointWithSecretResponse{
			EndpointResponse: model.EndpointFromModel(endpoint),
			Secret:           secret,
		}
		return resp, nil
	}, 201, &model.CreateEndpointRequest{})(c)
}

// Update modifies an endpoint.
func (h *EndpointHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}

	return Handle(h.Handler, func(ctx context.Context, req *model.UpdateEndpointRequest) (any, error) {
		endpoint, updateErr := h.endpointService.Update(ctx, id, *req)
		if updateErr != nil {
			return nil, updateErr
		}
		return model.EndpointFromModel(endpoint), nil
	}, 200, &model.UpdateEndpointRequest{})(c)
}

// Delete removes an endpoint.
func (h *EndpointHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}

	if deleteErr := h.endpointService.Delete(c.Request().Context(), id); deleteErr != nil {
		return deleteErr
	}

	return c.NoContent(204)
}

// RotateSecret rotates an endpoint's signing secret.
func (h *EndpointHandler) RotateSecret(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}

	return Handle(h.Handler, func(ctx context.Context, req *model.EmptyRequest) (any, error) {
		secret, rotateErr := h.endpointService.RotateSecret(ctx, id)
		if rotateErr != nil {
			return nil, rotateErr
		}

		endpoint, getErr := h.endpointService.GetByID(ctx, id)
		if getErr != nil {
			return nil, getErr
		}

		resp := model.EndpointWithSecretResponse{
			EndpointResponse: model.EndpointFromModel(endpoint),
			Secret:           secret,
		}
		return resp, nil
	}, 200, &model.EmptyRequest{})(c)
}
