// Package accesstoken issues and verifies short-lived JWT access tokens signed with Ed25519 (EdDSA).
// Only the auth service holds the private key; every other service verifies with the public key,
// so a compromised verifier cannot mint tokens.
package accesstoken

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("accesstoken: invalid token")

// Claims are the JWT claims; Subject holds the user id and SessionID ties the token to a login session.
type Claims struct {
	jwt.RegisteredClaims
	SessionID int64 `json:"sid"`
}

func (c Claims) UserID() (int64, error) {
	return strconv.ParseInt(c.Subject, 10, 64)
}

type Config struct {
	Issuer   string
	Audience string
	TTL      time.Duration
}

type Token struct {
	Value     string
	ExpiresAt time.Time
}

// ParseSigningKey decodes a base64 Ed25519 seed (32 bytes), e.g. the output of `openssl rand -base64 32`.
func ParseSigningKey(seedBase64 string) (ed25519.PrivateKey, error) {
	seed, err := base64.StdEncoding.DecodeString(seedBase64)
	if err != nil {
		return nil, fmt.Errorf("accesstoken: signing key is not valid base64: %w", err)
	}
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("accesstoken: signing key must decode to %d bytes, got %d", ed25519.SeedSize, len(seed))
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// KeyID identifies a public key in the token header, which allows key rotation later.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return base64.RawURLEncoding.EncodeToString(sum[:12])
}

type Issuer struct {
	key ed25519.PrivateKey
	kid string
	cfg Config
	now func() time.Time
}

func NewIssuer(key ed25519.PrivateKey, cfg Config) *Issuer {
	return &Issuer{
		key: key,
		kid: KeyID(key.Public().(ed25519.PublicKey)),
		cfg: cfg,
		now: time.Now,
	}
}

func (i *Issuer) Issue(userID, sessionID int64) (Token, error) {
	now := i.now().UTC()
	expiresAt := now.Add(i.cfg.TTL)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.cfg.Issuer,
			Subject:   strconv.FormatInt(userID, 10),
			Audience:  jwt.ClaimStrings{i.cfg.Audience},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        uuid.NewString(),
		},
		SessionID: sessionID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = i.kid

	signed, err := token.SignedString(i.key)
	if err != nil {
		return Token{}, fmt.Errorf("accesstoken: sign: %w", err)
	}
	return Token{Value: signed, ExpiresAt: expiresAt}, nil
}

// KeySet resolves the public key named by a token's kid header.
type KeySet interface {
	PublicKey(kid string) (ed25519.PublicKey, error)
}

var ErrUnknownKey = errors.New("accesstoken: unknown signing key")

// StaticKeys is a fixed KeySet, used by the issuing service which already has its keys.
type StaticKeys map[string]ed25519.PublicKey

func (s StaticKeys) PublicKey(kid string) (ed25519.PublicKey, error) {
	if key, ok := s[kid]; ok {
		return key, nil
	}
	return nil, ErrUnknownKey
}

type Verifier struct {
	keys KeySet
	cfg  Config
}

// NewVerifier verifies tokens signed by a single known key.
func NewVerifier(key ed25519.PublicKey, cfg Config) *Verifier {
	return NewKeySetVerifier(StaticKeys{KeyID(key): key}, cfg)
}

// NewKeySetVerifier verifies tokens against keys resolved by kid, e.g. a RemoteKeySet reading core's JWKS.
func NewKeySetVerifier(keys KeySet, cfg Config) *Verifier {
	return &Verifier{keys: keys, cfg: cfg}
}

// Verify checks the signature, algorithm, issuer, audience and expiry. Pinning the algorithm
// blocks attacks that swap it, such as "none" or HMAC signed with the public key.
func (v *Verifier) Verify(raw string) (*Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(raw, &claims,
		func(t *jwt.Token) (any, error) {
			kid, _ := t.Header["kid"].(string)
			if kid == "" {
				return nil, errors.New("missing kid header")
			}
			return v.keys.PublicKey(kid)
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(v.cfg.Issuer),
		jwt.WithAudience(v.cfg.Audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	return &claims, nil
}
