package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestUserHasRoleAndClaim(t *testing.T) {
	user := &User{
		ID:     "1",
		Roles:  []string{"admin", "editor"},
		Claims: map[string]string{"tenant": "acme"},
	}
	if !user.HasRole("admin") || user.HasRole("viewer") {
		t.Errorf("roles = %v", user.Roles)
	}
	if user.Claim("tenant") != "acme" || user.Claim("missing") != "" {
		t.Errorf("claims = %v", user.Claims)
	}
	var nilUser *User
	if nilUser.HasRole("admin") || nilUser.Claim("tenant") != "" {
		t.Error("nil user should be anonymous")
	}
}

func TestAuthorize(t *testing.T) {
	policies := []Policy{
		NewPolicy("member", func(context.Context, *User) error { return nil }),
		NewPolicy("admin", func(_ context.Context, user *User) error {
			if !user.HasRole("admin") {
				return ErrForbidden
			}
			return nil
		}),
	}
	user := &User{Roles: []string{"admin"}}
	if err := Authorize(context.Background(), user, policies, "member"); err != nil {
		t.Fatalf("member: %v", err)
	}
	if err := Authorize(context.Background(), user, policies, "admin"); err != nil {
		t.Fatalf("admin: %v", err)
	}
	if err := Authorize(context.Background(), &User{}, policies, "admin"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("admin without role = %v", err)
	}

	err := Authorize(context.Background(), user, policies, "missing")
	var unknown *UnknownPolicyError
	if !errors.As(err, &unknown) || unknown.Name != "missing" {
		t.Fatalf("unknown = %#v", err)
	}
	if len(unknown.Available) != 2 || unknown.Available[0] != "admin" || unknown.Available[1] != "member" {
		t.Errorf("available = %#v", unknown.Available)
	}
}

func TestPolicyWithoutCheck(t *testing.T) {
	if err := (Policy{Name: "broken"}).Authorize(context.Background(), nil); !errors.Is(err, ErrInvalidPolicy) {
		t.Fatalf("Authorize error = %v", err)
	}
}

func TestHTTPErrors(t *testing.T) {
	var unauthorized *http.Error
	if !errors.As(ErrUnauthenticated, &unauthorized) || unauthorized.Status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated = %#v", ErrUnauthenticated)
	}
	var forbidden *http.Error
	if !errors.As(ErrForbidden, &forbidden) || forbidden.Status != http.StatusForbidden {
		t.Fatalf("forbidden = %#v", ErrForbidden)
	}
	if e := Unauthenticated("login"); e.Status != http.StatusUnauthorized || e.Message != "login" {
		t.Errorf("Unauthenticated = %#v", e)
	}
	if e := Forbidden("denied"); e.Status != http.StatusForbidden || e.Message != "denied" {
		t.Errorf("Forbidden = %#v", e)
	}
}
