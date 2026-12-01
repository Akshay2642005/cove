package handler

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	"backend/internal/model"
	"backend/internal/server"
	"backend/internal/service"
)

// OverviewHandler serves the project overview read model.
type OverviewHandler struct {
	Handler
	service *service.OverviewService
}

func NewOverviewHandler(s *server.Server, overview *service.OverviewService) *OverviewHandler {
	return &OverviewHandler{
		Handler: NewHandler(s),
		service: overview,
	}
}

// GetOverview returns the aggregate metrics for the selected project and range.
func (h *OverviewHandler) GetOverview(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.OverviewRequest) (any, error) {
		return h.service.GetOverview(ctx, *req)
	}, http.StatusOK, &model.OverviewRequest{})(c)
}
