package storage

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
)

// Statter is implemented by disks that can stat files.
type Statter interface {
	Stat(ctx context.Context, name string) (fs.FileInfo, error)
}

// Seeker is implemented by disks that can open seekable files. It pairs with
// http.Context.SendContent to serve range requests (for example video).
type Seeker interface {
	OpenSeeker(ctx context.Context, name string) (io.ReadSeekCloser, error)
}

// Stat returns metadata for name.
func (l *Local) Stat(ctx context.Context, name string) (fs.FileInfo, error) {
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
	info, err := l.root.Stat(filepath.FromSlash(clean))
	if err != nil {
		return nil, fmt.Errorf("storage: stat %q: %w", clean, err)
	}
	return info, nil
}

// OpenSeeker opens name for reading with seek support. Çağıran dosyayı
// kapatmalıdır.
func (l *Local) OpenSeeker(ctx context.Context, name string) (io.ReadSeekCloser, error) {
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
		return nil, fmt.Errorf("storage: open seeker %q: %w", clean, err)
	}
	return file, nil
}

var _ Statter = (*Local)(nil)
var _ Seeker = (*Local)(nil)
