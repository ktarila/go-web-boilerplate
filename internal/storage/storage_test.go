package storage

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// The real store, against the SeaweedFS of make up (make test-db says where),
// and the one the other tests use. Both must behave alike.
func TestStore(t *testing.T) {
	t.Run("memory", func(t *testing.T) { try(t, NewMemory()) })
	t.Run("s3", func(t *testing.T) {
		endpoint := os.Getenv("APP_TEST_S3_ENDPOINT")
		if endpoint == "" {
			t.Skip("needs SeaweedFS; run: make test-db")
		}
		s, err := New(config.S3{
			Endpoint:  endpoint,
			Region:    "us-east-1",
			Bucket:    "app",
			AccessKey: "appaccess",
			SecretKey: "appsecret",
		})
		if err != nil {
			t.Fatal(err)
		}
		try(t, s)
	})
}

func try(t *testing.T, s Store) {
	ctx, prefix := t.Context(), "test/"+domain.NewID()+"/"
	key := prefix + "a.txt"
	if _, err := s.Get(ctx, key); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a file that is not there: %v", err)
	}
	if err := s.Put(ctx, key, "text/plain", strings.NewReader("hello"), 5); err != nil {
		t.Fatal(err)
	}
	r, err := s.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	r.Close()
	if string(b) != "hello" || err != nil {
		t.Errorf("read %q, %v", b, err)
	}
	var seen []Object
	if err := s.List(ctx, prefix, func(o Object) error { seen = append(seen, o); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || seen[0].Key != key || seen[0].Size != 5 {
		t.Errorf("listed %+v", seen)
	}
	for range 2 { // the second finds nothing to delete
		if err := s.Delete(ctx, key); err != nil {
			t.Error(err)
		}
	}
	if _, err := s.Get(ctx, key); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("after deleting: %v", err)
	}
}
