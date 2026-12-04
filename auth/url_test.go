package auth

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignAndVerifyURL(t *testing.T) {
	secret := []byte("super-secret")
	signed, err := SignURL("/media/ep1.mp4?quality=720", secret, time.Hour)
	if err != nil {
		t.Fatalf("SignURL: %v", err)
	}

	parsed, err := url.Parse(signed)
	if err != nil {
		t.Fatalf("parse signed URL: %v", err)
	}
	if parsed.Path != "/media/ep1.mp4" {
		t.Fatalf("path = %q", parsed.Path)
	}
	query := parsed.Query()
	if query.Get("quality") != "720" {
		t.Fatalf("quality = %q", query.Get("quality"))
	}
	if query.Get("exp") == "" || query.Get("sig") == "" {
		t.Fatalf("signed URL is missing exp/sig: %q", signed)
	}
	if err := VerifyURL(signed, secret); err != nil {
		t.Fatalf("VerifyURL: %v", err)
	}
}

func TestVerifyURLRejectsTampering(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("/media/ep1.mp4?quality=720", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := url.Parse(signed)
	if err != nil {
		t.Fatal(err)
	}
	values := parsed.Query()
	values.Set("quality", "1080")
	parsed.RawQuery = values.Encode()
	if err := VerifyURL(parsed.String(), secret); !errors.Is(err, ErrInvalidURLSignature) {
		t.Fatalf("tampered query err = %v", err)
	}

	parsed, _ = url.Parse(signed)
	parsed.Path = "/media/ep2.mp4"
	if err := VerifyURL(parsed.String(), secret); !errors.Is(err, ErrInvalidURLSignature) {
		t.Fatalf("tampered path err = %v", err)
	}

	if err := VerifyURL(signed, []byte("other")); !errors.Is(err, ErrInvalidURLSignature) {
		t.Fatalf("wrong secret err = %v", err)
	}
}

func TestVerifyURLExpiry(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("/media/ep1.mp4", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyURLAt(signed, secret, time.Now().Add(2*time.Minute)); !errors.Is(err, ErrExpiredURL) {
		t.Fatalf("expired err = %v", err)
	}
	if err := VerifyURLAt(signed, secret, time.Now()); err != nil {
		t.Fatalf("current err = %v", err)
	}
}

func TestSignURLWithoutExpiry(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("/media/ep1.mp4", secret, 0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(signed, "exp=") {
		t.Fatalf("ttl=0 should not set exp: %q", signed)
	}
	if err := VerifyURLAt(signed, secret, time.Now().Add(100*365*24*time.Hour)); err != nil {
		t.Fatalf("VerifyURLAt: %v", err)
	}
}

func TestSignURLPreservesExistingParameters(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("/media/ep1.mp4?token=keep&exp=1&sig=old", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(signed)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	if query.Get("token") != "keep" {
		t.Fatalf("token = %q", query.Get("token"))
	}
	if query.Get("sig") == "old" || query.Get("exp") == "1" {
		t.Fatalf("existing signature was not replaced: %q", signed)
	}
	if err := VerifyURL(signed, secret); err != nil {
		t.Fatalf("VerifyURL: %v", err)
	}
}

func TestSignURLIgnoresFragment(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("/media/ep1.mp4#t=10", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(signed, "#t=10") {
		t.Fatalf("fragment was dropped: %q", signed)
	}
	if err := VerifyURL(signed, secret); err != nil {
		t.Fatalf("VerifyURL with fragment: %v", err)
	}
	target, _, _ := strings.Cut(signed, "#")
	if err := VerifyURL(target, secret); err != nil {
		t.Fatalf("VerifyURL without fragment: %v", err)
	}
}

func TestSignURLAbsoluteTarget(t *testing.T) {
	secret := []byte("secret")
	signed, err := SignURL("https://cdn.example.com/media/ep1.mp4?quality=720", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	target, err := url.Parse(signed)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyURL(target.RequestURI(), secret); err != nil {
		t.Fatalf("VerifyURL with request target: %v", err)
	}
}

func TestURLSigningErrors(t *testing.T) {
	secret := []byte("secret")
	if _, err := SignURL("/media/ep1.mp4", nil, time.Hour); !errors.Is(err, ErrEmptyURLSecret) {
		t.Fatalf("sign empty secret = %v", err)
	}
	if err := VerifyURL("/media/ep1.mp4", nil); !errors.Is(err, ErrEmptyURLSecret) {
		t.Fatalf("verify empty secret = %v", err)
	}
	if _, err := SignURL("", secret, time.Hour); !errors.Is(err, ErrMalformedURL) {
		t.Fatalf("empty URL = %v", err)
	}
	if _, err := SignURL("http://[::1", secret, time.Hour); !errors.Is(err, ErrMalformedURL) {
		t.Fatalf("bad URL = %v", err)
	}
	for _, raw := range []string{"/media/ep1.mp4", "/media/ep1.mp4?exp=1", "/media/ep1.mp4?sig=abc", "/media/ep1.mp4?sig=!!!", "http://[::1"} {
		if err := VerifyURL(raw, secret); !errors.Is(err, ErrMalformedURL) {
			t.Errorf("VerifyURL(%q) = %v, want ErrMalformedURL", raw, err)
		}
	}
}
