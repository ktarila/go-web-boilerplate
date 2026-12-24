// Package doctor checks everything the app depends on.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/ktarila/go-web-boilerplate/db"
	"github.com/ktarila/go-web-boilerplate/internal/config"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
)

// Status of one check.
type Status string

const (
	OK     Status = "ok"
	Failed Status = "failed"
	// Off is an optional service this server is not set up for.
	Off Status = "not set up"
)

// Result of one check.
type Result struct {
	Name   string `json:"name"`
	Status Status `json:"status" enum:"ok,failed,not set up"`
	Detail string `json:"detail"`
}

// Check tries everything, even after a failure.
func Check(ctx context.Context, cfg *config.Config) []Result {
	checks := []struct {
		name string
		run  func(context.Context, *config.Config) (string, error)
	}{
		{"Database", database},
		{"Migrations", migrations},
		{"File storage", storage},
		{"Email", email},
	}
	var out []Result
	for _, c := range checks {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		detail, err := c.run(ctx, cfg)
		cancel()
		r := Result{Name: c.name, Status: OK, Detail: detail}
		switch {
		case errors.Is(err, errOff):
			r.Status = Off
		case err != nil:
			r.Status, r.Detail = Failed, err.Error()
		}
		out = append(out, r)
	}
	return out
}

// Healthy reports whether nothing failed.
func Healthy(results []Result) bool {
	for _, r := range results {
		if r.Status == Failed {
			return false
		}
	}
	return true
}

var errOff = errors.New("not set up") // for an optional service of your own

func database(ctx context.Context, cfg *config.Config) (string, error) {
	d, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return "", err
	}
	d.Close()
	return "connected", nil
}

func migrations(ctx context.Context, cfg *config.Config) (string, error) {
	all, err := db.Status(ctx, cfg.DatabaseURL)
	if err != nil {
		return "", err
	}
	pending := 0
	for _, m := range all {
		if m.AppliedAt == nil {
			pending++
		}
	}
	if pending > 0 {
		return "", fmt.Errorf("%d to apply; run: app db:migrate", pending)
	}
	return fmt.Sprintf("all %d applied", len(all)), nil
}

func storage(ctx context.Context, cfg *config.Config) (string, error) {
	c, err := minio.New(cfg.S3.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3.AccessKey, cfg.S3.SecretKey, ""),
		Secure: cfg.S3.UseSSL,
		Region: cfg.S3.Region,
	})
	if err != nil {
		return "", err
	}
	exists, err := c.BucketExists(ctx, cfg.S3.Bucket)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", fmt.Errorf("the bucket %q does not exist; locally, run: make up", cfg.S3.Bucket)
	}
	return fmt.Sprintf("bucket %q found", cfg.S3.Bucket), nil
}

// email says hello to the mail server. Nothing is sent, and the password is
// not tried; mail:test does both.
func email(ctx context.Context, cfg *config.Config) (string, error) {
	addr := net.JoinHostPort(cfg.SMTP.Host, strconv.Itoa(cfg.SMTP.Port))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return "", err
	}
	if t, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(t)
	}
	c, err := smtp.NewClient(conn, cfg.SMTP.Host)
	if err != nil {
		conn.Close()
		return "", err
	}
	defer c.Close()
	if err := c.Noop(); err != nil {
		return "", err
	}
	return addr + " answered", nil
}
