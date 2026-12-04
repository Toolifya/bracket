package auth

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Check is one generated policy body.
type Check func(ctx context.Context, user *User) error

// Policy is a named authorization check registered at generation time.
type Policy struct {
	Name  string
	Check Check
}

// NewPolicy names a policy check.
func NewPolicy(name string, check Check) Policy {
	return Policy{Name: name, Check: check}
}

// Authorize runs p for user.
func (p Policy) Authorize(ctx context.Context, user *User) error {
	if p.Check == nil {
		return fmt.Errorf("%w: %q has no check", ErrInvalidPolicy, p.Name)
	}
	return p.Check(ctx, user)
}

// Authorize runs the first policy named name. Bilinmeyen politika
// UnknownPolicyError döner.
func Authorize(ctx context.Context, user *User, policies []Policy, name string) error {
	for _, policy := range policies {
		if policy.Name != name {
			continue
		}
		return policy.Authorize(ctx, user)
	}
	return &UnknownPolicyError{Name: name, Available: PolicyNames(policies)}
}

// PolicyNames returns policy names in sorted order.
func PolicyNames(policies []Policy) []string {
	names := make([]string, 0, len(policies))
	for _, policy := range policies {
		if strings.TrimSpace(policy.Name) == "" {
			continue
		}
		names = append(names, policy.Name)
	}
	sort.Strings(names)
	return names
}

// ErrInvalidPolicy is returned when a policy has no check.
var ErrInvalidPolicy = errors.New("auth: policy is invalid")

// UnknownPolicyError reports a policy name that was not registered.
type UnknownPolicyError struct {
	Name      string
	Available []string
}

// Error implements error.
func (e *UnknownPolicyError) Error() string {
	if len(e.Available) == 0 {
		return fmt.Sprintf("auth: unknown policy %q", e.Name)
	}
	return fmt.Sprintf("auth: unknown policy %q (available: %s)", e.Name, strings.Join(e.Available, ", "))
}
