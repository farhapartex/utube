package handler

import (
	"crypto/ed25519"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/accesstoken"
)

// JWKSHandler publishes the public keys that verify access tokens, so other services can check
// tokens locally. Public keys are safe to expose; they cannot sign tokens.
type JWKSHandler struct {
	body []byte
}

func NewJWKSHandler(keys ...ed25519.PublicKey) (*JWKSHandler, error) {
	body, err := json.Marshal(accesstoken.NewJWKS(keys...))
	if err != nil {
		return nil, err
	}
	return &JWKSHandler{body: body}, nil
}

func (h *JWKSHandler) Register(r gin.IRouter) {
	r.GET("/.well-known/jwks.json", h.Keys)
}

// Keys godoc
//
//	@Summary		Token signing keys
//	@Description	JSON Web Key Set with the Ed25519 public keys that verify access tokens. Served at the server root, outside /api/v1.
//	@Tags			auth
//	@Produce		json
//	@Success		200	{object}	accesstoken.JWKS
//	@Router			/.well-known/jwks.json [get]
func (h *JWKSHandler) Keys(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, "application/jwk-set+json", h.body)
}
