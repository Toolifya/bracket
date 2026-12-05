package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// ErrEmptyURLSecret is returned when a URL is signed or verified with an empty
// secret.
var ErrEmptyURLSecret = errors.New("auth: URL secret is empty")

// ErrMalformedURL is returned when a signed URL is not well-formed.
var ErrMalformedURL = errors.New("auth: malformed signed URL")

// ErrInvalidURLSignature is returned when the URL signature does not match.
var ErrInvalidURLSignature = errors.New("auth: invalid URL signature")

// ErrExpiredURL is returned when a signed URL's exp has passed.
var ErrExpiredURL = errors.New("auth: signed URL has expired")

const (
	urlExpiryParam    = "exp"
	urlSignatureParam = "sig"
)

// SignURL returns rawURL with "exp" and "sig" query parameters that authorize a
// time-limited request. ttl > 0 sets the "exp" timestamp; ttl <= 0 creates a
// URL without an expiry. Existing "exp" and "sig" values are replaced.
//
// The signature covers the escaped path and the canonical query string, so any
// query parameter is protected. Fragments are not sent to the server and are
// left out of the signature.
func SignURL(rawURL string, secret []byte, ttl time.Duration) (string, error) {
	if len(secret) == 0 {
		return "", ErrEmptyURLSecret
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrMalformedURL, err)
	}
	if parsed.Path == "" {
		return "", ErrMalformedURL
	}

	query, err := url.ParseQuery(parsed.RawQuery)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrMalformedURL, err)
	}
	query.Del(urlSignatureParam)
	if ttl > 0 {
		query.Set(urlExpiryParam, strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))
	} else {
		query.Del(urlExpiryParam)
	}
	parsed.RawQuery = query.Encode()
	signature := base64.RawURLEncoding.EncodeToString(urlSignature(parsed.EscapedPath(), parsed.RawQuery, secret))
	query.Set(urlSignatureParam, signature)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

// VerifyURL verifies a signed URL produced by SignURL.
func VerifyURL(signedURL string, secret []byte) error {
	return VerifyURLAt(signedURL, secret, time.Now())
}

// VerifyURLAt verifies a signed URL at now. It exists for tests and
// deterministic callers.
func VerifyURLAt(signedURL string, secret []byte, now time.Time) error {
	if len(secret) == 0 {
		return ErrEmptyURLSecret
	}
	parsed, err := url.Parse(signedURL)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedURL, err)
	}

	query, err := url.ParseQuery(parsed.RawQuery)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedURL, err)
	}
	provided := query.Get(urlSignatureParam)
	if provided == "" {
		return ErrMalformedURL
	}
	signature, err := base64.RawURLEncoding.DecodeString(provided)
	if err != nil || len(signature) != sha256.Size {
		return ErrMalformedURL
	}
	query.Del(urlSignatureParam)
	if !hmac.Equal(signature, urlSignature(parsed.EscapedPath(), query.Encode(), secret)) {
		return ErrInvalidURLSignature
	}

	if raw := query.Get(urlExpiryParam); raw != "" {
		expiresAt, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return ErrMalformedURL
		}
		if !now.Before(time.Unix(expiresAt, 0)) {
			return ErrExpiredURL
		}
	}
	return nil
}

// urlSignature signs the escaped path and canonical query with HMAC-SHA256. A
// newline separates the two so path/query boundaries cannot be shifted.
func urlSignature(escapedPath, rawQuery string, secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(escapedPath))
	mac.Write([]byte("\n"))
	mac.Write([]byte(rawQuery))
	return mac.Sum(nil)
}
