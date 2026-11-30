package handler

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	statusOK          = "ok"
	statusReady       = "ready"
	statusNotReady    = "not_ready"
	statusUnavailable = "unavailable"
)

type CheckFunc func(ctx context.Context) error

type HealthResponse struct {
	Status string            `json:"status" example:"ok"`
	Checks map[string]string `json:"checks,omitempty"`
}

type HealthHandler struct {
	checks  map[string]CheckFunc
	timeout time.Duration
	log     *slog.Logger
}

func NewHealthHandler(log *slog.Logger, timeout time.Duration, checks map[string]CheckFunc) *HealthHandler {
	return &HealthHandler{checks: checks, timeout: timeout, log: log}
}

func (h *HealthHandler) Register(r gin.IRouter) {
	r.GET("/healthz", h.Liveness)
	r.GET("/readyz", h.Readiness)
}

// Liveness godoc
//
//	@Summary	Liveness probe
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	HealthResponse
//	@Router		/healthz [get]
func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: statusOK})
}

// Readiness godoc
//
//	@Summary	Readiness probe
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	HealthResponse
//	@Failure	503	{object}	HealthResponse
//	@Router		/readyz [get]
func (h *HealthHandler) Readiness(c *gin.Context) {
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
		c.JSON(http.StatusServiceUnavailable, HealthResponse{Status: statusNotReady, Checks: results})
		return
	}
	c.JSON(http.StatusOK, HealthResponse{Status: statusReady, Checks: results})
}
