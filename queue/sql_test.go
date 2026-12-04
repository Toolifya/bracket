package queue

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestSQL(t *testing.T) (*SQL, *fakeQueueDB, *time.Time) {
	t.Helper()
	fake := newFakeQueueDB()
	queue := NewSQL(fake.wrap())
	now := time.Unix(2_000, 0)
	queue.now = func() time.Time { return now }
	if err := queue.Ensure(context.Background()); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	return queue, fake, &now
}

func TestSQLRoundTrip(t *testing.T) {
	ctx := context.Background()
	queue, _, now := newTestSQL(t)

	first, err := queue.Push(ctx, "mail.send", []byte("hello"), 0)
	if err != nil {
		t.Fatalf("Push: %v", err)
	}
	second, err := queue.Push(ctx, "report.build", nil, time.Hour)
	if err != nil {
		t.Fatalf("Push delayed: %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 2 {
		t.Fatalf("Size = %d, %v", size, err)
	}

	job, err := queue.Reserve(ctx)
	if err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if job.ID != first || job.Name != "mail.send" || string(job.Payload) != "hello" || job.Attempts != 1 {
		t.Fatalf("job = %#v", job)
	}
	if _, err := queue.Reserve(ctx); !errors.Is(err, ErrEmpty) {
		t.Fatalf("second Reserve = %v", err)
	}

	if err := queue.Release(ctx, first, 10*time.Minute); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if _, err := queue.Reserve(ctx); !errors.Is(err, ErrEmpty) {
		t.Fatalf("Reserve after release = %v", err)
	}
	*now = now.Add(11 * time.Minute)
	job, err = queue.Reserve(ctx)
	if err != nil {
		t.Fatalf("Reserve after release delay: %v", err)
	}
	if job.ID != first || job.Attempts != 2 {
		t.Fatalf("released job = %#v", job)
	}
	if err := queue.Delete(ctx, first); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := queue.Delete(ctx, first); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete = %v", err)
	}

	*now = now.Add(2 * time.Hour)
	job, err = queue.Reserve(ctx)
	if err != nil {
		t.Fatalf("Reserve delayed: %v", err)
	}
	if job.ID != second || job.Attempts != 1 {
		t.Fatalf("delayed job = %#v", job)
	}
	if err := queue.Delete(ctx, second); err != nil {
		t.Fatal(err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
	if err := queue.Clear(ctx); err != nil {
		t.Fatalf("Clear: %v", err)
	}
}

func TestSQLClear(t *testing.T) {
	ctx := context.Background()
	queue, fake, _ := newTestSQL(t)
	for index := 0; index < 3; index++ {
		if _, err := queue.Push(ctx, "task.run", []byte{byte(index)}, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := queue.Clear(ctx); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if len(fake.all()) != 0 {
		t.Fatalf("rows remaining = %d", len(fake.all()))
	}
}

func TestSQLCorruptPayload(t *testing.T) {
	ctx := context.Background()
	queue, fake, _ := newTestSQL(t)
	fake.put("00000000000000000000000000000000", fakeQueueRow{
		name: "task.run", payload: "not-base64", availableAt: 0, createdAt: 0,
	})
	if _, err := queue.Reserve(ctx); err == nil {
		t.Fatal("Reserve accepted corrupt payload")
	}
}

func TestSQLValidationAndFailures(t *testing.T) {
	ctx := context.Background()
	var nilQueue *SQL
	if err := nilQueue.Ensure(ctx); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Ensure = %v", err)
	}
	if _, err := nilQueue.Push(ctx, "x", nil, 0); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Push = %v", err)
	}
	if _, err := nilQueue.Reserve(ctx); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Reserve = %v", err)
	}
	if err := nilQueue.Delete(ctx, "00000000000000000000000000000000"); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Delete = %v", err)
	}
	if err := nilQueue.Release(ctx, "00000000000000000000000000000000", 0); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Release = %v", err)
	}
	if _, err := nilQueue.Size(ctx); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Size = %v", err)
	}
	if err := nilQueue.Clear(ctx); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Clear = %v", err)
	}

	queue, fake, _ := newTestSQL(t)
	if _, err := queue.Push(nil, "x", nil, 0); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	if _, err := queue.Push(ctx, "", nil, 0); !errors.Is(err, ErrEmptyName) {
		t.Errorf("empty name = %v", err)
	}
	if _, err := queue.Push(ctx, "bad/name", nil, 0); !errors.Is(err, ErrInvalidName) {
		t.Errorf("invalid name = %v", err)
	}
	if err := queue.Delete(ctx, "bad"); !errors.Is(err, ErrInvalidJobID) {
		t.Errorf("invalid Delete = %v", err)
	}
	if err := queue.Release(ctx, "bad", 0); !errors.Is(err, ErrInvalidJobID) {
		t.Errorf("invalid Release = %v", err)
	}

	fake.setFail(true)
	if _, err := queue.Push(ctx, "task.run", nil, 0); err == nil {
		t.Error("Push succeeded with a failing database")
	}
	if _, err := queue.Reserve(ctx); err == nil {
		t.Error("Reserve succeeded with a failing database")
	}
	if _, err := queue.Size(ctx); err == nil {
		t.Error("Size succeeded with a failing database")
	}
	if err := queue.Clear(ctx); err == nil {
		t.Error("Clear succeeded with a failing database")
	}
}
