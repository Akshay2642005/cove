package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerAPIKeyRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	auth := middleware.NewAuthMiddleware(s)
	project := middleware.NewProjectMiddleware(s)

	keys := api.Group("/api-keys")
	keys.Use(auth.RequireAuth)
	keys.Use(project.RequireProject)
	keys.POST("", h.APIKey.Create)
	keys.GET("", h.APIKey.List)
	keys.DELETE("/:id", h.APIKey.Delete)
}
