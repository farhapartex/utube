// Package auth authenticates API requests with access tokens issued by the core service.
package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/accesstoken"
	"github.com/farhapartex/utube/pkg/httpserver"
)

const bearerPrefix = "Bearer "

type TokenVerifier interface {
	Verify(raw string) (*accesstoken.Claims, error)
}

// Principal is the authenticated caller of a request.
type Principal struct {
	UserID    int64
	SessionID int64
	ExpiresAt time.Time
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom returns the caller set by Required; ok is false on routes without it.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// Required rejects requests without a valid "Authorization: Bearer <access token>" header and puts
// the caller in the request context. The token is verified locally, without calling core.
func Required(v TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c, "missing bearer token")
			return
		}

		claims, err := v.Verify(raw)
		if err != nil {
			unauthorized(c, "invalid or expired access token")
			return
		}
		userID, err := claims.UserID()
		if err != nil || userID <= 0 || claims.SessionID <= 0 || claims.ExpiresAt == nil {
			unauthorized(c, "invalid or expired access token")
			return
		}

		p := Principal{UserID: userID, SessionID: claims.SessionID, ExpiresAt: claims.ExpiresAt.Time}
		c.Request = c.Request.WithContext(WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	if len(header) <= len(bearerPrefix) || !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(bearerPrefix):])
	return token, token != ""
}

func unauthorized(c *gin.Context, message string) {
	c.Header("WWW-Authenticate", `Bearer realm="utube"`)
	httpserver.RespondError(c, http.StatusUnauthorized, message)
	c.Abort()
}
