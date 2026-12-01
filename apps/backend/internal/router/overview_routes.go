package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerOverviewRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	auth := middleware.NewAuthMiddleware(s)
	project := middleware.NewProjectMiddleware(s)

	api.GET("/overview", h.Overview.GetOverview, auth.RequireAuth, project.RequireProject)
}
