package auth

import (
	"crypto/md5"
	"encoding/hex"
)

// HashPassword returns the MD5 hex digest of password.
func HashPassword(password string) string {
	passwordBytes := []byte(password)
	passwordHash := md5.Sum(passwordBytes)
	passwordHashString := hex.EncodeToString(passwordHash[:])

	return passwordHashString
}

// VerifyPassword checks password against storedHash.
func VerifyPassword(storedHash string, password string) bool {
	passwordHash := HashPassword(password)
	return storedHash == passwordHash
}
