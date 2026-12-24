package api

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/ktarila/go-web-boilerplate/internal/exports"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

// Spreadsheets of lists. Which list a person may export is the module's to say.
func (h *Handlers) exportRoutes() route.Table {
	const post, get = http.MethodPost, http.MethodGet
	return route.Table{
		signedIn(post, "/exports", h.askExport, route.Doc{
			OperationID: "askExport",
			Request:     exports.Request{},
			Response:    exports.Export{},
			Status:      http.StatusAccepted,
			Summary:     "Ask for a spreadsheet of a list as it is filtered. It is made in the background; the page hears when it is ready.",
		}),
		signedIn(get, "/exports", h.myExports, route.Doc{
			OperationID: "listMyExports",
			Response:    []exports.Export{},
			Query: []route.Param{
				{Name: "kind", Type: "string", Description: "The list, such as tickets."},
			},
			Summary: "Your latest spreadsheets of a list, and how each is getting on.",
		}),
		signedIn(get, "/exports/{id}/file", h.getExportFile, route.Doc{
			OperationID: "getExportFile",
			Produces:    []string{files.SheetType},
			Summary:     "A finished spreadsheet, while its link works.",
		}),
	}
}

func (h *Handlers) askExport(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[exports.Request](w, r); ok {
		x, err := h.App.Exports.Ask(r.Context(), core.Actor(r), in)
		h.answer(w, r, x, err)
	}
}

func (h *Handlers) myExports(w http.ResponseWriter, r *http.Request) {
	list, err := h.App.Exports.Mine(r.Context(), core.Actor(r), r.URL.Query().Get("kind"))
	h.answer(w, r, list, err)
}

func (h *Handlers) getExportFile(w http.ResponseWriter, r *http.Request) {
	body, f, err := h.App.Exports.Open(r.Context(), core.Actor(r), r.PathValue("id"))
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
