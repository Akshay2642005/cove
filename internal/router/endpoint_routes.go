package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerEndpointRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	auth := middleware.NewAuthMiddleware(s)
	project := middleware.NewProjectMiddleware(s)

	endpoints := api.Group("/endpoints")
	endpoints.Use(auth.RequireAuth)
	endpoints.Use(project.RequireProject)
	endpoints.GET("", h.Endpoint.List)
	endpoints.GET("/:id", h.Endpoint.GetByID)
	endpoints.POST("", h.Endpoint.Create)
	endpoints.PATCH("/:id", h.Endpoint.Update)
	endpoints.DELETE("/:id", h.Endpoint.Delete)
	endpoints.POST("/:id/rotate-secret", h.Endpoint.RotateSecret)

	// Subscriptions are managed under the endpoint they belong to.
	endpoints.GET("/:id/subscriptions", h.Subscription.List)
	endpoints.PUT("/:id/subscriptions", h.Subscription.Replace)
	endpoints.DELETE("/:id/subscriptions/:subscription_id", h.Subscription.Delete)
}
