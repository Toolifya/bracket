package storage

import (
	"context"
	"io/fs"
)

// Disk stores files under a root directory. Yollar her zaman '/' ayırıcısıyla
// verilir ve kökün dışına çıkamaz.
type Disk interface {
	Get(ctx context.Context, name string) ([]byte, error)
	Put(ctx context.Context, name string, data []byte) error
	Delete(ctx context.Context, name string) error
	Exists(ctx context.Context, name string) (bool, error)
	List(ctx context.Context, prefix string) ([]string, error)
	Open(ctx context.Context, name string) (fs.File, error)
}

func contextError(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}
