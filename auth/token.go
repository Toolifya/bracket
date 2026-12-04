package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	// ErrEmptyTokenSecret is returned when a token is signed or verified with
	// an empty secret.
	ErrEmptyTokenSecret = errors.New("auth: token secret is empty")
	// ErrMalformedToken is returned when a token is not a well-formed signed
	// payload.
	ErrMalformedToken = errors.New("auth: malformed token")
	// ErrInvalidToken is returned when the signature does not match.
	ErrInvalidToken = errors.New("auth: invalid token signature")
	// ErrExpiredToken is returned when the token's exp claim has passed.
	ErrExpiredToken = errors.New("auth: token has expired")
)

// SignToken signs claims with secret and returns a compact "payload.signature"
// token. ttl > 0 sets the reserved "exp" claim; ttl <= 0 creates a token
// without an expiry. SignToken also sets "iat". The caller's map is not
// mutated.
func SignToken(claims map[string]any, secret []byte, ttl time.Duration) (string, error) {
	if len(secret) == 0 {
		return "", ErrEmptyTokenSecret
	}
	payload := make(map[string]any, len(claims)+2)
	for key, value := range claims {
		payload[key] = value
	}
	payload["iat"] = time.Now().Unix()
	if ttl > 0 {
		payload["exp"] = time.Now().Add(ttl).Unix()
	} else {
		delete(payload, "exp")
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("auth: encode token: %w", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(data)
	signature := base64.RawURLEncoding.EncodeToString(signToken(encoded, secret))
	return encoded + "." + signature, nil
}

// VerifyToken verifies token and returns its claims.
func VerifyToken(token string, secret []byte) (map[string]any, error) {
	return VerifyTokenAt(token, secret, time.Now())
}

// VerifyTokenAt verifies token at now. It exists for tests and deterministic
// callers.
func VerifyTokenAt(token string, secret []byte, now time.Time) (map[string]any, error) {
	if len(secret) == 0 {
		return nil, ErrEmptyTokenSecret
	}
	encoded, encodedSignature, ok := strings.Cut(token, ".")
	if !ok || encoded == "" || encodedSignature == "" {
		return nil, ErrMalformedToken
	}
	signature, err := base64.RawURLEncoding.DecodeString(encodedSignature)
	if err != nil {
		return nil, ErrMalformedToken
	}
	if !hmac.Equal(signature, signToken(encoded, secret)) {
		return nil, ErrInvalidToken
	}

	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrMalformedToken
	}
	var claims map[string]any
	if err := json.Unmarshal(data, &claims); err != nil {
		return nil, ErrMalformedToken
	}
	if raw, exists := claims["exp"]; exists {
		expiresAt, ok := numericDate(raw)
		if !ok {
			return nil, ErrMalformedToken
		}
		if !now.Before(time.Unix(expiresAt, 0)) {
			return nil, ErrExpiredToken
		}
	}
	return claims, nil
}

func signToken(encoded string, secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(encoded))
	return mac.Sum(nil)
}

func numericDate(value any) (int64, bool) {
	switch typed := value.(type) {
	case float64:
		number := int64(typed)
		if float64(number) != typed {
			return 0, false
		}
		return number, true
	case json.Number:
		number, err := typed.Int64()
		return number, err == nil
	default:
		return 0, false
	}
}
