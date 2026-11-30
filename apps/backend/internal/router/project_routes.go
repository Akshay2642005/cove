package router

import (
	"github.com/labstack/echo/v4"

	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/server"
)

func registerProjectRoutes(api *echo.Group, s *server.Server, h *handler.Handlers) {
	auth := middleware.NewAuthMiddleware(s)

	projects := api.Group("/projects")
	projects.Use(auth.RequireAuth)
	projects.POST("", h.Project.Create)
	projects.GET("", h.Project.List)
	projects.GET("/:id", h.Project.GetByID)
}
