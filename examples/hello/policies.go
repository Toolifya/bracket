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

// EditorPolicy is resolved through the container and logs its decision with the
// injected logger. PoliciesWith(container) and CheckPolicyWith are generated
// when a container policy exists.
//
//bracket:policy editor -> @App.EditorPolicy
func (a *App) EditorPolicy(ctx context.Context, user *auth.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if user == nil || user.ID == "" {
		return auth.ErrUnauthenticated
	}
	if !user.HasRole("editor") {
		return auth.ErrForbidden
	}
	a.Logger.Info("editor policy granted", "user", user.ID)
	return nil
}
