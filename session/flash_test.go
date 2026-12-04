package session

import (
	"context"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	brackethttp "github.com/Toolifya/bracket/http"
)

func TestFlashLifecycle(t *testing.T) {
	ctx := context.Background()
	manager := New(NewMemoryStore())

	first, err := manager.Load(ctx, httptest.NewRequest(stdhttp.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	first.Flash("status", "saved")
	first.Flash("count", 2)
	if !first.Changed() {
		t.Fatal("Flash did not mark the session changed")
	}
	first.rotateFlash()
	writer := httptest.NewRecorder()
	if err := first.Save(ctx, writer); err != nil {
		t.Fatalf("Save: %v", err)
	}
	cookie := writer.Result().Cookies()[0]

	secondRequest := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	secondRequest.AddCookie(cookie)
	second, err := manager.Load(ctx, secondRequest)
	if err != nil {
		t.Fatal(err)
	}
	value, ok := second.GetFlash("status")
	if !ok || value != "saved" {
		t.Fatalf("GetFlash = %v, %v", value, ok)
	}
	if _, ok := second.GetFlash("status"); ok {
		t.Fatal("GetFlash returned a value twice")
	}
	if !second.Changed() {
		t.Fatal("GetFlash did not mark the session changed")
	}
	second.rotateFlash()
	writer = httptest.NewRecorder()
	if err := second.Save(ctx, writer); err != nil {
		t.Fatalf("Save second: %v", err)
	}

	thirdRequest := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	thirdRequest.AddCookie(cookie)
	third, err := manager.Load(ctx, thirdRequest)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := third.GetFlash("count"); ok {
		t.Fatal("unconsumed flash survived a request")
	}
	if _, ok := third.GetFlash("status"); ok {
		t.Fatal("consumed flash survived a request")
	}
}

func TestFlashesReturnsCopy(t *testing.T) {
	ctx := context.Background()
	manager := New(NewMemoryStore())

	first, err := manager.Load(ctx, httptest.NewRequest(stdhttp.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	first.Flash("a", 1)
	first.Flash("b", 2)
	first.rotateFlash()
	writer := httptest.NewRecorder()
	if err := first.Save(ctx, writer); err != nil {
		t.Fatal(err)
	}
	cookie := writer.Result().Cookies()[0]

	request := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	request.AddCookie(cookie)
	second, err := manager.Load(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	flashes := second.Flashes()
	if len(flashes) != 2 || flashes["a"] != float64(1) || flashes["b"] != float64(2) {
		t.Fatalf("Flashes = %v", flashes)
	}
	if again := second.Flashes(); again != nil {
		t.Fatalf("Flashes returned values twice: %v", again)
	}
}

func TestFlashMiddleware(t *testing.T) {
	manager := New(NewMemoryStore())
	router := brackethttp.NewRouter()
	router.Get("/set", func(c *brackethttp.Context) error {
		From(c).Flash("message", "hello")
		return c.String(brackethttp.StatusOK, "set")
	})
	read := func(c *brackethttp.Context) error {
		value, ok := From(c).GetFlash("message")
		if !ok {
			return c.String(brackethttp.StatusOK, "none")
		}
		text, _ := value.(string)
		return c.String(brackethttp.StatusOK, "%s", text)
	}
	router.Get("/read", read)
	router.Get("/read-again", read)

	kernel := brackethttp.NewKernel(router)
	kernel.Use(manager.Middleware())

	setRecorder := httptest.NewRecorder()
	kernel.ServeHTTP(setRecorder, httptest.NewRequest(stdhttp.MethodGet, "/set", nil))
	cookies := setRecorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %#v", cookies)
	}

	request := httptest.NewRequest(stdhttp.MethodGet, "/read", nil)
	request.AddCookie(cookies[0])
	readRecorder := httptest.NewRecorder()
	kernel.ServeHTTP(readRecorder, request)
	if readRecorder.Body.String() != "hello" {
		t.Fatalf("read = %q", readRecorder.Body.String())
	}

	again := httptest.NewRequest(stdhttp.MethodGet, "/read-again", nil)
	again.AddCookie(cookies[0])
	againRecorder := httptest.NewRecorder()
	kernel.ServeHTTP(againRecorder, again)
	if againRecorder.Body.String() != "none" {
		t.Fatalf("second read = %q", againRecorder.Body.String())
	}
}
