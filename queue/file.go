package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	pendingDirName  = "pending"
	reservedDirName = "reserved"
	jobExtension    = ".json"
)

// File stores jobs as JSON files. Pending and reserved directories are kept
// apart so Reserve can claim a job atomically with a rename.
type File struct {
	dir string
	now func() time.Time
}

// NewFile creates (or opens) a file-backed queue rooted at dir.
func NewFile(dir string) (*File, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("queue: directory is empty")
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("queue: resolve directory: %w", err)
	}
	queue := &File{dir: absolute, now: time.Now}
	for _, directory := range []string{queue.pendingDir(), queue.reservedDir()} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return nil, fmt.Errorf("queue: create %s: %w", directory, err)
		}
	}
	return queue, nil
}

// Dir returns the absolute queue directory.
func (f *File) Dir() string {
	if f == nil {
		return ""
	}
	return f.dir
}

// Close releases queue resources. File has no open handles.
func (f *File) Close() error {
	return nil
}

// Push stores a job and returns its generated id.
func (f *File) Push(ctx context.Context, name string, payload []byte, delay time.Duration) (string, error) {
	if f == nil {
		return "", ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return "", err
	}
	if err := validateName(name); err != nil {
		return "", err
	}
	job, err := newJob(name, payload, delay, f.clock())
	if err != nil {
		return "", err
	}
	if err := writeFileJob(f.pendingPath(job.ID), job); err != nil {
		return "", err
	}
	return job.ID, nil
}

// Reserve atomically claims one available job. It returns ErrEmpty when none
// is ready.
func (f *File) Reserve(ctx context.Context) (*Job, error) {
	if f == nil {
		return nil, ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(f.pendingDir())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ErrEmpty
		}
		return nil, fmt.Errorf("queue: read pending: %w", err)
	}
	now := f.clock()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), jobExtension) {
			continue
		}
		if err := contextError(ctx); err != nil {
			return nil, err
		}
		id := strings.TrimSuffix(entry.Name(), jobExtension)
		if validateID(id) != nil {
			continue
		}
		pending := f.pendingPath(id)
		job, err := readFileJob(pending)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}
		if job.AvailableAt.After(now) {
			continue
		}
		reserved := f.reservedPath(id)
		if err := os.Rename(pending, reserved); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("queue: reserve %s: %w", id, err)
		}
		job.ID = id
		job.Attempts++
		if err := writeFileJob(reserved, job); err != nil {
			_ = os.Rename(reserved, pending)
			return nil, err
		}
		return job, nil
	}
	return nil, ErrEmpty
}

// Delete removes a reserved job.
func (f *File) Delete(ctx context.Context, id string) error {
	if f == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}
	if err := os.Remove(f.reservedPath(id)); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrNotFound
		}
		return fmt.Errorf("queue: delete %s: %w", id, err)
	}
	return nil
}

// Release makes a reserved job pending again after delay.
func (f *File) Release(ctx context.Context, id string, delay time.Duration) error {
	if f == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}
	reserved := f.reservedPath(id)
	job, err := readFileJob(reserved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	job.ID = id
	job.AvailableAt = f.clock().Add(nonNegative(delay))
	// Güncellemeyi önce reserved dosyasına atomik yaz, sonra tek bir rename ile
	// pending'e taşı. Böylece pending ve reserved kopyaları aynı anda görünmez
	// ve başka bir worker araya girip yeni sahiplenmeyi silemez.
	if err := writeFileJob(reserved, job); err != nil {
		return err
	}
	if err := os.Rename(reserved, f.pendingPath(id)); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrNotFound
		}
		return fmt.Errorf("queue: release %s: %w", id, err)
	}
	return nil
}

// Size returns the number of pending and reserved jobs.
func (f *File) Size(ctx context.Context) (int, error) {
	if f == nil {
		return 0, ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	count := 0
	for _, directory := range []string{f.pendingDir(), f.reservedDir()} {
		entries, err := os.ReadDir(directory)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return 0, fmt.Errorf("queue: size: %w", err)
		}
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), jobExtension) {
				count++
			}
		}
	}
	return count, nil
}

// Clear removes every pending and reserved job.
func (f *File) Clear(ctx context.Context) error {
	if f == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	for _, directory := range []string{f.pendingDir(), f.reservedDir()} {
		entries, err := os.ReadDir(directory)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return fmt.Errorf("queue: clear: %w", err)
		}
		for _, entry := range entries {
			if err := os.RemoveAll(filepath.Join(directory, entry.Name())); err != nil {
				return fmt.Errorf("queue: clear %s: %w", entry.Name(), err)
			}
		}
	}
	return nil
}

func (f *File) pendingDir() string {
	return filepath.Join(f.dir, pendingDirName)
}

func (f *File) reservedDir() string {
	return filepath.Join(f.dir, reservedDirName)
}

func (f *File) pendingPath(id string) string {
	return filepath.Join(f.pendingDir(), id+jobExtension)
}

func (f *File) reservedPath(id string) string {
	return filepath.Join(f.reservedDir(), id+jobExtension)
}

func (f *File) clock() time.Time {
	if f == nil || f.now == nil {
		return time.Now()
	}
	return f.now()
}

func readFileJob(path string) (*Job, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("queue: read %s: %w", filepath.Base(path), err)
	}
	var job Job
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, fmt.Errorf("queue: decode %s: %w", filepath.Base(path), err)
	}
	return &job, nil
}

func writeFileJob(path string, job *Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("queue: encode job: %w", err)
	}
	directory := filepath.Dir(path)
	file, err := os.CreateTemp(directory, ".bracket-*.tmp")
	if err != nil {
		return fmt.Errorf("queue: create temp: %w", err)
	}
	temp := file.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(temp)
		}
	}()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("queue: write job: %w", err)
	}
	if err := file.Chmod(0o644); err != nil {
		_ = file.Close()
		return fmt.Errorf("queue: chmod job: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("queue: close job: %w", err)
	}
	if err := os.Rename(temp, path); err != nil {
		return fmt.Errorf("queue: publish job: %w", err)
	}
	cleanup = false
	return nil
}
