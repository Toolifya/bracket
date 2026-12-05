package main

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/auth"
	"github.com/Toolifya/bracket/console"
	"github.com/Toolifya/bracket/event"
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/middleware"
	"github.com/Toolifya/bracket/scheduler"
	"github.com/Toolifya/bracket/session"
	"time"
)

func testRouter() *http.Router {
	router := http.NewRouter()
	RegisterRoutes(router)
	registerAssets(router)
	return router
}

func serve(method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	http.NewKernel(testRouter()).ServeHTTP(recorder, request)
	return recorder
}

func TestExampleCommands(t *testing.T) {
	container, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	commands := CommandsWith(container)
	if len(commands) != 3 {
		t.Fatalf("commands = %d, want 3", len(commands))
	}
	if commands[0].Name() != "env" || commands[1].Name() != "greet" || commands[2].Name() != "version" {
		t.Fatalf("commands = %s, %s, %s", commands[0].Name(), commands[1].Name(), commands[2].Name())
	}
}

func TestExampleSchedules(t *testing.T) {
	container, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	schedules := SchedulesWith(container)
	if len(schedules) != 3 {
		t.Fatalf("schedules = %d, want 3", len(schedules))
	}
	if schedules[0].Name != "audit" || schedules[0].Cron != "0 4 * * *" {
		t.Errorf("schedule = %#v", schedules[0])
	}
	if schedules[1].Name != "cleanup" || schedules[1].Cron != "0 3 * * *" {
		t.Errorf("schedule = %#v", schedules[1])
	}
	if schedules[2].Name != "heartbeat" || schedules[2].Cron != "*/15 * * * *" {
		t.Errorf("schedule = %#v", schedules[2])
	}
	for _, schedule := range schedules {
		if schedule.Run == nil {
			t.Errorf("scheduled task %s handler is nil", schedule.Name)
		}
	}
}

func TestExampleConsoleRegistry(t *testing.T) {
	container, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	command, ok := console.Lookup(CommandsWith(container), "greet")
	if !ok || command.Name() != "greet" {
		t.Fatalf("greet command = %#v", command)
	}
}

func TestExampleSchedulerRegistry(t *testing.T) {
	container, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	scheduler, err := scheduler.New(SchedulesWith(container)...)
	if err != nil {
		t.Fatalf("scheduler.New: %v", err)
	}
	due := scheduler.Due(time.Date(2024, 3, 4, 3, 0, 0, 0, time.UTC))
	if len(due) != 2 || due[0].Name != "cleanup" || due[1].Name != "heartbeat" {
		t.Fatalf("due at 03:00 = %#v", due)
	}
	due = scheduler.Due(time.Date(2024, 3, 4, 4, 0, 0, 0, time.UTC))
	if len(due) != 2 || due[0].Name != "audit" || due[1].Name != "heartbeat" {
		t.Fatalf("due at 04:00 = %#v", due)
	}
}

func TestExampleViews(t *testing.T) {
	engine, err := NewViews()
	if err != nil {
		t.Fatalf("NewViews: %v", err)
	}
	if !engine.Has("home") {
		t.Fatal("home view is missing")
	}

	var output bytes.Buffer
	err = engine.RenderWriter(&output, "home", map[string]string{
		"Title":     "<bracket>",
		"Framework": "bracket",
		"Message":   "merhaba & hoş geldin",
		"Footer":    "alt bilgi",
	})
	if err != nil {
		t.Fatalf("RenderWriter: %v", err)
	}
	text := output.String()
	for _, want := range []string{
		"<!doctype html>",
		"&lt;bracket&gt;",
		"merhaba &amp; hoş geldin",
		"<footer><small>alt bilgi</small></footer>",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output does not contain %q:\n%s", want, text)
		}
	}
}

func TestExampleEvents(t *testing.T) {
	events, err := NewEvents()
	if err != nil {
		t.Fatalf("NewEvents: %v", err)
	}
	ctx := context.Background()
	before := registrationCount.Load()
	if err := events.Dispatch(ctx, &UserRegistered{Email: "ada@example.com"}); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if got := registrationCount.Load(); got != before+1 {
		t.Fatalf("registrations = %d, want %d", got, before+1)
	}
	if err := events.DispatchUserRegistered(ctx, nil); !errors.Is(err, event.ErrNilEvent) {
		t.Fatalf("nil payload = %v", err)
	}
	var unknown *event.UnknownEventError
	if err := events.Dispatch(ctx, "unknown"); !errors.As(err, &unknown) {
		t.Fatalf("unknown payload = %v", err)
	}
}

