package queue

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newTestFile(t *testing.T) (*File, *time.Time) {
	t.Helper()
	queue, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("NewFile: %v", err)
	}
	now := time.Unix(1_000, 0)
	queue.now = func() time.Time { return now }
	return queue, &now
}

func TestFileRoundTrip(t *testing.T) {
	ctx := context.Background()
	queue, now := newTestFile(t)
	*now = time.Unix(1_000, 0)

	id, err := queue.Push(ctx, "mail.send", []byte("hello"), 0)
	if err != nil {
		t.Fatalf("Push: %v", err)
	}
	if err := validateID(id); err != nil {
		t.Fatalf("id: %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 1 {
		t.Fatalf("Size = %d, %v", size, err)
	}

	job, err := queue.Reserve(ctx)
	if err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if job.ID != id || job.Name != "mail.send" || string(job.Payload) != "hello" || job.Attempts != 1 {
		t.Fatalf("job = %#v", job)
	}
	if _, err := queue.Reserve(ctx); !errors.Is(err, ErrEmpty) {
		t.Fatalf("second Reserve = %v", err)
	}
	if err := queue.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := queue.Delete(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete = %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}
	if err := queue.Clear(ctx); err != nil {
		t.Fatalf("Clear empty: %v", err)
	}
}

func TestFileDelayedAndRelease(t *testing.T) {
	ctx := context.Background()
	queue, now := newTestFile(t)

	id, err := queue.Push(ctx, "report.build", nil, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Reserve(ctx); !errors.Is(err, ErrEmpty) {
		t.Fatalf("Reserve delayed = %v", err)
	}
	*now = now.Add(time.Minute)
	job, err := queue.Reserve(ctx)
	if err != nil {
		t.Fatalf("Reserve after delay: %v", err)
	}
	if job.ID != id || job.Attempts != 1 {
		t.Fatalf("job = %#v", job)
	}

	if err := queue.Release(ctx, id, time.Hour); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if _, err := queue.Reserve(ctx); !errors.Is(err, ErrEmpty) {
		t.Fatalf("Reserve after release = %v", err)
	}
	*now = now.Add(time.Hour)
	job, err = queue.Reserve(ctx)
	if err != nil {
		t.Fatalf("Reserve after release delay: %v", err)
	}
	if job.Attempts != 2 {
		t.Fatalf("attempts = %d", job.Attempts)
	}
	if err := queue.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := queue.Release(ctx, id, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Release missing = %v", err)
	}
}

func TestFileClearAndConcurrentReserve(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	const jobs = 25
	for index := 0; index < jobs; index++ {
		if _, err := queue.Push(ctx, "task.run", []byte{byte(index)}, 0); err != nil {
			t.Fatal(err)
		}
	}

	var (
		mu      sync.Mutex
		seen    = make(map[string]bool)
		wg      sync.WaitGroup
		failure error
	)
	for worker := 0; worker < 5; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				job, err := queue.Reserve(ctx)
				if errors.Is(err, ErrEmpty) {
					return
				}
				if err != nil {
					mu.Lock()
					if failure == nil {
						failure = err
					}
					mu.Unlock()
					return
				}
				mu.Lock()
				if seen[job.ID] {
					failure = errors.New("job reserved twice")
				}
				seen[job.ID] = true
				mu.Unlock()
				if err := queue.Delete(ctx, job.ID); err != nil {
					mu.Lock()
					if failure == nil {
						failure = err
					}
					mu.Unlock()
					return
				}
			}
		}()
	}
	wg.Wait()
	if failure != nil {
		t.Fatal(failure)
	}
	if len(seen) != jobs {
		t.Fatalf("reserved %d of %d jobs", len(seen), jobs)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size = %d, %v", size, err)
	}

	if _, err := queue.Push(ctx, "task.one", nil, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Push(ctx, "task.two", nil, 0); err != nil {
		t.Fatal(err)
	}
	if err := queue.Clear(ctx); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if size, err := queue.Size(ctx); err != nil || size != 0 {
		t.Fatalf("Size after Clear = %d, %v", size, err)
	}
}

func TestFileValidationAndCorruption(t *testing.T) {
	ctx := context.Background()
	queue, _ := newTestFile(t)
	var nilQueue *File
	if _, err := nilQueue.Push(ctx, "x", nil, 0); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Push = %v", err)
	}
	if err := nilQueue.Clear(ctx); !errors.Is(err, ErrNilQueue) {
		t.Errorf("nil Clear = %v", err)
	}
	if _, err := NewFile(""); err == nil {
		t.Error("NewFile accepted an empty directory")
	}

	if _, err := queue.Push(nil, "x", nil, 0); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	if _, err := queue.Push(ctx, "", nil, 0); !errors.Is(err, ErrEmptyName) {
		t.Errorf("empty name = %v", err)
	}
	if _, err := queue.Push(ctx, "bad/name", nil, 0); !errors.Is(err, ErrInvalidName) {
		t.Errorf("invalid name = %v", err)
	}
	for _, id := range []string{"", "../escape", "ABC", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if err := queue.Delete(ctx, id); !errors.Is(err, ErrInvalidJobID) {
			t.Errorf("Delete(%q) = %v", id, err)
		}
		if err := queue.Release(ctx, id, 0); !errors.Is(err, ErrInvalidJobID) {
			t.Errorf("Release(%q) = %v", id, err)
		}
	}

	path := filepath.Join(queue.pendingDir(), "00000000000000000000000000000000.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := queue.Reserve(ctx); err == nil {
		t.Fatal("Reserve accepted corrupt json")
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	infos, err := os.ReadDir(queue.pendingDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 0 {
		t.Fatalf("pending entries = %v", infos)
	}
}

func TestFileReservesEveryJob(t *testing.T) {
	ctx := context.Background()
	queue, now := newTestFile(t)
	var ids []string
	for index := 0; index < 4; index++ {
		*now = now.Add(time.Second)
		id, err := queue.Push(ctx, "ordered", []byte{byte(index)}, 0)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	seen := make(map[string]bool)
	for {
		job, err := queue.Reserve(ctx)
		if errors.Is(err, ErrEmpty) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		seen[job.ID] = true
		if err := queue.Delete(ctx, job.ID); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		if !seen[id] {
			t.Fatalf("job %s was not reserved", id)
		}
	}
}
