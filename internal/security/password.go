package security

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

func HashPassword(password string) string {
	sum := sha256.Sum256([]byte("industry-project:" + password))
	return hex.EncodeToString(sum[:])
}
func CheckPassword(hash, password string) bool {
	got := HashPassword(password)
	return len(hash) == len(got) && subtle.ConstantTimeCompare([]byte(hash), []byte(got)) == 1
}
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
