package tracing_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// pictures is a service's client as anyone would write it: it knows nothing of traces.
type pictures struct{ url string }

func (p pictures) Find(ctx context.Context, who string) (int, error) { return p.get(ctx, "/"+who) }

func (p pictures) get(ctx context.Context, path string) (int, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url+path, nil)
	if err != nil {
		return 0, err
	}
	resp, err := (&http.Client{}).Do(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	return resp.StatusCode, err
}

func TestARequestToAnotherServiceIsAStepByItself(t *testing.T) {
	steps := record(t)
	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/broken" {
				w.WriteHeader(http.StatusBadGateway)
			}
			_, _ = w.Write([]byte("a picture"))
		}),
	)
	ours := pictures{srv.URL}

	if _, err := ours.Find(t.Context(), "aisha"); err != nil || len(steps.GetSpans()) != 0 {
		t.Fatalf("outside a trace: %v, %d steps", err, len(steps.GetSpans()))
	}

	ctx, done := tracing.Request(t.Context(), "GET", "/people", "1")
	for _, who := range []string{"aisha", "broken"} {
		if _, err := ours.Find(ctx, who); err != nil {
			t.Fatal(err)
		}
	}
	srv.Close()
	if _, err := ours.Find(ctx, "nobody-answers"); err == nil {
		t.Error("a service that is gone answered")
	}
	done(200)

	spans := steps.GetSpans()
	if len(spans) != 4 {
		t.Fatalf("%d steps, for three calls and the request", len(spans))
	}
	for i, want := range []struct{ status, failed string }{
		{"200", ""},
		{"502", "502"},
		{"", "*net.OpError"},
	} {
		got := values(spans[i])
		if !strings.Contains(got["code.stacktrace"], "tracing_test.pictures.Find\n") ||
			got["http.request.method"] != "GET" ||
			got["server.address"] != "127.0.0.1" ||
			!strings.HasSuffix(got["code.file.path"], "outgoing_test.go") ||
			got["http.response.status_code"] != want.status || got["error.type"] != want.failed {
			t.Errorf("%s: %v", spans[i].Name, got)
		}
		for name, value := range got {
			if strings.Contains(value, "aisha") {
				t.Errorf("%s has the address: %s", name, value)
			}
		}
	}
}
