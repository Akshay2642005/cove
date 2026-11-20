package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerEndpointRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	endpoints := api.Group("/endpoints")
	endpoints.Use(middleware.NewAuthMiddleware(s).RequireAuth)

	endpoints.GET("", h.Endpoint.List)
	endpoints.GET("/:id", h.Endpoint.GetByID)
	endpoints.POST("", h.Endpoint.Create)
	endpoints.PATCH("/:id", h.Endpoint.Update)
	endpoints.DELETE("/:id", h.Endpoint.Delete)
	endpoints.POST("/:id/rotate-secret", h.Endpoint.RotateSecret)
}
