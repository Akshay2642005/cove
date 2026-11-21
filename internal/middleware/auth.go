package middleware

import (
	"encoding/json"
	"net/http"
	"time"

	"context"
	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/labstack/echo/v4"

	"backend/internal/errs"
	"backend/internal/lib/propagation"
	"backend/internal/server"
	"backend/internal/service"
)

// customSessionClaims holds optional claims from the Clerk session token.
type customSessionClaims struct {
	Email *string `json:"email"`
}

type AuthMiddleware struct {
	server *server.Server
}

func NewAuthMiddleware(s *server.Server) *AuthMiddleware {
	return &AuthMiddleware{server: s}
}

func (auth *AuthMiddleware) users() *service.UserService {
	if auth.server.Services == nil {
		return nil
	}
	return auth.server.Services.(*service.Services).User
}

func (auth *AuthMiddleware) projects() *service.ProjectService {
	if auth.server.Services == nil {
		return nil
	}
	return auth.server.Services.(*service.Services).Project
}

func (auth *AuthMiddleware) RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return echo.WrapMiddleware(
		clerkhttp.WithHeaderAuthorization(
			clerkhttp.AuthorizationFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				start := time.Now()

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)

				response := map[string]string{
					"code":     "UNAUTHORIZED",
					"message":  "Unauthorized",
					"override": "false",
					"status":   "401",
				}

				if err := json.NewEncoder(w).Encode(response); err != nil {
					auth.server.Logger.Error().Err(err).Str("function", "RequireAuth").Dur(
						"duration", time.Since(start)).Msg("failed to write JSON response")
				}
			})),
			clerkhttp.CustomClaimsConstructor(func(_ context.Context) any {
				return &customSessionClaims{}
			}),
		))(func(c echo.Context) error {
		start := time.Now()
		claims, ok := clerk.SessionClaimsFromContext(c.Request().Context())

		if !ok || claims == nil {
			auth.server.Logger.Error().
				Str("function", "RequireAuth").
				Str("request_id", GetRequestID(c)).
				Dur("duration", time.Since(start)).
				Msg("could not get session claims from context")
			return errs.NewUnauthorizedError("Unauthorized", false)
		}

		var email *string
		if custom, ok := claims.Custom.(*customSessionClaims); ok && custom != nil {
			email = custom.Email
		}

		user, err := auth.users().EnsureUser(c.Request().Context(), claims.Subject, email)
		if err != nil {
			auth.server.Logger.Error().Err(err).Str("function", "RequireAuth").Msg("failed to provision user")
			return errs.NewUnauthorizedError("Unauthorized", false)
		}

		c.Set("user_id", user.ID.String())
		c.Set("user_role", claims.ActiveOrganizationRole)
		c.Set("permissions", claims.ActiveOrganizationPermissions)

		existing, _ := propagation.PropagatedValuesFrom(c.Request().Context())
		values := propagation.PropagatedValues{}
		if existing != nil {
			values = *existing
		}
		values.UserID = user.ID.String()
		ctx := propagation.WithPropagatedValues(c.Request().Context(), &values)
		c.SetRequest(c.Request().WithContext(ctx))

		auth.server.Logger.Info().
			Str("function", "RequireAuth").
			Str("clerk_user_id", claims.Subject).
			Str("user_id", user.ID.String()).
			Str("request_id", GetRequestID(c)).
			Dur("duration", time.Since(start)).
			Msg("user authenticated successfully")

		return next(c)
	})
}
