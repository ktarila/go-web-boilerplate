package files

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/ktarila/go-web-boilerplate/internal/storage"
)

// SaveTo copies every file in the bucket into a folder, for a backup, and
// reports how many there were. A file is called there what it is in the bucket.
func (f *Files) SaveTo(ctx context.Context, dir string) (saved int, err error) {
	folder, err := os.OpenRoot(dir)
	if err != nil {
		return 0, err
	}
	defer folder.Close()
	err = f.store.List(ctx, "", func(o storage.Object) error {
		if err := f.save(ctx, folder, o.Key); err != nil {
			return fmt.Errorf("save %s: %w", o.Key, err)
		}
		saved++
		return nil
	})
	return saved, err
}

func (f *Files) save(ctx context.Context, folder *os.Root, key string) error {
	r, err := f.store.Get(ctx, key)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := folder.MkdirAll(path.Dir(key), 0o700); err != nil {
		return err
	}
	w, err := folder.OpenFile(key, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := w.ReadFrom(r); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}

// AddFrom puts what SaveTo made back in the bucket, and reports how many files
// that was. One with the same name is replaced, and any other is left alone.
func (f *Files) AddFrom(ctx context.Context, dir string) (added int, err error) {
	folder, err := os.OpenRoot(dir)
	if err != nil {
		return 0, err
	}
	defer folder.Close()
	err = fs.WalkDir(folder.FS(), ".", func(key string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		r, err := folder.Open(key)
		if err != nil {
			return err
		}
		defer r.Close()
		info, err := r.Stat()
		if err != nil {
			return err
		}
		// Its real type is in the database, which is where Open reads it from.
		if err := f.store.Put(ctx, key, "application/octet-stream", r, info.Size()); err != nil {
			return err
		}
		added++
		return nil
	})
	return added, err
}
