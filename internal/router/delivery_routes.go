package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerDeliveryRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	auth := middleware.NewAuthMiddleware(s)
	project := middleware.NewProjectMiddleware(s)

	deliveries := api.Group("/deliveries", auth.RequireAuth, project.RequireProject)
	deliveries.GET("", h.Delivery.ListDeliveries)
	deliveries.GET("/:id", h.Delivery.GetDelivery)
	deliveries.GET("/:id/attempts", h.Delivery.GetDeliveryAttempts)
	deliveries.POST("/:id/replay", h.Delivery.ReplayDelivery)
}
