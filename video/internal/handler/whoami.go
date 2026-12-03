package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/pkg/httpserver"
)

type WhoAmIResponse struct {
	UserID    int64     `json:"user_id"`
	SessionID int64     `json:"session_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// WhoAmIHandler returns the caller of an authenticated request, which shows that video verifies
// core's access tokens without calling core.
type WhoAmIHandler struct {
	requireAuth gin.HandlerFunc
}

func NewWhoAmIHandler(requireAuth gin.HandlerFunc) *WhoAmIHandler {
	return &WhoAmIHandler{requireAuth: requireAuth}
}

func (h *WhoAmIHandler) Register(r gin.IRouter) {
	r.GET("/whoami", h.requireAuth, h.WhoAmI)
}

func (h *WhoAmIHandler) WhoAmI(c *gin.Context) {
	p, ok := auth.PrincipalFrom(c.Request.Context())
	if !ok {
		httpserver.RespondError(c, http.StatusUnauthorized, "authentication required")
		return
	}
	httpserver.Respond(c, http.StatusOK, WhoAmIResponse{UserID: p.UserID, SessionID: p.SessionID, ExpiresAt: p.ExpiresAt})
}
