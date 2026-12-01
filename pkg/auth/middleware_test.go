package auth

import (
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/pkg/accesstoken"
)

var tokenCfg = accesstoken.Config{Issuer: "utube-core", Audience: "utube", TTL: time.Minute}

func newRouter(t *testing.T) (*gin.Engine, *accesstoken.Issuer, *Principal) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	var seen Principal
	r := gin.New()
	r.GET("/me", Required(accesstoken.NewVerifier(pub, tokenCfg)), func(c *gin.Context) {
		seen, _ = PrincipalFrom(c.Request.Context())
		c.Status(http.StatusNoContent)
	})
	return r, accesstoken.NewIssuer(priv, tokenCfg), &seen
}

func call(r *gin.Engine, authorization string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	r.ServeHTTP(w, req)
	return w
}

func TestRequiredAcceptsValidToken(t *testing.T) {
	r, issuer, seen := newRouter(t)
	token, err := issuer.Issue(42, 7)
	if err != nil {
		t.Fatal(err)
	}

	w := call(r, "bearer "+token.Value)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	if seen.UserID != 42 || seen.SessionID != 7 || seen.ExpiresAt.IsZero() {
		t.Errorf("unexpected principal %+v", *seen)
	}
}

func TestRequiredRejectsBadHeaders(t *testing.T) {
	r, _, _ := newRouter(t)

	_, otherPriv, _ := ed25519.GenerateKey(nil)
	forged, err := accesstoken.NewIssuer(otherPriv, tokenCfg).Issue(42, 7)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"missing":      "",
		"wrong scheme": "Basic abc",
		"empty token":  "Bearer   ",
		"garbage":      "Bearer not-a-jwt",
		"wrong key":    "Bearer " + forged.Value,
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			w := call(r, header)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
			if w.Header().Get("WWW-Authenticate") == "" {
				t.Error("401 must carry a WWW-Authenticate header")
			}
		})
	}
}
