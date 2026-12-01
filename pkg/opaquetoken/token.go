// Package opaquetoken creates random single-use tokens for links such as account activation.
// Only the SHA-256 hash is meant to be stored, so a leaked table cannot be used to activate accounts.
package opaquetoken

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// byteLength gives 256 bits of entropy, which cannot be guessed or brute forced.
const byteLength = 32

type Token struct {
	// Raw is sent to the user; it is URL safe and never stored.
	Raw string
	// Hash is the hex SHA-256 of Raw and is what gets stored and looked up.
	Hash string
}

func New() (Token, error) {
	b := make([]byte, byteLength)
	if _, err := rand.Read(b); err != nil {
		return Token{}, fmt.Errorf("opaquetoken: generate: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(b)
	return Token{Raw: raw, Hash: Hash(raw)}, nil
}

// Hash returns the value to look a raw token up by. A fast hash is safe here because the token is
// random with full entropy, unlike a password.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
