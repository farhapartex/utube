package accesstoken

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var testCfg = Config{Issuer: "utube-core", Audience: "utube", TTL: 15 * time.Minute}

func newKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		t.Fatal(err)
	}
	key, err := ParseSigningKey(base64.StdEncoding.EncodeToString(seed))
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestIssueAndVerify(t *testing.T) {
	key := newKey(t)
	token, err := NewIssuer(key, testCfg).Issue(42, 7)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	claims, err := NewVerifier(key.Public().(ed25519.PublicKey), testCfg).Verify(token.Value)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if uid, _ := claims.UserID(); uid != 42 || claims.SessionID != 7 || claims.ID == "" {
		t.Errorf("unexpected claims %+v", claims)
	}
	if !claims.ExpiresAt.Time.Equal(token.ExpiresAt.Truncate(time.Second)) {
		t.Errorf("exp claim %v does not match %v", claims.ExpiresAt.Time, token.ExpiresAt)
	}
}

func TestVerifyRejects(t *testing.T) {
	key := newKey(t)
	pub := key.Public().(ed25519.PublicKey)
	valid, _ := NewIssuer(key, testCfg).Issue(42, 7)

	expiredIssuer := NewIssuer(key, testCfg)
	expiredIssuer.now = func() time.Time { return time.Now().Add(-time.Hour) }
	expired, _ := expiredIssuer.Issue(42, 7)

	otherKeyToken, _ := NewIssuer(newKey(t), testCfg).Issue(42, 7)

	wrongAudience, _ := NewIssuer(key, Config{Issuer: testCfg.Issuer, Audience: "other", TTL: time.Minute}).Issue(42, 7)

	hmacToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: testCfg.Issuer, Audience: jwt.ClaimStrings{testCfg.Audience}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}).SignedString([]byte(pub))

	for name, raw := range map[string]string{
		"expired":                  expired.Value,
		"signed by another key":    otherKeyToken.Value,
		"wrong audience":           wrongAudience.Value,
		"hmac with the public key": hmacToken,
		"tampered":                 valid.Value[:len(valid.Value)-2] + "xx",
		"garbage":                  "not.a.token",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewVerifier(pub, testCfg).Verify(raw); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("Verify = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestParseSigningKeyRejectsBadInput(t *testing.T) {
	for _, in := range []string{"", "not base64!", base64.StdEncoding.EncodeToString([]byte("too short"))} {
		if _, err := ParseSigningKey(in); err == nil {
			t.Errorf("ParseSigningKey(%q) must fail", in)
		}
	}
}
