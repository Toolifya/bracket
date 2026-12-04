package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/Toolifya/bracket/cache"
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/mail"
	"github.com/Toolifya/bracket/queue"
	"github.com/Toolifya/bracket/storage"
)

// FeatureReport shows that every subsystem ran during one self-contained
// request. Değerler yalnızca tanıtım amaçlıdır; gerçek uygulamalar bu
// kaynakları genellikle container üzerinden uygulama ömrü boyunca yaşatır.
type FeatureReport struct {
	Cached        string `json:"cached"`
	Stored        string `json:"stored"`
	Mails         int    `json:"mails"`
	Processed     int    `json:"processed"`
	QueueSize     int    `json:"queue_size"`
	Registrations int64  `json:"registrations"`
}

// FeatureDemo exercises cache, storage, mail, queue and events end to end.
// Geçici dizinler istek sonunda silinir.
func FeatureDemo(c *http.Context) error {
	var input CreateUser
	if err := c.BindJSON(&input); err != nil {
		return err
	}
	ctx := c.Request.Context()

	events, err := NewEvents()
	if err != nil {
		return err
	}
	if err := events.DispatchUserRegistered(ctx, &UserRegistered{Email: input.Email}); err != nil {
		return err
	}

	cacheStore := cache.NewMemoryStore()
	if err := cacheStore.Set(ctx, "feature.email", []byte(input.Email), 5*time.Minute); err != nil {
		return err
	}
	cached, found, err := cacheStore.Get(ctx, "feature.email")
	if err != nil {
		return err
	}
	if !found || string(cached) != input.Email {
		return http.Internal("feature demo cache is inconsistent")
	}

	base, err := os.MkdirTemp("", "bracket-feature-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(base)

	disk, err := storage.NewLocal(filepath.Join(base, "storage"))
	if err != nil {
		return err
	}
	defer disk.Close()
	if err := disk.Put(ctx, "demo/message.txt", []byte(input.Email)); err != nil {
		return err
	}
	stored, err := disk.Get(ctx, "demo/message.txt")
	if err != nil {
		return err
	}
	if string(stored) != input.Email {
		return http.Internal("feature demo storage is inconsistent")
	}

	mailer := mail.NewMemoryMailer()
	if err := mailer.Send(ctx, mail.Message{
		From:    "noreply@example.com",
		To:      []string{input.Email},
		Subject: "bracket feature demo",
		Text:    "compile-time MVC",
	}); err != nil {
		return err
	}
	if len(mailer.Messages()) != 1 {
		return http.Internal("feature demo mailer is inconsistent")
	}

	queueStore, err := queue.NewFile(filepath.Join(base, "queue"))
	if err != nil {
		return err
	}
	defer queueStore.Close()
	processed := 0
	worker := &queue.Worker{
		Queue: queueStore,
		Handlers: map[string]queue.Handler{
			"feature.notify": func(ctx context.Context, payload []byte) error {
				if string(payload) != input.Email {
					return errors.New("feature demo queue payload is inconsistent")
				}
				processed++
				return nil
			},
		},
	}
	if _, err := queueStore.Push(ctx, "feature.notify", []byte(input.Email), 0); err != nil {
		return err
	}
	if err := worker.Work(ctx); err != nil {
		return err
	}
	if processed != 1 {
		return http.Internal("feature demo worker did not process the job")
	}
	size, err := queueStore.Size(ctx)
	if err != nil {
		return err
	}
	if size != 0 {
		return http.Internal("feature demo queue is not empty")
	}

	return c.JSON(http.StatusOK, FeatureReport{
		Cached:        string(cached),
		Stored:        string(stored),
		Mails:         len(mailer.Messages()),
		Processed:     processed,
		QueueSize:     size,
		Registrations: registrationCount.Load(),
	})
}
