package middleware

import (
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/server"
	"backend/internal/service"
)

const ProjectHeader = "X-Hookrelay-Project"

// ProjectMiddleware resolves the active project from the request header.
type ProjectMiddleware struct {
	server *server.Server
}

// NewProjectMiddleware creates a new ProjectMiddleware.
func NewProjectMiddleware(s *server.Server) *ProjectMiddleware {
	return &ProjectMiddleware{server: s}
}

func (pm *ProjectMiddleware) projects() *service.ProjectService {
	if pm.server.Services == nil {
		return nil
	}
	services, ok := pm.server.Services.(*service.Services)
	if !ok || services == nil {
		return nil
	}
	return services.Project
}

// RequireProject validates the X-HookRelay-Project header and injects the
// project id into the propagated context.
func (pm *ProjectMiddleware) RequireProject(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := strings.TrimSpace(c.Request().Header.Get(ProjectHeader))
		if header == "" {
			return errs.NewBadRequestError("X-HookRelay-Project header is required", false, nil, nil, nil)
		}
		projectID, err := uuid.Parse(header)
		if err != nil {
			return errs.NewBadRequestError("X-HookRelay-Project must be a valid UUID", false, nil, nil, nil)
		}

		project, err := pm.projects().GetByID(c.Request().Context(), projectID)
		if err != nil {
			return errs.ProblemNotFound("Project")
		}

		existing, _ := propagation.PropagatedValuesFrom(c.Request().Context())
		values := propagation.PropagatedValues{}
		if existing != nil {
			values = *existing
		}
		values.ProjectID = project.ID.String()
		ctx := propagation.WithPropagatedValues(c.Request().Context(), &values)
		c.SetRequest(c.Request().WithContext(ctx))

		return next(c)
	}
}

// APIKeyMiddleware authenticates requests using a project API key.
type APIKeyMiddleware struct {
	server *server.Server
}

// NewAPIKeyMiddleware creates a new APIKeyMiddleware.
func NewAPIKeyMiddleware(s *server.Server) *APIKeyMiddleware {
	return &APIKeyMiddleware{server: s}
}

func (am *APIKeyMiddleware) apiKeys() *service.APIKeyService {
	if am.server.Services == nil {
		return nil
	}
	services, ok := am.server.Services.(*service.Services)
	if !ok || services == nil {
		return nil
	}
	return services.APIKey
}

// RequireAPIKey validates the Bearer token as a project API key.
func (am *APIKeyMiddleware) RequireAPIKey(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token := ""
		authHeader := strings.TrimSpace(c.Request().Header.Get("Authorization"))
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				token = strings.TrimSpace(parts[1])
			}
		}
		if token == "" {
			return errs.NewUnauthorizedError("Unauthorized", false)
		}

		ap, err := am.apiKeys().Authenticate(c.Request().Context(), token)
		if err != nil {
			return errs.NewUnauthorizedError("Unauthorized", false)
		}

		existing, _ := propagation.PropagatedValuesFrom(c.Request().Context())
		values := propagation.PropagatedValues{}
		if existing != nil {
			values = *existing
		}
		values.ProjectID = ap.ProjectID.String()
		values.UserID = ap.UserID.String()
		ctx := propagation.WithPropagatedValues(c.Request().Context(), &values)
		c.SetRequest(c.Request().WithContext(ctx))

		return next(c)
	}
}
