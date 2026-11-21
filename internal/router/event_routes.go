package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerEventRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	auth := middleware.NewAuthMiddleware(s)
	project := middleware.NewProjectMiddleware(s)
	apiKey := middleware.NewAPIKeyMiddleware(s)

	events := api.Group("/events")

	// Read routes use Clerk auth plus project header.
	events.GET("", h.Event.List, auth.RequireAuth, project.RequireProject)
	events.GET("/:id", h.Event.GetByID, auth.RequireAuth, project.RequireProject)

	// Ingestion uses project API keys only.
	events.POST("", h.Event.Create, apiKey.RequireAPIKey)
}
