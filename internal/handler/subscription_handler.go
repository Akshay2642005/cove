package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"backend/internal/errs"
	"backend/internal/model"
	"backend/internal/server"
	"backend/internal/service"
)

// SubscriptionHandler handles HTTP requests for endpoint subscriptions.
type SubscriptionHandler struct {
	Handler
	subscriptionService *service.SubscriptionService
}

// NewSubscriptionHandler creates a new SubscriptionHandler.
func NewSubscriptionHandler(s *server.Server, subscriptionService *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		Handler:             NewHandler(s),
		subscriptionService: subscriptionService,
	}
}

// List returns the subscriptions of an endpoint.
func (h *SubscriptionHandler) List(c echo.Context) error {
	endpointID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}

	return Handle(h.Handler, func(ctx context.Context, _ *model.EmptyRequest) (any, error) {
		subscriptions, listErr := h.subscriptionService.List(ctx, endpointID)
		if listErr != nil {
			return nil, listErr
		}
		return model.SubscriptionsResponse{
			Data: model.SubscriptionsFromModels(subscriptions),
		}, nil
	}, http.StatusOK, &model.EmptyRequest{})(c)
}

// Replace replaces the full subscription set of an endpoint.
func (h *SubscriptionHandler) Replace(c echo.Context) error {
	endpointID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}

	return Handle(h.Handler, func(ctx context.Context, req *model.SetSubscriptionsRequest) (any, error) {
		subscriptions, replaceErr := h.subscriptionService.Replace(ctx, endpointID, *req)
		if replaceErr != nil {
			return nil, replaceErr
		}
		return model.SubscriptionsResponse{
			Data: model.SubscriptionsFromModels(subscriptions),
		}, nil
	}, http.StatusOK, &model.SetSubscriptionsRequest{})(c)
}

// Delete removes a single subscription from an endpoint.
func (h *SubscriptionHandler) Delete(c echo.Context) error {
	endpointID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid endpoint ID", false, nil, nil, nil)
	}
	subscriptionID, err := uuid.Parse(c.Param("subscription_id"))
	if err != nil {
		return errs.NewBadRequestError("invalid subscription ID", false, nil, nil, nil)
	}

	if deleteErr := h.subscriptionService.Delete(c.Request().Context(), endpointID, subscriptionID); deleteErr != nil {
		return deleteErr
	}

	return c.NoContent(http.StatusNoContent)
}
