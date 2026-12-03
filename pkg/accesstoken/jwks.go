package accesstoken

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
)

// JWKS is the JSON Web Key Set document (RFC 7517) through which core publishes its public keys.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK is one Ed25519 public key in the OKP format of RFC 8037.
type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
}

func NewJWKS(keys ...ed25519.PublicKey) JWKS {
	set := JWKS{Keys: make([]JWK, 0, len(keys))}
	for _, k := range keys {
		set.Keys = append(set.Keys, JWK{
			Kty: "OKP",
			Crv: "Ed25519",
			X:   base64.RawURLEncoding.EncodeToString(k),
			Kid: KeyID(k),
			Alg: "EdDSA",
			Use: "sig",
		})
	}
	return set
}

// PublicKeys returns the Ed25519 signing keys by kid; keys of other types are skipped.
func (s JWKS) PublicKeys() (StaticKeys, error) {
	keys := make(StaticKeys, len(s.Keys))
	for _, k := range s.Keys {
		if k.Kty != "OKP" || k.Crv != "Ed25519" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("accesstoken: jwks key %q is not a valid Ed25519 key", k.Kid)
		}
		if k.Kid == "" {
			return nil, fmt.Errorf("accesstoken: jwks key without kid")
		}
		keys[k.Kid] = ed25519.PublicKey(raw)
	}
	return keys, nil
}
