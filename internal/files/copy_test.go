package files_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
)

func TestABackupOfTheFilesIsPutBack(t *testing.T) {
	a := apptest.New(t)
	ctx, dir := t.Context(), t.TempDir()
	f, err := a.Files.Upload(ctx, apptest.Admin, picture, "p.png", bytes.NewReader(png))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := a.Files.SaveTo(ctx, dir); err != nil || n != 1 {
		t.Fatalf("saved %d: %v", n, err)
	}

	key, since := "test_picture/"+f.ID, "test_picture/since"
	if err := a.Bucket.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if err := a.Bucket.Put(ctx, since, "image/png", bytes.NewReader(png), int64(len(png))); err != nil {
		t.Fatal(err)
	}
	if n, err := a.Files.AddFrom(ctx, dir); err != nil || n != 1 {
		t.Fatalf("added %d: %v", n, err)
	}

	r, back, _, err := a.Files.Open(ctx, picture, f.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(data, png) || back.ContentType != "image/png" {
		t.Errorf("came back as %d bytes of %s: %v", len(data), back.ContentType, err)
	}
	if r, err := a.Bucket.Get(ctx, since); err != nil {
		t.Errorf("a file saved since the backup was lost: %v", err)
	} else {
		r.Close()
	}
}
