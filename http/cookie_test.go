package http

import (
	"errors"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
)

func TestContextCookieHelpers(t *testing.T) {
	request := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	request.AddCookie(&stdhttp.Cookie{Name: "theme", Value: "dark"})
	recorder := httptest.NewRecorder()
	ctx := NewContext(recorder, request)

	cookie, err := ctx.Cookie("theme")
	if err != nil || cookie.Value != "dark" {
		t.Fatalf("Cookie = %v, %v", cookie, err)
	}
	if _, err := ctx.Cookie("missing"); !errors.Is(err, stdhttp.ErrNoCookie) {
		t.Errorf("missing cookie = %v", err)
	}

	ctx.SetCookie(&Cookie{Name: "token", Value: "abc", Path: "/", HttpOnly: true})
	ctx.DeleteCookie("old")
	ctx.SetCookie(nil)

	cookies := recorder.Result().Cookies()
	var token, old *stdhttp.Cookie
	for _, item := range cookies {
		switch item.Name {
		case "token":
			token = item
		case "old":
			old = item
		}
	}
	if token == nil || token.Value != "abc" || !token.HttpOnly {
		t.Errorf("token = %#v", token)
	}
	if old == nil || old.MaxAge >= 0 {
		t.Errorf("old = %#v", old)
	}
}

func TestCookieNilContext(t *testing.T) {
	var ctx *Context
	if _, err := ctx.Cookie("x"); !errors.Is(err, ErrNilContext) {
		t.Errorf("Cookie = %v", err)
	}
	ctx.SetCookie(&stdhttp.Cookie{Name: "x"})
	ctx.DeleteCookie("x")
}
