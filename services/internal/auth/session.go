package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// NewRefresh makes a refresh token: 32 random bytes that mean nothing by
// themselves. The device keeps it and trades it for access tokens.
func NewRefresh() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashRefresh is what the database keeps of a refresh token. A plain SHA-256
// is enough: 32 random bytes cannot be guessed, unlike a password.
func HashRefresh(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
