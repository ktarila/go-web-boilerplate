package api

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/ktarila/go-web-boilerplate/internal/files"
)

// sendFile answers with a file that a module opened, to be downloaded.
func (h *Handlers) sendFile(
	w http.ResponseWriter,
	r *http.Request,
	body io.ReadCloser,
	f files.File,
	err error,
) {
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	defer func() { _ = body.Close() }()
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
	w.Header().Set(
		"Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}),
	)
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = io.Copy(w, body)
}