func TestExampleFeatureDemo(t *testing.T) {
	before := registrationCount.Load()
	recorder := serve(http.MethodPost, "/features", `{"name":"ada","email":"ada@example.com"}`, map[string]string{"Content-Type": "application/json"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{
		`"cached":"ada@example.com"`,
		`"stored":"ada@example.com"`,
		`"mails":1`,
		`"processed":1`,
		`"queue_size":0`,
	} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}
	if got := registrationCount.Load(); got != before+1 {
		t.Errorf("registrations = %d, want %d", got, before+1)
	}

	recorder = serve(http.MethodPost, "/features", `{"name":"a","email":"ada@example.com"}`, map[string]string{"Content-Type": "application/json"})
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestExampleBindForm(t *testing.T) {
	recorder := serve(http.MethodPost, "/users/form", "name=ada&email=ada%40example.com", map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{`"name":"ada"`, `"email":"ada@example.com"`} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}

	recorder = serve(http.MethodPost, "/users/form?email=query%40example.com", "name=ada", map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), `"email":"query@example.com"`) {
		t.Fatalf("query bind = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = serve(http.MethodPost, "/users/form", "name=a&email=nope", map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{`must be at least 2 characters`, `must be a valid email address`} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}

	recorder = serve(http.MethodPost, "/users/form", `{"name":"ada"}`, map[string]string{"Content-Type": "application/json"})
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("json status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestExamplePolicies(t *testing.T) {
	container, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	policies := PoliciesWith(container)
	if len(policies) != 2 || policies[0].Name != "admin" || policies[1].Name != "editor" {
		t.Fatalf("policies = %#v", policies)
	}
	ctx := context.Background()
	if err := CheckPolicyWith(ctx, container, &auth.User{ID: "1", Roles: []string{"admin"}}, "admin"); err != nil {
		t.Fatalf("admin = %v", err)
	}
	if err := CheckPolicyWith(ctx, container, &auth.User{ID: "1"}, "admin"); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("non-admin = %v", err)
	}
	if err := CheckPolicyWith(ctx, container, nil, "admin"); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("anonymous = %v", err)
	}
	if err := CheckPolicyWith(ctx, container, &auth.User{ID: "2", Roles: []string{"editor"}}, "editor"); err != nil {
		t.Fatalf("editor = %v", err)
	}
	var unknown *auth.UnknownPolicyError
	if err := CheckPolicyWith(ctx, container, nil, "missing"); !errors.As(err, &unknown) {
		t.Fatalf("missing = %v", err)
	}
}

func TestExampleSession(t *testing.T) {
	manager := session.New(session.NewMemoryStore(), session.WithCookieName("demo_session"))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	current, err := manager.Load(context.Background(), request)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	current.Set("user", "ada")
	writer := httptest.NewRecorder()
	if err := current.Save(context.Background(), writer); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cookies := writer.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "demo_session" {
		t.Fatalf("cookies = %#v", cookies)
	}
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(cookies[0])
	loaded, err := manager.Load(context.Background(), request)
	if err != nil || loaded.String("user") != "ada" {
		t.Fatalf("loaded = %q, %v", loaded.String("user"), err)
	}
}

func TestExampleMigrations(t *testing.T) {
	if len(Migrations) != 1 {
		t.Fatalf("migrations = %d, want 1", len(Migrations))
	}
	if Migrations[0].Name != "20241203000000_create_users" {
		t.Errorf("migration = %q", Migrations[0].Name)
	}
	if Migrations[0].Up == nil {
		t.Error("migration Up is nil")
	}
}

func TestExampleContainer(t *testing.T) {
	t.Setenv("BRACKET_ENV", "test")
	t.Setenv("BRACKET_ADDR", "")

	container, err := NewContainer()
	if err != nil {
		t.Fatalf("NewContainer error: %v", err)
	}
	if container.App.Config.Env != "test" {
		t.Errorf("Env = %q", container.App.Config.Env)
	}
	if container.App.Config.Addr != ":8080" {
		t.Errorf("Addr = %q", container.App.Config.Addr)
	}
	if container.App.Greeter.Message != "bracket test" {
		t.Errorf("Message = %q", container.App.Greeter.Message)
	}
	if container.App.Greeter.Logger != container.Logger {
		t.Error("greeter did not receive the container logger")
	}
}

func TestExampleRoutes(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		target      string
		body        string
		headers     map[string]string
		wantStatus  int
		wantBody    string
		wantHeader  string
		headerValue string
	}{
		{name: "home", method: http.MethodGet, target: "/", wantStatus: http.StatusOK, wantBody: "<!doctype html>"},
		{name: "trailing slash", method: http.MethodGet, target: "/health/", wantStatus: http.StatusOK, wantBody: `"ok"`},
		{name: "param", method: http.MethodGet, target: "/users/42", wantStatus: http.StatusOK, wantBody: `"42"`},
		{
			name:       "create",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{"name":"ada","email":"ada@example.com"}`,
			headers:    map[string]string{"Content-Type": "application/json"},
			wantStatus: http.StatusCreated,
			wantBody:   `"ada"`,
		},
		{
			name:       "create without json",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{"name":"ada","email":"ada@example.com"}`,
			wantStatus: http.StatusUnsupportedMediaType,
		},
		{
			name:       "create missing fields",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{}`,
			headers:    map[string]string{"Content-Type": "application/json"},
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `"name":"is required"`,
		},
		{
			name:       "create short name",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{"name":"a","email":"ada@example.com"}`,
			headers:    map[string]string{"Content-Type": "application/json"},
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `must be at least 2 characters`,
		},
		{
			name:       "create invalid email",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{"name":"ada","email":"nope"}`,
			headers:    map[string]string{"Content-Type": "application/json"},
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `must be a valid email address`,
		},
		{
			name:       "create invalid nested address",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{"name":"ada","email":"ada@example.com","address":{"city":"","zip":"1"}}`,
			headers:    map[string]string{"Content-Type": "application/json"},
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `"address.city":"is required"`,
		},
		{
			name:       "create with valid address",
			method:     http.MethodPost,
			target:     "/users",
			body:       `{"name":"ada","email":"ada@example.com","address":{"city":"Ankara","zip":"06000"}}`,
			headers:    map[string]string{"Content-Type": "application/json"},
			wantStatus: http.StatusCreated,
			wantBody:   `"ada"`,
		},
		{name: "catch-all", method: http.MethodGet, target: "/files/a/b.txt", wantStatus: http.StatusOK, wantBody: "a/b.txt"},
		{name: "event count", method: http.MethodGet, target: "/events", wantStatus: http.StatusOK, wantBody: `"registrations"`},
		{name: "not found", method: http.MethodGet, target: "/missing", wantStatus: http.StatusNotFound},
		{
			name:        "method not allowed",
			method:      http.MethodPut,
			target:      "/health",
			wantStatus:  http.StatusMethodNotAllowed,
			wantHeader:  "Allow",
			headerValue: "GET, HEAD",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := serve(test.method, test.target, test.body, test.headers)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantBody != "" && !strings.Contains(recorder.Body.String(), test.wantBody) {
				t.Errorf("body = %q, want substring %q", recorder.Body.String(), test.wantBody)
			}
			if test.wantHeader != "" {
				if got := recorder.Header().Get(test.wantHeader); got != test.headerValue {
					t.Errorf("%s = %q, want %q", test.wantHeader, got, test.headerValue)
				}
			}
		})
	}
}

