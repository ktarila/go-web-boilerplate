package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktarila/go-web-boilerplate/internal/config"
)

func TestACommandIsATrace(t *testing.T) {
	var path, body string
	collector := httptest.NewServer(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			path, body = r.URL.Path, string(b)
		}),
	)
	defer collector.Close()

	try := func(name string, send bool) (errs string) {
		t.Helper()
		var out strings.Builder
		path, body = "", ""
		a := &App{Err: &out, verbose: true, config: &config.Config{SendTraces: send}}
		c := &cobra.Command{Use: name, RunE: func(*cobra.Command, []string) error { return nil }}
		a.traced(c)
		c.SetArgs(nil)
		if err := c.ExecuteContext(t.Context()); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}

	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", collector.URL+"/v1/traces")
	try("user:list", true)
	if path != "/v1/traces" || !strings.Contains(body, "user:list") {
		t.Errorf("sent to %q", path)
	}
	for name, send := range map[string]bool{"user:list": false, "serve": true, "doctor": true} {
		if try(name, send); path != "" {
			t.Errorf("%s, with sending %v, was sent", name, send)
		}
	}

	// A Jaeger that is not running neither fails a command nor holds it up.
	collector.Close()
	began := time.Now()
	if errs := try("user:list", true); !strings.Contains(errs, "the trace was not sent") {
		t.Errorf("said %q", errs)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("took %s", took)
	}
}

func TestACommandPrintsItsSteps(t *testing.T) {
	code, out, errs := run(t, "prod", "", "user:list", "--trace", "--json")
	// The database leads nowhere, and the step that failed says so.
	if code != 1 || out != "" {
		t.Errorf("exit %d, said %q", code, out)
	}
	if !strings.Contains(errs, "user:list") || strings.Contains(errs, "hunter2") {
		t.Errorf("the steps are %q", errs)
	}
}
