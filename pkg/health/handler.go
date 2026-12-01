package health

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/httpserver"
)

const (
	statusOK          = "ok"
	statusReady       = "ready"
	statusNotReady    = "not_ready"
	statusUnavailable = "unavailable"
)

// CheckFunc reports whether a dependency is reachable; readiness fails if any check fails.
type CheckFunc func(ctx context.Context) error

type Response struct {
	Status string            `json:"status" example:"ok"`
	Checks map[string]string `json:"checks,omitempty"`
}

type Handler struct {
	checks  map[string]CheckFunc
	timeout time.Duration
	log     *slog.Logger
}

func NewHandler(log *slog.Logger, timeout time.Duration, checks map[string]CheckFunc) *Handler {
	return &Handler{checks: checks, timeout: timeout, log: log}
}

func (h *Handler) Register(r gin.IRouter) {
	r.GET("/healthz", h.Liveness)
	r.GET("/readyz", h.Readiness)
}

// Liveness godoc
//
//	@Summary	Liveness probe
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	httpserver.Response[health.Response]
//	@Router		/healthz [get]
func (h *Handler) Liveness(c *gin.Context) {
	httpserver.Respond(c, http.StatusOK, Response{Status: statusOK})
}

// Readiness godoc
//
//	@Summary	Readiness probe
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	httpserver.Response[health.Response]
//	@Failure	503	{object}	httpserver.Response[health.Response]
//	@Router		/readyz [get]
func (h *Handler) Readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results = make(map[string]string, len(h.checks))
		healthy = true
	)

	for name, check := range h.checks {
		wg.Go(func() {
			status := statusOK
			if err := check(ctx); err != nil {
				// error details stay in logs to avoid leaking infrastructure info
				h.log.WarnContext(ctx, "readiness check failed", "check", name, "error", err)
				status = statusUnavailable
			}

			mu.Lock()
			defer mu.Unlock()
			results[name] = status
			if status != statusOK {
				healthy = false
			}
		})
	}
	wg.Wait()

	if !healthy {
		httpserver.Respond(c, http.StatusServiceUnavailable, Response{Status: statusNotReady, Checks: results})
		return
	}
	httpserver.Respond(c, http.StatusOK, Response{Status: statusReady, Checks: results})
}
