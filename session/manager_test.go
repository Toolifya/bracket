package session

import (
	"context"
	"errors"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	brackethttp "github.com/Toolifya/bracket/http"
)

func TestManagerSaveAndLoad(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	manager := New(store,
		WithCookieName("demo_session"),
		WithTTL(time.Hour),
		WithPath("/app"),
		WithSecure(true),
		WithSameSite(stdhttp.SameSiteStrictMode),
	)
	request := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	current, err := manager.Load(ctx, request)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if current.ID() == "" || current.Changed() {
		t.Fatalf("new session id=%q changed=%v", current.ID(), current.Changed())
	}
	current.Set("user", "ada")
	current.Set("count", 2)
	if !current.Changed() {
		t.Error("Set did not mark the session changed")
	}
	writer := httptest.NewRecorder()
	if err := current.Save(ctx, writer); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cookies := writer.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %#v", cookies)
	}
	cookie := cookies[0]
	if cookie.Name != "demo_session" || cookie.Value != current.ID() || cookie.Path != "/app" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != stdhttp.SameSiteStrictMode {
		t.Fatalf("cookie = %#v", cookie)
	}
	if cookie.MaxAge != 3600 {
		t.Errorf("MaxAge = %d", cookie.MaxAge)
	}
	if current.Changed() {
		t.Error("Save left the session dirty")
	}

	loadedRequest := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	loadedRequest.AddCookie(cookie)
	loaded, err := manager.Load(ctx, loadedRequest)
	if err != nil {
		t.Fatalf("Load saved: %v", err)
	}
	if loaded.ID() != current.ID() || loaded.String("user") != "ada" {
		t.Fatalf("loaded = %q, %q", loaded.ID(), loaded.String("user"))
	}
	if value, ok := loaded.Get("count"); !ok || value != float64(2) {
		t.Errorf("count = %#v, %v", value, ok)
	}
	loaded.Set("user", "grace")
	writer = httptest.NewRecorder()
	if err := loaded.Save(ctx, writer); err != nil {
		t.Fatalf("second Save: %v", err)
	}
	saved, found, err := store.Load(ctx, current.ID())
	if err != nil || !found || saved["user"] != "grace" {
		t.Fatalf("stored = %#v, %v, %v", saved, found, err)
	}
}

func TestManagerIgnoresUnknownCookies(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	manager := New(store, WithCookieName("demo_session"))
	unknown, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	request.AddCookie(&stdhttp.Cookie{Name: "demo_session", Value: unknown})
	current, err := manager.Load(ctx, request)
	if err != nil {
		t.Fatalf("Load unknown: %v", err)
	}
	if current.ID() == unknown || current.ID() == "" {
		t.Fatalf("unknown cookie was adopted: %q", current.ID())
	}
	if current.Changed() {
		t.Error("new session should be clean")
	}

	request.AddCookie(&stdhttp.Cookie{Name: "demo_session", Value: "not-a-session"})
	malformed, err := manager.Load(ctx, request)
	if err != nil || malformed.ID() == "not-a-session" {
		t.Fatalf("malformed Load = %#v, %v", malformed, err)
	}
}

