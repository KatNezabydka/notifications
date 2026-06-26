package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// contextKey is the gin context key under which the authenticated user id is
// stored for downstream handlers.
const contextKey = "userID"

// Authenticator reports whether a user id maps to an existing account.
type Authenticator interface {
	Exists(ctx context.Context, id int64) (bool, error)
}

// RequireUser rejects requests without a valid bearer token that maps to an
// existing user, and stores the resolved id in the context on success.
func RequireUser(tokens *TokenManager, a Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerToken(c)
		if !ok {
			abort(c, http.StatusUnauthorized, "missing bearer token")
			return
		}
		id, err := tokens.Parse(raw)
		if err != nil {
			abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		exists, err := a.Exists(c.Request.Context(), id)
		if err != nil {
			abort(c, http.StatusInternalServerError, "could not authenticate")
			return
		}
		if !exists {
			abort(c, http.StatusUnauthorized, "unknown user")
			return
		}

		c.Set(contextKey, id)
		c.Next()
	}
}

func bearerToken(c *gin.Context) (string, bool) {
	const prefix = "Bearer "
	h := c.GetHeader("Authorization")
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(h[len(prefix):])
	return token, token != ""
}

// UserID returns the authenticated user id stored by RequireUser.
func UserID(c *gin.Context) int64 {
	return c.GetInt64(contextKey)
}

func abort(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}
