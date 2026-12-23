package core

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestACallerWhoLeftIsNotAnError(t *testing.T) {
	var logged bytes.Buffer
	b := &Base{Logger: slog.New(slog.NewTextHandler(&logged, nil))}
	ctx, leave := context.WithCancel(context.Background())
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/auth/refresh", nil)

	// Cancelled by something of ours while the caller waits: still an error.
	w := httptest.NewRecorder()
	b.Fail(w, r, context.Canceled)
	if w.Code != http.StatusInternalServerError || !strings.Contains(logged.String(), "unhandled error") {
		t.Fatalf("with the caller waiting: %d %q", w.Code, logged.String())
	}

	logged.Reset()
	leave()
	w = httptest.NewRecorder()
	b.Fail(w, r, context.Canceled)
	if w.Code != statusClientGone || logged.Len() != 0 {
		t.Fatalf("after the caller left: %d %q", w.Code, logged.String())
	}
}
