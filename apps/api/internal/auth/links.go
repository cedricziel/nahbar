package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// PasswordLinkTTL is how long an invitation or reset link stays valid.
const PasswordLinkTTL = 72 * time.Hour

// NewLinkToken returns the random, URL-safe secret of a password link.
func NewLinkToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// HashToken is the stored form of a secret token, the hex SHA-256 of it.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
