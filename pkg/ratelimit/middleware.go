package ratelimit

import (
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/httpserver"
)

// KeyFunc identifies who is being limited, for example by IP for anonymous routes or by user id
// once a route is authenticated.
type KeyFunc func(c *gin.Context) string

// ByIP keys requests by client IP. It relies on HTTP_TRUSTED_PROXIES being correct, otherwise
// clients could choose their own IP through X-Forwarded-For.
func ByIP(c *gin.Context) string {
	return "ip:" + c.ClientIP()
}

type Limiter struct {
	store Store
	log   *slog.Logger
}

func NewLimiter(store Store, log *slog.Logger) *Limiter {
	return &Limiter{store: store, log: log.With("component", "rate-limiter")}
}

// Limit returns middleware enforcing p per key. If the store is unavailable the request is allowed
// (fail open): a Redis outage must not take signup and login down with it.
func (l *Limiter) Limit(p Policy, key KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		d, err := l.store.Allow(ctx, p.Name+":"+key(c), p)
		if err != nil {
			l.log.ErrorContext(ctx, "rate limit check failed, allowing request", "policy", p.Name, "error", err)
			c.Next()
			return
		}

		h := c.Writer.Header()
		h.Set("RateLimit-Limit", strconv.Itoa(d.Limit))
		h.Set("RateLimit-Remaining", strconv.Itoa(d.Remaining))
		h.Set("RateLimit-Reset", strconv.Itoa(seconds(d.ResetAfter)))

		if !d.Allowed {
			retry := seconds(d.RetryAfter)
			h.Set("Retry-After", strconv.Itoa(retry))
			httpserver.RespondError(c, http.StatusTooManyRequests, fmt.Sprintf("too many requests, retry in %ds", retry))
			c.Abort()
			return
		}

		c.Next()
	}
}

// seconds rounds up so clients never retry a moment too early.
func seconds(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return int(math.Ceil(d.Seconds()))
}
