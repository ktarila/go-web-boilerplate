package config

import (
	"strings"
	"testing"
)

var complete = map[string]string{
	"APP_ENV":           "prod",
	"APP_BASE_URL":      "https://app.example/",
	"APP_DATABASE_URL":  "postgres://u:hunter2@db/app?options=-c%20statement_timeout%3D10s",
	"APP_S3_ENDPOINT":   "s3.example",
	"APP_S3_BUCKET":     "b",
	"APP_S3_ACCESS_KEY": "k",
	"APP_S3_SECRET_KEY": "s",
	"APP_SMTP_HOST":     "smtp.example",
	"APP_SMTP_FROM":     "a@example",
	"APP_SECRET":        "0123456789012345678901234567890123456789",
}

func load(t *testing.T, change map[string]string) (*Config, error) {
	t.Helper()
	t.Chdir(t.TempDir()) // away from the developer's own .env
	for k, v := range complete {
		t.Setenv(k, v)
	}
	for k, v := range change {
		t.Setenv(k, v)
	}
	return Load()
}

func TestACompleteConfigurationLoads(t *testing.T) {
	c, err := load(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.SendTelemetry {
		t.Error("logs and metrics are sent to nowhere")
	}
	if !c.IsProd() || c.BaseURL != "https://app.example" || !c.S3.UseSSL {
		t.Errorf("%+v", c)
	}
}

func TestAnUnusableConfigurationIsRefused(t *testing.T) {
	for want, change := range map[string]map[string]string{
		"APP_ENV must be":           {"APP_ENV": ""}, // never assumed to be development
		"must start with https://":  {"APP_BASE_URL": "http://app.example"},
		"statement_timeout":         {"APP_DATABASE_URL": "postgres://u:hunter2@db/app"},
		"APP_SMTP_HOST is req":      {"APP_SMTP_HOST": ""},
		"APP_SECRET must be":        {"APP_SECRET": DevSecret}, // the one in .env.example
		"APP_TIMEZONE must be":      {"APP_TIMEZONE": "Mars/Olympus"},
		"must be a number":          {"APP_SMTP_PORT": "five"},
		"DATABASE_URL is not valid": {"APP_DATABASE_URL": "postgres://u:hunter2@db:port/app"},
	} {
		want = strings.Replace(want, "is not valid", "is not a valid", 1)
		_, err := load(t, change)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
		if err != nil && strings.Contains(err.Error(), "hunter2") {
			t.Errorf("the error shows the password: %v", err)
		}
	}
}

func TestTracesMayGoElsewhere(t *testing.T) {
	const all, traces = "OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"
	for _, c := range []struct {
		change       map[string]string
		logs, traces bool
	}{
		{nil, false, false},
		{map[string]string{all: "https://otlp.example/otlp"}, true, true},
		{map[string]string{traces: "http://127.0.0.1:4318/v1/traces"}, false, true},
		{
			map[string]string{
				all:                    "https://otlp.example/otlp",
				"OTEL_TRACES_EXPORTER": "none",
			},
			true,
			false,
		},
	} {
		t.Run("", func(t *testing.T) {
			got, err := load(t, c.change)
			if err != nil || got.SendTelemetry != c.logs || got.SendTraces != c.traces {
				t.Errorf("%v: %+v, %v", c.change, got, err)
			}
		})
	}
	if _, err := load(t, map[string]string{traces: "jaeger:4318"}); err == nil {
		t.Error("accepted an address with no http://")
	}
}

func TestLogsAndMetricsAreSentOnlyToAnAddress(t *testing.T) {
	const name = "OTEL_EXPORTER_OTLP_ENDPOINT"
	c, err := load(t, map[string]string{name: "https://otlp.example/otlp"})
	if err != nil || !c.SendTelemetry {
		t.Errorf("not sent: %v", err)
	}
	if _, err := load(t, map[string]string{name: "otlp.example"}); err == nil {
		t.Error("accepted an address with no https://")
	}
}
