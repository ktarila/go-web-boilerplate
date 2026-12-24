package api

import (
	"io"
	"net/http"
	"strconv"

	"github.com/ktarila/go-web-boilerplate/internal/cms"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

var editors = []domain.Role{domain.RoleEditor}

// editor is a route for those who edit the website, admins among them.
func editor(method, path string, handler http.HandlerFunc, doc route.Doc) route.Endpoint {
	return route.Endpoint{
		Method:  method,
		Path:    "/api/v1/cms" + path,
		Auth:    route.AuthRequired,
		Access:  editors,
		Handler: handler,
		Doc:     doc,
	}
}

func (h *Handlers) cmsRoutes() route.Table {
	const post, get, put, del = http.MethodPost, http.MethodGet, http.MethodPut, http.MethodDelete
	return route.Table{
		editor(get, "/pages", h.listPages, route.Doc{
			OperationID: "listPages",
			Summary:     "Every page of the website, the home page first.",
			Response:    []cms.PageSummary{},
		}),
		editor(post, "/pages", h.createPage, route.Doc{
			OperationID: "createPage",
			Summary:     "Start a page, as a draft.",
			Request:     cms.NewPage{},
			Response:    cms.Page{},
		}),
		editor(get, "/pages/{id}", h.getPage, route.Doc{
			OperationID: "getPage",
			Summary:     "A page, with its draft.",
			Response:    cms.Page{},
		}),
		editor(put, "/pages/{id}", h.savePage, route.Doc{
			OperationID: "savePage",
			Summary:     "Replace a page's draft. The live page is unchanged until it is published.",
			Request:     cms.PageChanges{},
			Response:    cms.Page{},
		}),
		editor(post, "/pages/{id}/publish", h.publishPage, route.Doc{
			OperationID: "publishPage",
			Summary:     "Put a page's draft live.",
			Response:    cms.Page{},
		}),
		editor(post, "/pages/{id}/unpublish", h.unpublishPage, route.Doc{
			OperationID: "unpublishPage",
			Summary:     "Take a page off the website, keeping its draft.",
			Response:    cms.Page{},
		}),
		editor(post, "/pages/{id}/discard", h.discardPage, route.Doc{
			OperationID: "discardPage",
			Summary:     "Throw away a draft's changes, back to what is published.",
			Response:    cms.Page{},
		}),
		editor(del, "/pages/{id}", h.deletePage, route.Doc{
			OperationID: "deletePage",
			Summary:     "Delete a page.",
			Status:      http.StatusNoContent,
		}),
		editor(put, "/site", h.saveSite, route.Doc{
			OperationID: "saveSite",
			Summary:     "Replace the website's header and footer links. Live at once.",
			Request:     cms.Site{},
			Response:    cms.Site{},
		}),
		editor(post, "/pictures", h.uploadPicture, route.Doc{
			OperationID: "uploadPicture",
			Summary:     "Upload a picture for a page: PNG, JPEG, GIF or WebP, at most 5 MB.",
			Upload:      true,
			Response:    cms.UploadedPicture{},
		}),

		{
			Method:  get,
			Path:    "/api/v1/site",
			Auth:    route.AuthPublic,
			Handler: h.getSite,
			Doc: route.Doc{
				OperationID: "getSite",
				Summary:     "The website's header and footer links.",
				Response:    cms.Site{},
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/site/page",
			Auth:    route.AuthPublic,
			Handler: h.getLivePage,
			Doc: route.Doc{
				OperationID: "getLivePage",
				Summary:     "A published page.",
				Response:    cms.LivePage{},
				Query: []route.Param{
					{
						Name:        "slug",
						Type:        "string",
						Description: "Its address, without the /. Empty for the home page.",
					},
				},
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/site/pictures/{id}",
			Auth:    route.AuthPublic,
			Handler: h.getPicture,
			Doc: route.Doc{
				OperationID: "getPicture",
				Summary:     "A picture on the website.",
				Produces:    []string{"image/png", "image/jpeg", "image/gif", "image/webp"},
			},
		},
	}
}

func (h *Handlers) listPages(w http.ResponseWriter, r *http.Request) {
	list, err := h.App.CMS.Pages(r.Context(), core.Actor(r))
	h.answer(w, r, list, err)
}

func (h *Handlers) createPage(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[cms.NewPage](w, r); ok {
		p, err := h.App.CMS.Create(r.Context(), core.Actor(r), in)
		h.answer(w, r, p, err)
	}
}

func (h *Handlers) getPage(w http.ResponseWriter, r *http.Request) {
	p, err := h.App.CMS.Page(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, p, err)
}

func (h *Handlers) savePage(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[cms.PageChanges](w, r); ok {
		p, err := h.App.CMS.Save(r.Context(), core.Actor(r), r.PathValue("id"), in)
		h.answer(w, r, p, err)
	}
}

func (h *Handlers) publishPage(w http.ResponseWriter, r *http.Request) {
	p, err := h.App.CMS.Publish(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, p, err)
}

func (h *Handlers) unpublishPage(w http.ResponseWriter, r *http.Request) {
	p, err := h.App.CMS.Unpublish(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, p, err)
}

func (h *Handlers) discardPage(w http.ResponseWriter, r *http.Request) {
	p, err := h.App.CMS.Discard(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, p, err)
}

func (h *Handlers) deletePage(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.CMS.Delete(r.Context(), core.Actor(r), r.PathValue("id")))
}

func (h *Handlers) saveSite(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[cms.Site](w, r); ok {
		s, err := h.App.CMS.SaveSite(r.Context(), core.Actor(r), in)
		h.answer(w, r, s, err)
	}
}

func (h *Handlers) uploadPicture(w http.ResponseWriter, r *http.Request) {
	if name, body, ok := core.ReadFile(w, r, cms.Picture.MaxBytes); ok {
		u, err := h.App.CMS.Upload(r.Context(), core.Actor(r), name, body)
		h.answer(w, r, u, err)
	}
}

func (h *Handlers) getSite(w http.ResponseWriter, r *http.Request) {
	s, err := h.App.CMS.Site(r.Context())
	h.answer(w, r, s, err)
}

func (h *Handlers) getLivePage(w http.ResponseWriter, r *http.Request) {
	p, err := h.App.CMS.Published(r.Context(), r.URL.Query().Get("slug"))
	h.answer(w, r, p, err)
}

func (h *Handlers) getPicture(w http.ResponseWriter, r *http.Request) {
	body, f, err := h.App.CMS.OpenPicture(r.Context(), r.PathValue("id"))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	defer func() { _ = body.Close() }()
	w.Header().Set("Content-Type", f.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
	// A picture's address names it for good: a changed picture is a new upload.
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = io.Copy(w, body)
}
