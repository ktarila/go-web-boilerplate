// Package storage puts files in the S3 bucket and gets them back. It asks
// nobody's permission: only the module that owns a file may call it, after
// its voter has agreed.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// Store holds files by key.
type Store interface {
	// Put saves exactly size bytes of r.
	Put(ctx context.Context, key, contentType string, r io.Reader, size int64) error
	// Get opens a file, which the caller closes, or is domain.ErrNotFound.
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete removes a file. One that is not there is not an error.
	Delete(ctx context.Context, key string) error
	// List calls fn for each file whose key starts with prefix, until fn fails.
	List(ctx context.Context, prefix string, fn func(Object) error) error
}

// Object is a stored file.
type Object struct {
	Key     string
	Size    int64
	SavedAt time.Time
}

type s3 struct {
	client *minio.Client
	bucket string
}

// New is the store in cfg. It does not connect until it is used; doctor
// checks that it can.
func New(cfg config.S3) (Store, error) {
	// Its own way to send requests, and not the one of net/http, so its calls are made steps here.
	sender, err := minio.DefaultTransport(cfg.UseSSL)
	if err != nil {
		return nil, fmt.Errorf("file storage: %w", err)
	}
	c, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,

		Transport: tracing.Outgoing(sender),
	})
	if err != nil {
		return nil, fmt.Errorf("file storage: %w", err)
	}
	return &s3{c, cfg.Bucket}, nil
}

func (s *s3) Put(ctx context.Context, key, contentType string, r io.Reader, size int64) error {
	if _, err := s.client.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	}); err != nil {
		return fmt.Errorf("store %s: %w", key, err)
	}
	return nil
}

func (s *s3) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", key, err)
	}
	// GetObject asks the server nothing, so a missing file shows only here.
	if _, err := obj.Stat(); err != nil {
		obj.Close()
		var resp minio.ErrorResponse
		if errors.As(err, &resp) && resp.Code == "NoSuchKey" {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("open %s: %w", key, err)
	}
	return obj, nil
}

func (s *s3) Delete(ctx context.Context, key string) error {
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete %s: %w", key, err)
	}
	return nil
}

func (s *s3) List(ctx context.Context, prefix string, fn func(Object) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // stops the listing if fn fails
	for o := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}) {
		if o.Err != nil {
			return fmt.Errorf("list %s: %w", prefix, o.Err)
		}
		if err := fn(Object{o.Key, o.Size, o.LastModified}); err != nil {
			return err
		}
	}
	return nil
}
