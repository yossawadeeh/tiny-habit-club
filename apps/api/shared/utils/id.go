package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/oklog/ulid/v2"
)

// NewPublicID returns a ULID used as an entity's public identifier
// (backend-module id-decision: internal int PK + public ULID).
func NewPublicID() string {
	return ulid.Make().String()
}

// NewRandomToken returns n random bytes encoded URL-safe (no padding).
// 32 bytes = 256 bits: unguessable for refresh tokens and invite links.
func NewRandomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken returns the hex SHA-256 of a high-entropy token, for storing
// tokens without keeping the token itself.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
