package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// GenerateRandomToken membuat token hex random sepanjang `byteLen` bytes
// (output string-nya 2x panjang byteLen).
// Cocok untuk email verification, password reset, share token.
func GenerateRandomToken(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashToken menghasilkan SHA-256 hash dari token.
// Token disimpan di DB sebagai hash, plain hanya dikirim ke user.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
