// Package auth hashes account passwords and reads the session cookies that
// keep users signed in. Passwords are stored as salted PBKDF2-HMAC-SHA256
// digests; the session cookie is an HMAC-signed payload so its username,
// token version, and expiry cannot be forged.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	// passwordIterations is the PBKDF2 iteration count for new hashes.
	passwordIterations = 200_000
	// passwordKeyLen is the derived key length in bytes.
	passwordKeyLen = 32
	// passwordSaltLen is the random salt length in bytes.
	passwordSaltLen = 16

	passwordAlgorithm = "pbkdf2-sha256"
)

// HashPassword returns an encoded, salted digest of password:
//
//	pbkdf2-sha256$<iterations>$<salt-base64>$<key-base64>
//
// Every call draws a fresh random salt, so the same password hashes
// differently each time.
func HashPassword(password string) (string, error) {
	salt := make([]byte, passwordSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	key, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, passwordKeyLen)
	if err != nil {
		return "", fmt.Errorf("derive password key: %w", err)
	}
	return fmt.Sprintf("%s$%d$%s$%s",
		passwordAlgorithm,
		passwordIterations,
		base64.StdEncoding.EncodeToString(salt),
		base64.StdEncoding.EncodeToString(key),
	), nil
}

// VerifyPassword reports whether password matches the encoded digest. It
// parses the stored algorithm, iteration count, salt, and key, then compares
// in constant time.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 {
		return false
	}
	if parts[0] != passwordAlgorithm {
		return false
	}

	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 {
		return false
	}

	salt, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) == 0 {
		return false
	}

	want, err := base64.StdEncoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}

	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// MinPasswordLength is the shortest password the change-password endpoint
// accepts.
const MinPasswordLength = 8
