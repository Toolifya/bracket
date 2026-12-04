package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	passwordAlgorithm = "pbkdf2-sha256"
	defaultIterations = 210_000
	defaultKeyLength  = 32
	defaultSaltLength = 16
	maxPasswordRounds = 10_000_000
	maxPasswordKey    = 1 << 20
	maxPasswordSalt   = 1 << 16
)

// ErrInvalidHash is returned when an encoded password hash is malformed or
// uses unsupported parameters.
var ErrInvalidHash = errors.New("auth: invalid password hash")

// ErrInvalidHashParams is returned when a Hasher is configured with invalid
// parameters.
var ErrInvalidHashParams = errors.New("auth: invalid password hashing parameters")

// Hasher controls PBKDF2 password hashing. Zero values use secure defaults:
// 210000 iterations, a 32-byte key and a 16-byte salt.
type Hasher struct {
	Iterations int
	KeyLength  int
	SaltLength int
}

// DefaultHasher returns a Hasher with secure defaults.
func DefaultHasher() *Hasher {
	return &Hasher{
		Iterations: defaultIterations,
		KeyLength:  defaultKeyLength,
		SaltLength: defaultSaltLength,
	}
}

// Hash hashes password with the package defaults.
func Hash(password string) (string, error) {
	return DefaultHasher().Hash(password)
}

// Verify verifies password against encoded with the package defaults.
func Verify(password, encoded string) (bool, error) {
	return DefaultHasher().Verify(password, encoded)
}

// Hash returns a versioned, self-describing password hash.
func (h *Hasher) Hash(password string) (string, error) {
	iterations, keyLength, saltLength, err := h.parameters()
	if err != nil {
		return "", err
	}
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: generate salt: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLength)
	if err != nil {
		return "", fmt.Errorf("auth: derive key: %w", err)
	}
	return strings.Join([]string{
		passwordAlgorithm,
		strconv.Itoa(iterations),
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(key),
	}, "$"), nil
}

// Verify reports whether password matches encoded. A malformed or unsupported
// hash returns ErrInvalidHash; a well-formed mismatch returns false, nil.
func (h *Hasher) Verify(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != passwordAlgorithm {
		return false, fmt.Errorf("%w: expected %s$iterations$salt$key", ErrInvalidHash, passwordAlgorithm)
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations <= 0 || iterations > maxPasswordRounds {
		return false, fmt.Errorf("%w: invalid iteration count %q", ErrInvalidHash, parts[1])
	}
	salt, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(salt) == 0 || len(salt) > maxPasswordSalt {
		return false, fmt.Errorf("%w: invalid salt", ErrInvalidHash)
	}
	want, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 || len(want) > maxPasswordKey {
		return false, fmt.Errorf("%w: invalid key", ErrInvalidHash)
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		return false, fmt.Errorf("%w: derive key: %v", ErrInvalidHash, err)
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func (h *Hasher) parameters() (int, int, int, error) {
	iterations, keyLength, saltLength := defaultIterations, defaultKeyLength, defaultSaltLength
	if h != nil {
		if h.Iterations != 0 {
			iterations = h.Iterations
		}
		if h.KeyLength != 0 {
			keyLength = h.KeyLength
		}
		if h.SaltLength != 0 {
			saltLength = h.SaltLength
		}
	}
	if iterations <= 0 || iterations > maxPasswordRounds {
		return 0, 0, 0, fmt.Errorf("%w: iterations must be between 1 and %d", ErrInvalidHashParams, maxPasswordRounds)
	}
	if keyLength <= 0 || keyLength > maxPasswordKey {
		return 0, 0, 0, fmt.Errorf("%w: key length must be between 1 and %d", ErrInvalidHashParams, maxPasswordKey)
	}
	if saltLength <= 0 || saltLength > maxPasswordSalt {
		return 0, 0, 0, fmt.Errorf("%w: salt length must be between 1 and %d", ErrInvalidHashParams, maxPasswordSalt)
	}
	return iterations, keyLength, saltLength, nil
}
