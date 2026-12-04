package session

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"
)

func BenchmarkManagerLoad(b *testing.B) {
	ctx := context.Background()
	manager := New(NewMemoryStore(), WithTTL(time.Hour))

	session, err := manager.Load(ctx, httptest.NewRequest("GET", "/", nil))
	if err != nil {
		b.Fatal(err)
	}
	session.Set("user_id", "42")
	writer := httptest.NewRecorder()
	if err := session.Save(ctx, writer); err != nil {
		b.Fatal(err)
	}
	cookie := writer.Result().Cookies()[0]
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(cookie)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := manager.Load(ctx, request); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkManagerSave(b *testing.B) {
	ctx := context.Background()
	manager := New(NewMemoryStore(), WithTTL(time.Hour))
	session, err := manager.Load(ctx, httptest.NewRequest("GET", "/", nil))
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		session.Set("counter", i)
		writer := httptest.NewRecorder()
		if err := session.Save(ctx, writer); err != nil {
			b.Fatal(err)
		}
	}
}