func TestSessionRegenerate(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	manager := New(store, WithCookieName("demo_session"))
	request := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	current, err := manager.Load(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	current.Set("user", "ada")
	if err := current.Save(ctx, httptest.NewRecorder()); err != nil {
		t.Fatal(err)
	}
	oldID := current.ID()
	writer := httptest.NewRecorder()
	if err := current.Regenerate(ctx, writer); err != nil {
		t.Fatalf("Regenerate: %v", err)
	}
	if current.ID() == oldID || current.ID() == "" {
		t.Fatalf("id was not rotated: %q", current.ID())
	}
	if _, found, _ := store.Load(ctx, oldID); found {
		t.Error("old session was not deleted")
	}
	data, found, err := store.Load(ctx, current.ID())
	if err != nil || !found || data["user"] != "ada" {
		t.Fatalf("new session = %#v, %v, %v", data, found, err)
	}
	cookies := writer.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != current.ID() {
		t.Fatalf("cookies = %#v", cookies)
	}
}

func TestSessionDestroy(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	manager := New(store, WithCookieName("demo_session"))
	current, err := manager.Load(ctx, httptest.NewRequest(stdhttp.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	current.Set("user", "ada")
	if err := current.Save(ctx, httptest.NewRecorder()); err != nil {
		t.Fatal(err)
	}
	id := current.ID()
	writer := httptest.NewRecorder()
	if err := current.Destroy(ctx, writer); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, found, _ := store.Load(ctx, id); found {
		t.Error("destroyed session remains in the store")
	}
	cookies := writer.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge >= 0 || cookies[0].Value != "" {
		t.Fatalf("cookies = %#v", cookies)
	}
	if err := current.Destroy(ctx, httptest.NewRecorder()); err != nil {
		t.Errorf("second Destroy = %v", err)
	}
	if err := current.Save(ctx, httptest.NewRecorder()); !errors.Is(err, ErrDestroyed) {
		t.Errorf("Save after Destroy = %v", err)
	}
}

func TestMiddleware(t *testing.T) {
	manager := New(NewMemoryStore(), WithCookieName("demo_session"))
	router := brackethttp.NewRouter()
	router.Get("/login", func(c *brackethttp.Context) error {
		current := From(c)
		if current == nil {
			return brackethttp.Internal("session missing")
		}
		current.Set("user", "ada")
		return c.JSON(stdhttp.StatusOK, map[string]string{"ok": "true"})
	})
	router.Get("/me", func(c *brackethttp.Context) error {
		current := From(c)
		if current == nil {
			return brackethttp.Internal("session missing")
		}
		return c.JSON(stdhttp.StatusOK, map[string]string{"user": current.String("user")})
	})
	kernel := brackethttp.NewKernel(router).Use(manager.Middleware())

	login := httptest.NewRecorder()
	kernel.ServeHTTP(login, httptest.NewRequest(stdhttp.MethodGet, "/login", nil))
	if login.Code != stdhttp.StatusOK {
		t.Fatalf("login status = %d, body %q", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "demo_session" {
		t.Fatalf("login cookies = %#v, header = %q", cookies, login.Header().Get("Set-Cookie"))
	}

	request := httptest.NewRequest(stdhttp.MethodGet, "/me", nil)
	request.AddCookie(cookies[0])
	me := httptest.NewRecorder()
	kernel.ServeHTTP(me, request)
	if me.Code != stdhttp.StatusOK || !strings.Contains(me.Body.String(), "ada") {
		t.Fatalf("me status = %d, body %q", me.Code, me.Body.String())
	}
	if len(me.Result().Cookies()) != 0 {
		t.Errorf("read-only request refreshed the cookie: %#v", me.Result().Cookies())
	}

	anonymous := httptest.NewRecorder()
	kernel.ServeHTTP(anonymous, httptest.NewRequest(stdhttp.MethodGet, "/me", nil))
	if anonymous.Code != stdhttp.StatusOK || !strings.Contains(anonymous.Body.String(), `"user":""`) {
		t.Fatalf("anonymous status = %d, body %q", anonymous.Code, anonymous.Body.String())
	}
}

func TestMiddlewareSaveFailure(t *testing.T) {
	manager := New(failingStore{}, WithCookieName("demo_session"))
	router := brackethttp.NewRouter()
	router.Get("/mutate", func(c *brackethttp.Context) error {
		current := From(c)
		current.Set("user", "ada")
		return nil
	})
	kernel := brackethttp.NewKernel(router).Use(manager.Middleware())
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(stdhttp.MethodGet, "/mutate", nil))
	if recorder.Code != stdhttp.StatusInternalServerError {
		t.Fatalf("status = %d, body %q", recorder.Code, recorder.Body.String())
	}
}

type failingStore struct{}

func (failingStore) Load(context.Context, string) (Data, bool, error) {
	return nil, false, nil
}

func (failingStore) Save(context.Context, string, Data, time.Time) error {
	return errors.New("save failed")
}

func (failingStore) Delete(context.Context, string) error { return nil }

func TestManagerErrors(t *testing.T) {
	ctx := context.Background()
	var manager *Manager
	if _, err := manager.Load(ctx, httptest.NewRequest(stdhttp.MethodGet, "/", nil)); !errors.Is(err, ErrNilManager) {
		t.Errorf("nil manager Load = %v", err)
	}
	if _, err := New(NewMemoryStore()).Load(ctx, nil); !errors.Is(err, ErrNilRequest) {
		t.Errorf("nil request Load = %v", err)
	}
	if _, err := New(NewMemoryStore()).Load(nil, httptest.NewRequest(stdhttp.MethodGet, "/", nil)); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context Load = %v", err)
	}
	if err := (&Session{}).Save(ctx, nil); !errors.Is(err, ErrNilManager) {
		t.Errorf("empty Session Save = %v", err)
	}
	var current *Session
	if err := current.Save(ctx, nil); !errors.Is(err, ErrNilSession) {
		t.Errorf("nil Session Save = %v", err)
	}
	if err := current.Destroy(ctx, nil); !errors.Is(err, ErrNilSession) {
		t.Errorf("nil Session Destroy = %v", err)
	}
	if err := New(NewMemoryStore()).Middleware()(nil)(nil); err == nil {
		t.Error("middleware accepted a nil context")
	}
	if From(nil) != nil {
		t.Error("From(nil) is not nil")
	}
}

func TestManagerOptions(t *testing.T) {
	manager := New(NewMemoryStore(),
		WithCookieName("bad name"),
		WithTTL(0),
		WithPath("relative"),
		WithClock(nil),
	)
	if manager.cookieName != defaultCookieName || manager.ttl != defaultTTL || manager.path != "/" {
		t.Fatalf("manager = %+v", manager)
	}
	store := NewMemoryStore()
	now := time.Date(2024, 3, 4, 12, 0, 0, 0, time.UTC)
	manager = New(store, WithClock(func() time.Time { return now }), WithTTL(time.Minute))
	current, err := manager.Load(ctxBackground(), httptest.NewRequest(stdhttp.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	current.Set("user", "ada")
	if err := current.Save(ctxBackground(), httptest.NewRecorder()); err != nil {
		t.Fatal(err)
	}
	store.now = func() time.Time { return now.Add(time.Minute) }
	if _, found, _ := store.Load(ctxBackground(), current.ID()); found {
		t.Error("clock option did not drive expiry")
	}
}

func ctxBackground() context.Context { return context.Background() }
