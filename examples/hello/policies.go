package main

import (
	"context"

	"github.com/Toolifya/bracket/auth"
)

//bracket:policy admin
func AdminPolicy(ctx context.Context, user *auth.User) error {
	if user == nil || user.ID == "" {
		return auth.ErrUnauthenticated
	}
	if !user.HasRole("admin") {
		return auth.ErrForbidden
	}
	return nil
}
