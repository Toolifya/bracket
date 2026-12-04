package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSignAndVerifyToken(t *testing.T) {
	secret := []byte("super-secret")
	claims := map[string]any{"sub": "42", "role": "admin"}

	token, err := SignToken(claims, secret, time.Hour)
	if err != nil {
		t.Fatalf("SignToken: %v", err)
	}
	if strings.Count(token, ".") != 1 {
		t.Fatalf("token = %q", token)
	}

	verified, err := VerifyToken(token, secret)
	if err != nil {
		t.Fatalf("VerifyToken: %v", err)
	}
	if verified["sub"] != "42" || verified["role"] != "admin" {
		t.Fatalf("claims = %v", verified)
	}
	if _, ok := verified["exp"]; !ok {
		t.Error("exp claim is missing")
	}
	if _, ok := claims["exp"]; ok {
		t.Error("SignToken mutated the caller's claims")
	}
}

func TestVerifyTokenRejectsTampering(t *testing.T) {
	secret := []byte("secret")
	token, err := SignToken(map[string]any{"sub": "42"}, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.SplitN(token, ".", 2)
	tampered := parts[0] + "x." + parts[1]
	if _, err := VerifyToken(tampered, secret); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("tampered err = %v", err)
	}
	if _, err := VerifyToken(token, []byte("other")); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong secret err = %v", err)
	}
}

func TestVerifyTokenExpiry(t *testing.T) {
	secret := []byte("secret")
	token, err := SignToken(map[string]any{"sub": "42"}, secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyTokenAt(token, secret, time.Now().Add(2*time.Minute)); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("expired err = %v", err)
	}
	if _, err := VerifyTokenAt(token, secret, time.Now()); err != nil {
		t.Fatalf("current err = %v", err)
	}
}

func TestSignTokenWithoutExpiry(t *testing.T) {
	secret := []byte("secret")
	token, err := SignToken(map[string]any{"sub": "42"}, secret, 0)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := VerifyTokenAt(token, secret, time.Now().Add(100*365*24*time.Hour))
	if err != nil {
		t.Fatalf("VerifyTokenAt: %v", err)
	}
	if _, ok := verified["exp"]; ok {
		t.Error("ttl=0 should not set exp")
	}
}

func TestSignTokenReservedClaims(t *testing.T) {
	secret := []byte("secret")
	token, err := SignToken(map[string]any{"exp": 1, "iat": 1, "sub": "42"}, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyToken(token, secret); err != nil {
		t.Fatalf("reserved claims were not overridden: %v", err)
	}
}

func TestTokenErrors(t *testing.T) {
	if _, err := SignToken(nil, nil, time.Hour); !errors.Is(err, ErrEmptyTokenSecret) {
		t.Fatalf("sign empty secret = %v", err)
	}
	if _, err := VerifyToken("x", nil); !errors.Is(err, ErrEmptyTokenSecret) {
		t.Fatalf("verify empty secret = %v", err)
	}
	for _, token := range []string{"", "abc", "a.b", "a.b.c", "!!!.???"} {
		if _, err := VerifyToken(token, []byte("secret")); !errors.Is(err, ErrMalformedToken) && !errors.Is(err, ErrInvalidToken) {
			t.Errorf("VerifyToken(%q) = %v", token, err)
		}
	}
	if _, err := SignToken(map[string]any{"bad": make(chan int)}, []byte("secret"), time.Hour); err == nil {
		t.Fatal("unencodable claim was accepted")
	}
}
