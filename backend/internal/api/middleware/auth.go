package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/auth"
	"github.com/igoventura/fintrack/backend/internal/logging"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// ContextKeyUser is the gin context key holding the provisioned store.User.
const ContextKeyUser = "user"

// TokenVerifier verifies a raw Supabase access token.
type TokenVerifier interface {
	Verify(ctx context.Context, raw string) (auth.Claims, error)
}

// UserProvisioner resolves a Supabase identity to the local user row.
type UserProvisioner interface {
	EnsureUser(ctx context.Context, supabaseID, email, displayName string) (store.User, error)
}

// Auth authenticates every request via `Authorization: Bearer <token>`,
// provisions (or refreshes) the local user, and stores it in the context.
// Missing or invalid tokens get the standard 401 envelope.
func Auth(verifier TokenVerifier, users UserProvisioner) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c, "missing bearer token")
			return
		}

		claims, err := verifier.Verify(c.Request.Context(), raw)
		if err != nil {
			unauthorized(c, "invalid or expired token")
			return
		}

		user, err := users.EnsureUser(c.Request.Context(), claims.Subject, claims.Email, claims.DisplayName)
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to provision user")
			c.Abort()
			return
		}

		c.Set(ContextKeyUser, user)
		c.Set(ContextKeyUserID, user.ID)
		reqLogger := logging.FromContext(c.Request.Context()).With(slog.String("user_id", user.ID))
		c.Request = c.Request.WithContext(logging.WithLogger(c.Request.Context(), reqLogger))
		c.Next()
	}
}

// UserFrom returns the authenticated user stored by the Auth middleware.
func UserFrom(c *gin.Context) (store.User, bool) {
	v, ok := c.Get(ContextKeyUser)
	if !ok {
		return store.User{}, false
	}
	user, ok := v.(store.User)
	return user, ok
}

func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func unauthorized(c *gin.Context, message string) {
	c.Header("WWW-Authenticate", "Bearer")
	response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", message)
	c.Abort()
}
