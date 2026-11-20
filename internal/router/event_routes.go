package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerEventRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	events := api.Group("/events")
	events.Use(middleware.NewAuthMiddleware(s).RequireAuth)
	events.POST("", h.Event.Create)
	events.GET("", h.Event.List)
	events.GET("/:id", h.Event.GetByID)
}
