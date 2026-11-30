package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"backend/internal/errs"
	"backend/internal/model"
	"backend/internal/server"
	"backend/internal/service"
)

// ProjectHandler handles HTTP requests for projects.
type ProjectHandler struct {
	Handler
	projectService *service.ProjectService
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(s *server.Server, projectService *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		Handler:        NewHandler(s),
		projectService: projectService,
	}
}

// Create creates a new project.
func (h *ProjectHandler) Create(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.CreateProjectRequest) (any, error) {
		project, err := h.projectService.Create(ctx, *req)
		if err != nil {
			return nil, err
		}
		return model.ProjectFromModel(project), nil
	}, 201, &model.CreateProjectRequest{})(c)
}

// List returns all projects for the caller.
func (h *ProjectHandler) List(c echo.Context) error {
	return Handle(h.Handler, func(ctx context.Context, req *model.ListProjectsRequest) (any, error) {
		projects, err := h.projectService.List(ctx)
		if err != nil {
			return nil, err
		}
		data := make([]model.ProjectResponse, len(projects))
		for i, p := range projects {
			data[i] = model.ProjectFromModel(&p)
		}
		return map[string]any{"data": data}, nil
	}, 200, &model.ListProjectsRequest{})(c)
}

// GetByID returns a single project.
func (h *ProjectHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errs.NewBadRequestError("invalid project ID", false, nil, nil, nil)
	}
	project, err := h.projectService.GetByID(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(200, model.ProjectFromModel(project))
}
