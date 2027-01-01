package files

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/storage"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Upload keeps a file of that kind, unattached. Its type is read from its
// contents, never its name. Whoever may upload is the caller's question.
func (f *Files) Upload(
	ctx context.Context,
	actor domain.Actor,
	kind Kind,
	name string,
	r io.Reader,
) (File, error) {
	data, err := io.ReadAll(io.LimitReader(r, kind.MaxBytes+1))
	if err != nil {
		return File{}, fmt.Errorf("read the upload: %w", err)
	}
	switch {
	case int64(len(data)) > kind.MaxBytes:
		return File{}, domain.FieldErrors{
			"file": fmt.Sprintf("The %s must be at most %d MB.", kind.What, kind.MaxBytes/MB),
		}
	case len(data) == 0:
		return File{}, domain.FieldErrors{"file": fmt.Sprintf("The %s is empty.", kind.What)}
	}
	contentType, ok := sniff(data, kind.Accept)
	if !ok {
		return File{}, domain.FieldErrors{
			"file": fmt.Sprintf("The %s must be %s.", kind.What, kind.Accept.words()),
		}
	}
	row := store.File{
		ID:          domain.NewID(),
		Kind:        kind.Name,
		Name:        cleanName(name, kind.What),
		ContentType: contentType,
		Size:        int64(len(data)),
	}
	// The bytes first: a row whose bytes are missing would be a broken file,
	// while bytes without a row are only swept away.
	if err := f.store.Put(ctx, key(kind.Name, row.ID), contentType, bytes.NewReader(data), row.Size); err != nil {
		return File{}, err
	}
	var by *string
	if actor.UserID != "" {
		by = &actor.UserID
	}
	err = f.db.InTx(ctx, actor, func(q *store.Queries) error {
		return q.InsertFile(ctx, store.InsertFileParams{
			ID:          row.ID,
			Kind:        row.Kind,
			Name:        row.Name,
			ContentType: row.ContentType,
			Size:        row.Size,
			UploadedBy:  by,
		})
	})
	if err != nil {
		return File{}, err
	}
	row.CreatedAt = time.Now()
	return present(row), nil
}

// Open reads a file of that kind, and says to whom it is attached ("" for
// nobody yet). The caller has already decided that the person may see it.
func (f *Files) Open(
	ctx context.Context,
	kind Kind,
	id string,
) (io.ReadCloser, File, string, error) {
	var row store.File
	err := f.db.Read(ctx, func(q *store.Queries) (err error) {
		row, err = q.GetFile(ctx, id)
		return err
	})
	if err == nil && row.Kind != kind.Name {
		err = domain.ErrNotFound
	}
	if err != nil {
		return nil, File{}, "", err
	}
	r, err := f.store.Get(ctx, key(row.Kind, row.ID))
	if err != nil {
		return nil, File{}, "", err
	}
	owner := ""
	if row.OwnerID != nil {
		owner = *row.OwnerID
	}
	return r, present(row), owner, nil
}

// Sweep removes uploads never attached, and bytes whose row has gone. It
// reports how many files' bytes it removed.
func (f *Files) Sweep(ctx context.Context, actor domain.Actor) (removed int, err error) {
	// Their bytes, a day old too, then go with the rest below.
	err = f.db.InTx(ctx, actor, func(q *store.Queries) error {
		_, err := q.DeleteAbandonedFiles(ctx, time.Now().Add(-Abandoned))
		return err
	})
	if err != nil {
		return 0, err
	}
	// Then whatever in the bucket has no row, a day after it was saved.
	var old []storage.Object
	err = f.store.List(ctx, "", func(o storage.Object) error {
		if time.Since(o.SavedAt) > Abandoned {
			old = append(old, o)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for len(old) > 0 {
		batch := old[:min(len(old), 500)]
		old = old[len(batch):]
		ids := make([]string, 0, len(batch))
		for _, o := range batch {
			if _, id, ok := strings.Cut(o.Key, "/"); ok && domain.IsID(id) {
				ids = append(ids, id)
			}
		}
		var known []string
		err := f.db.Read(ctx, func(q *store.Queries) (err error) {
			// In a loop: each turn asks for 500 files at once.
			known, err = q.KnownFiles(ctx, ids)
			return err
		})
		if err != nil {
			return removed, err
		}
		keep := map[string]bool{}
		for _, id := range known {
			keep[id] = true
		}
		for _, o := range batch {
			_, id, _ := strings.Cut(o.Key, "/")
			if keep[id] {
				continue
			}
			if err := f.store.Delete(ctx, o.Key); err != nil {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}

// Check saves, reads back and removes a small file, to show the bucket works.
func (f *Files) Check(ctx context.Context) error {
	k := "check/" + domain.NewID()
	if err := f.store.Put(ctx, k, "text/plain", strings.NewReader("ok"), 2); err != nil {
		return err
	}
	r, err := f.store.Get(ctx, k)
	if err != nil {
		return err
	}
	b, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		return err
	}
	if string(b) != "ok" {
		return errors.New("the file read back was not the one saved")
	}
	return f.store.Delete(ctx, k)
}