func TestExampleMiddlewareHeaders(t *testing.T) {
	kernel := http.NewKernel(testRouter())
	kernel.Use(middleware.RequestID(), middleware.SecureHeaders())
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get(middleware.DefaultRequestIDHeader); got == "" {
		t.Error("missing request id")
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
}

func TestExampleCORS(t *testing.T) {
	cors, err := middleware.NewCORS(middleware.CORSConfig{
		AllowedOrigins: []string{"https://app.example.com"},
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		AllowedHeaders: []string{"Content-Type", "X-Request-ID"},
	})
	if err != nil {
		t.Fatalf("NewCORS: %v", err)
	}
	kernel := http.NewKernel(testRouter())
	kernel.Use(middleware.RequestID(), middleware.SecureHeaders(), cors.Middleware())

	preflight := httptest.NewRequest(http.MethodOptions, "/health", nil)
	preflight.Header.Set("Origin", "https://app.example.com")
	preflight.Header.Set("Access-Control-Request-Method", http.MethodGet)
	preflightRecorder := httptest.NewRecorder()
	kernel.ServeHTTP(preflightRecorder, preflight)
	if preflightRecorder.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, body = %q", preflightRecorder.Code, preflightRecorder.Body.String())
	}
	if got := preflightRecorder.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Errorf("preflight origin = %q", got)
	}

	actual := httptest.NewRequest(http.MethodGet, "/health", nil)
	actual.Header.Set("Origin", "https://app.example.com")
	actualRecorder := httptest.NewRecorder()
	kernel.ServeHTTP(actualRecorder, actual)
	if actualRecorder.Code != http.StatusOK {
		t.Fatalf("actual status = %d", actualRecorder.Code)
	}
	if got := actualRecorder.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Errorf("actual origin = %q", got)
	}
}
