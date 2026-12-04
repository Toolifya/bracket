package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Local is a Disk rooted at a directory. os.Root ile kök dışına çıkan yollar
// ve sembolik bağlantılar reddedilir.
type Local struct {
	dir  string
	root *os.Root
}

// NewLocal opens (and creates when missing) a directory-backed disk.
func NewLocal(dir string) (*Local, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w: root directory is empty", ErrInvalidPath)
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("storage: resolve root: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return nil, fmt.Errorf("storage: create root: %w", err)
	}
	root, err := os.OpenRoot(absolute)
	if err != nil {
		return nil, fmt.Errorf("storage: open root: %w", err)
	}
	return &Local{dir: absolute, root: root}, nil
}

// Close releases the root directory handle.
func (l *Local) Close() error {
	if l == nil || l.root == nil {
		return nil
	}
	return l.root.Close()
}

// Dir returns the absolute root directory.
func (l *Local) Dir() string {
	if l == nil {
		return ""
	}
	return l.dir
}

// FS exposes the read-only io/fs view of the disk.
func (l *Local) FS() fs.FS {
	if l == nil || l.root == nil {
		return nil
	}
	return l.root.FS()
}

// Get reads name.
func (l *Local) Get(ctx context.Context, name string) ([]byte, error) {
	if l == nil || l.root == nil {
		return nil, ErrNilDisk
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	clean, err := cleanPath(name, false)
	if err != nil {
		return nil, err
	}
	data, err := l.readFile(filepath.FromSlash(clean))
	if err != nil {
		return nil, fmt.Errorf("storage: get %q: %w", clean, err)
	}
	return data, nil
}

// Put writes data to name, creating parent directories.
func (l *Local) Put(ctx context.Context, name string, data []byte) error {
	if l == nil || l.root == nil {
		return ErrNilDisk
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	clean, err := cleanPath(name, false)
	if err != nil {
		return err
	}
	directory := path.Dir(clean)
	if directory != "." {
		if err := l.mkdirAll(directory); err != nil {
			return fmt.Errorf("storage: put %q: %w", clean, err)
		}
	}

	file, err := l.root.OpenFile(filepath.FromSlash(clean), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("storage: put %q: %w", clean, err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("storage: put %q: %w", clean, err)
	}
	if err := contextError(ctx); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("storage: put %q: %w", clean, err)
	}
	return nil
}

// Delete removes name. Missing files are not an error.
func (l *Local) Delete(ctx context.Context, name string) error {
	if l == nil || l.root == nil {
		return ErrNilDisk
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	clean, err := cleanPath(name, false)
	if err != nil {
		return err
	}
	if err := l.root.Remove(filepath.FromSlash(clean)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("storage: delete %q: %w", clean, err)
	}
	return nil
}

// Exists reports whether name exists.
func (l *Local) Exists(ctx context.Context, name string) (bool, error) {
	if l == nil || l.root == nil {
		return false, ErrNilDisk
	}
	if err := contextError(ctx); err != nil {
		return false, err
	}
	clean, err := cleanPath(name, false)
	if err != nil {
		return false, err
	}
	_, err = l.root.Stat(filepath.FromSlash(clean))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("storage: exists %q: %w", clean, err)
}

// List returns every file under prefix as sorted slash paths. Boş prefix bütün
// diski listeler; var olmayan prefix boş sonuç döndürür.
func (l *Local) List(ctx context.Context, prefix string) ([]string, error) {
	if l == nil || l.root == nil {
		return nil, ErrNilDisk
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	clean, err := cleanPath(prefix, true)
	if err != nil {
		return nil, err
	}
	if clean == "" {
		clean = "."
	}

	var names []string
	err = fs.WalkDir(l.root.FS(), clean, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := contextError(ctx); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		names = append(names, current)
		return nil
	})
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("storage: list %q: %w", clean, err)
	}
	sort.Strings(names)
	return names, nil
}

// Open opens name for reading. Çağıran dosyayı kapatmalıdır.
func (l *Local) Open(ctx context.Context, name string) (fs.File, error) {
	if l == nil || l.root == nil {
		return nil, ErrNilDisk
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	clean, err := cleanPath(name, false)
	if err != nil {
		return nil, err
	}
	file, err := l.root.Open(filepath.FromSlash(clean))
	if err != nil {
		return nil, fmt.Errorf("storage: open %q: %w", clean, err)
	}
	return file, nil
}

func (l *Local) readFile(name string) ([]byte, error) {
	file, err := l.root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

func (l *Local) mkdirAll(directory string) error {
	current := ""
	for _, segment := range strings.Split(directory, "/") {
		current = path.Join(current, segment)
		if err := l.root.Mkdir(filepath.FromSlash(current), 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	return nil
}

func cleanPath(name string, allowEmpty bool) (string, error) {
	if name == "" {
		if allowEmpty {
			return "", nil
		}
		return "", fmt.Errorf("%w: path is empty", ErrInvalidPath)
	}
	if strings.IndexRune(name, 0x5c) >= 0 || strings.IndexByte(name, 0) >= 0 {
		return "", fmt.Errorf("%w: %q contains an invalid character", ErrInvalidPath, name)
	}
	if path.IsAbs(name) {
		return "", fmt.Errorf("%w: %q must be relative", ErrInvalidPath, name)
	}
	for _, segment := range strings.Split(name, "/") {
		if segment == ".." {
			return "", fmt.Errorf("%w: %q contains '..'", ErrInvalidPath, name)
		}
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("%w: %q is empty or outside the root", ErrInvalidPath, name)
	}
	return clean, nil
}
