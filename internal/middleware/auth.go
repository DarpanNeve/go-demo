package middleware

import (
	"net/http"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/sriniously/go-boilerplate/internal/server"
)

const BearerSecurityScheme = "bearer"

type AuthMiddleware struct {
	server *server.Server
}

func NewAuthMiddleware(s *server.Server) *AuthMiddleware {
	return &AuthMiddleware{
		server: s,
	}
}

func (auth *AuthMiddleware) RequireAuth(api huma.API) func(huma.Context, func(huma.Context)) {
	verify := clerkhttp.WithHeaderAuthorization(
		clerkhttp.AuthorizationFailureHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})),
	)

	return func(ctx huma.Context, next func(huma.Context)) {
		start := time.Now()
		request, writer := humago.Unwrap(ctx)

		var verified *http.Request
		verify(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			verified = r
		})).ServeHTTP(writer, request)

		var claims *clerk.SessionClaims
		if verified != nil {
			claims, _ = clerk.SessionClaimsFromContext(verified.Context())
		}

		state := State(request.Context())

		if claims == nil {
			auth.server.Logger.Error().
				Str("function", "RequireAuth").
				Str("request_id", state.RequestID).
				Dur("duration", time.Since(start)).
				Msg("could not get session claims from context")
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Unauthorized")
			return
		}

		state.UserID = claims.Subject
		state.UserRole = claims.ActiveOrganizationRole
		state.Permissions = claims.Claims.ActiveOrganizationPermissions

		userLogger := GetLogger(request.Context()).With().
			Str("user_id", state.UserID).
			Str("user_role", state.UserRole).
			Logger()
		state.Logger = &userLogger

		userLogger.Info().
			Str("function", "RequireAuth").
			Dur("duration", time.Since(start)).
			Msg("user authenticated successfully")

		next(huma.WithContext(ctx, verified.Context()))
	}
}
