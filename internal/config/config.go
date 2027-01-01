// Package config reads the app's configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Config is everything the app needs to be told. Values an admin may change
// while it runs are settings (internal/settings), not configuration.
type Config struct {
	Env         string // dev or prod
	Addr        string
	BaseURL     string // no trailing slash
	DatabaseURL string
	S3          S3
	SMTP        SMTP
	Secret      string // signs access tokens
	Zone        *time.Location
	// SendTelemetry is whether OTEL_EXPORTER_OTLP_ENDPOINT says where to send logs and
	// metrics. The library that sends them reads the OTEL_ variables itself.
	SendTelemetry bool
	// SendTraces is whether that, or OTEL_EXPORTER_OTLP_TRACES_ENDPOINT, says where to send
	// traces.
	SendTraces bool
}

// DevSecret is the secret in .env.example, which everyone can read.
const DevSecret = "development-only-not-a-secret-development-only"

// S3 is the file store: SeaweedFS in development, an S3 bucket in production.
type S3 struct {
	Endpoint  string // host:port, no scheme
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

// SMTP is the outgoing mail server: mailpit in development, SES in production.
type SMTP struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

func checkOTLP(name, address string) error {
	if address == "" || strings.HasPrefix(address, "https://") ||
		strings.HasPrefix(address, "http://") {
		return nil
	}
	return errors.New(name + " must start with https:// or http://")
}

// IsProd reports whether this is the live system.
func (c *Config) IsProd() bool { return c.Env == "prod" }

// Load reads the environment, and a .env file if there is one. It reports
// every problem at once.
func Load() (*Config, error) {
	if path := FindDotEnv(); path != "" {
		if err := LoadDotEnv(path); err != nil {
			return nil, fmt.Errorf("reading %s: %w", path, err)
		}
	}

	var problems []error
	check := func(err error) {
		if err != nil {
			problems = append(problems, err)
		}
	}
	useSSL, err := envBool("APP_S3_USE_SSL", true)
	check(err)
	smtpPort, err := envInt("APP_SMTP_PORT", 587)
	check(err)

	zone, err := time.LoadLocation(env("APP_TIMEZONE", "UTC"))
	if err != nil {
		check(errors.New("APP_TIMEZONE must be a name such as Europe/London"))
	}

	otlp := env("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	check(checkOTLP("OTEL_EXPORTER_OTLP_ENDPOINT", otlp))
	traces := env("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", otlp)
	check(checkOTLP("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", traces))

	c := &Config{
		Env:         env("APP_ENV", ""),
		Addr:        env("APP_ADDR", ":8090"),
		BaseURL:     strings.TrimRight(env("APP_BASE_URL", ""), "/"),
		DatabaseURL: env("APP_DATABASE_URL", ""),
		S3: S3{
			Endpoint:  env("APP_S3_ENDPOINT", ""),
			Region:    env("APP_S3_REGION", "us-east-1"),
			Bucket:    env("APP_S3_BUCKET", ""),
			AccessKey: env("APP_S3_ACCESS_KEY", ""),
			SecretKey: env("APP_S3_SECRET_KEY", ""),
			UseSSL:    useSSL,
		},
		SMTP: SMTP{
			Host: env("APP_SMTP_HOST", ""),
			Port: smtpPort,
			User: env("APP_SMTP_USER", ""),
			Pass: env("APP_SMTP_PASS", ""),
			From: env("APP_SMTP_FROM", ""),
		},
		Secret:        env("APP_SECRET", ""),
		Zone:          zone,
		SendTelemetry: otlp != "",
		SendTraces:    traces != "" && env("OTEL_TRACES_EXPORTER", "otlp") != "none",
	}

	for name, value := range map[string]string{
		"APP_BASE_URL":      c.BaseURL,
		"APP_S3_ENDPOINT":   c.S3.Endpoint,
		"APP_S3_BUCKET":     c.S3.Bucket,
		"APP_S3_ACCESS_KEY": c.S3.AccessKey,
		"APP_S3_SECRET_KEY": c.S3.SecretKey,
		"APP_SMTP_HOST":     c.SMTP.Host,
		"APP_SMTP_FROM":     c.SMTP.From,
	} {
		if value == "" {
			check(fmt.Errorf("%s is required", name))
		}
	}
	if c.Env != "dev" && c.Env != "prod" {
		check(fmt.Errorf("APP_ENV must be dev or prod, got %q", c.Env))
	}
	if c.IsProd() && c.BaseURL != "" && !strings.HasPrefix(c.BaseURL, "https://") {
		check(fmt.Errorf("APP_BASE_URL must start with https:// in production, got %q", c.BaseURL))
	}
	check(CheckDatabaseURL("APP_DATABASE_URL", c.DatabaseURL))
	if len(c.Secret) < 32 || (c.IsProd() && c.Secret == DevSecret) {
		check(
			errors.New(
				"APP_SECRET must be at least 32 random characters of your own; make one with: openssl rand -base64 48",
			),
		)
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf(
			"the configuration is not usable (see .env.example):\n%w",
			errors.Join(problems...),
		)
	}
	domain.Zone = c.Zone
	return c, nil
}

// CheckDatabaseURL insists on a statement_timeout: without one, a single slow
// query can hold a connection, and eventually the whole app, forever.
func CheckDatabaseURL(name, raw string) error {
	if raw == "" {
		return fmt.Errorf("%s is required", name)
	}
	u, err := url.Parse(raw)
	if err != nil {
		// Not the parse error itself: it repeats the URL, password included.
		return fmt.Errorf("%s is not a valid URL", name)
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("%s must start with postgres://", name)
	}
	q := u.Query()
	if !strings.Contains(q.Get("options"), "statement_timeout=") && q.Get("statement_timeout") == "" {
		return fmt.Errorf(
			"%s must set a statement_timeout, e.g. ?options=-c%%20statement_timeout%%3D10s",
			name,
		)
	}
	return nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	raw := env(key, "")
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback, fmt.Errorf("%s must be true or false, got %q", key, raw)
	}
	return v, nil
}

func envInt(key string, fallback int) (int, error) {
	raw := env(key, "")
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback, fmt.Errorf("%s must be a number, got %q", key, raw)
	}
	return v, nil
}
