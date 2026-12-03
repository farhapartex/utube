package handler

import (
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/accesstoken"
)

func TestJWKSServesPublicKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pub, _, _ := ed25519.GenerateKey(nil)
	h, err := NewJWKSHandler(pub)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	h.Register(r)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var set accesstoken.JWKS
	if err := json.Unmarshal(w.Body.Bytes(), &set); err != nil {
		t.Fatal(err)
	}
	keys, err := set.PublicKeys()
	if err != nil {
		t.Fatal(err)
	}
	if got := keys[accesstoken.KeyID(pub)]; !pub.Equal(got) {
		t.Error("the served key must match the signing key's public key")
	}
}
