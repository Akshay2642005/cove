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

// APIKeyHandler handles HTTP requests for project API keys.
type APIKeyHandler struct {
	Handler
	apiKeyService *service.APIKeyService
}

// NewAPIKeyHandler creates a new APIKeyHandler.
func NewAPIKeyHandler(s *server.Server, apiKeyService *service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{
		Handler:       NewHandler(s),
		apiKeyService: apiKeyService,
	}
}

// Create creates a new API key and returns the plaintext once.
func (h *APIKeyHandler) Create(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.CreateAPIKeyRequest) (any, error) {
		resp, err := h.apiKeyService.Create(ctx, *req)
		if err != nil {
			return nil, err
		}
		return resp, nil
	}, 201, &model.CreateAPIKeyRequest{})(c)
}

// List returns active keys for the project.
func (h *APIKeyHandler) List(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.ListAPIKeysRequest) (any, error) {
		keys, err := h.apiKeyService.List(ctx)
		if err != nil {
			return nil, err
		}
		data := make([]model.APIKeyResponse, len(keys))
		for i, k := range keys {
			data[i] = model.APIKeyFromModel(&k)
		}
		return map[string]any{"data": data}, nil
	}, 200, &model.ListAPIKeysRequest{})(c)
}

// Delete revokes an API key.
func (h *APIKeyHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid API key ID", false, nil, nil, nil)
	}
	if revokeErr := h.apiKeyService.Revoke(c.Request().Context(), id); revokeErr != nil {
		return revokeErr
	}
	return c.NoContent(204)
}
