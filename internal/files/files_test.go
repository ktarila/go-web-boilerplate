package files_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/storage"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

var (
	picture = files.Kind{
		Name:     "test_picture",
		What:     "picture",
		Accept:   files.Images,
		MaxBytes: files.MB,
	}
	report = files.Kind{Name: "test_report", What: "report", Accept: files.PDF, MaxBytes: files.MB}
	png    = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
)

func TestOnlyWhatAKindAllowsIsKept(t *testing.T) {
	a := apptest.New(t)
	ctx, actor := t.Context(), apptest.Admin
	for _, c := range []struct {
		name string
		kind files.Kind
		data []byte
		ok   bool
	}{
		{"photo.png", picture, png, true},
		{"report.pdf", report, []byte("%PDF-1.7 ..."), true},
		{"photo.png", report, png, false},
		{
			"logo.svg",
			picture,
			[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
			false,
		},
		{"notes.png", picture, []byte("only words, named as a picture"), false},
		{"empty.png", picture, nil, false},
		{"huge.png", picture, append(bytes.Clone(png), make([]byte, files.MB)...), false},
	} {
		f, err := a.Files.Upload(ctx, actor, c.kind, c.name, bytes.NewReader(c.data))
		var wrong domain.FieldErrors
		if c.ok && err != nil || !c.ok && !errors.As(err, &wrong) {
			t.Errorf("%s as a %s: %+v, %v", c.name, c.kind.What, f, err)
		}
	}
	if n := apptest.One[int](a, `SELECT count(*) FROM files`); n != 2 {
		t.Errorf("%d kept", n)
	}
}

func TestAnUploadIsAttachedOnceByItsUploaderToWhatItWasFor(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	a.User("aisha@example.com")
	a.User("musa@example.com")
	_, aisha := a.SignIn("aisha@example.com")
	_, musa := a.SignIn("musa@example.com")
	f, err := a.Files.Upload(
		ctx,
		aisha,
		picture,
		`C:\Users\aisha\"site" photo.png`,
		bytes.NewReader(png),
	)
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "site photo.png" || f.ContentType != "image/png" {
		t.Errorf("kept as %+v", f)
	}
	owner := domain.NewID()
	attach := func(actor domain.Actor, kind files.Kind) error {
		return a.DB.InTx(ctx, actor, func(q *store.Queries) error {
			return files.Attach(ctx, q, actor, kind, f.ID, owner)
		})
	}
	for name, err := range map[string]error{
		"by someone else": attach(musa, picture),
		"as another kind": attach(aisha, report),
	} {
		if !errors.Is(err, files.ErrNotYours) {
			t.Errorf("attached %s: %v", name, err)
		}
	}
	if err := attach(aisha, picture); err != nil {
		t.Fatal(err)
	}
	if err := attach(aisha, picture); !errors.Is(err, files.ErrNotYours) {
		t.Errorf("attached twice: %v", err)
	}

	r, got, by, err := a.Files.Open(ctx, picture, f.ID)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r)
	r.Close()
	if !bytes.Equal(b, png) || got.ID != f.ID || by != owner {
		t.Errorf("opened %+v, owned by %s", got, by)
	}
	if _, _, _, err := a.Files.Open(ctx, report, f.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("opened as another kind: %v", err)
	}
}

func TestTheSweepRemovesOnlyWhatNothingUses(t *testing.T) {
	a := apptest.New(t)
	ctx, actor := t.Context(), apptest.Admin
	upload := func() files.File {
		f, err := a.Files.Upload(ctx, actor, picture, "p.png", bytes.NewReader(png))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	age := func(f files.File) {
		a.SQL(`UPDATE files SET created_at = now() - interval '2 days' WHERE id = $1`, f.ID)
		a.Bucket.Age("test_picture/"+f.ID, 48*time.Hour)
	}
	used, removed, abandoned, fresh := upload(), upload(), upload(), upload()
	err := a.DB.InTx(ctx, actor, func(q *store.Queries) error {
		if err := files.Attach(ctx, q, actor, picture, used.ID, domain.NewID()); err != nil {
			return err
		}
		if err := files.Attach(ctx, q, actor, picture, removed.ID, domain.NewID()); err != nil {
			return err
		}
		return files.Remove(ctx, q, removed.ID)
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []files.File{used, removed, abandoned} {
		age(f)
	}
	stray := "test_picture/" + domain.NewID()
	_ = a.Bucket.Put(ctx, stray, "image/png", bytes.NewReader(png), int64(len(png)))
	a.Bucket.Age(stray, 48*time.Hour)

	n, err := a.Files.Sweep(ctx, actor)
	if err != nil || n != 3 {
		t.Errorf("removed %d: %v", n, err)
	}
	for _, f := range []files.File{used, fresh} {
		if _, _, _, err := a.Files.Open(ctx, picture, f.ID); err != nil {
			t.Errorf("lost %s: %v", f.ID, err)
		}
	}
	if _, _, _, err := a.Files.Open(ctx, picture, abandoned.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("an abandoned upload is still there: %v", err)
	}
	var left []string
	_ = a.Bucket.List(ctx, "", func(o storage.Object) error {
		left = append(left, strings.TrimPrefix(o.Key, "test_picture/"))
		return nil
	})
	if len(left) != 2 {
		t.Errorf("left in the bucket: %v", left)
	}
}
