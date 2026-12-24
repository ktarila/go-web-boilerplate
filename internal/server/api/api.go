// Package api is the app's own JSON API, under /api/v1. A handler reads the
// request, calls a module and writes the answer; the rules are the module's.
package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

// Handlers is every handler.
type Handlers struct{ core.Base }

// Routes is every route. It calls nothing, so the OpenAPI document can be
// built from a zero Base.
func Routes(base core.Base) route.Table {
	h := &Handlers{base}
	var t route.Table
	for _, list := range []route.Table{
		h.appRoutes(),
		h.authRoutes(),
		h.userRoutes(),
		h.adminRoutes(),
		h.cmsRoutes(),
		h.notificationRoutes(),
		h.exportRoutes(),
		h.ticketRoutes(),
	} {
		t = append(t, list...)
	}
	return t
}

// Abilities are the operations, by operationId, the actor's roles let them
// call: what a page asks before it shows a link or a button.
func Abilities(base core.Base, actor domain.Actor) []string {
	out := []string{}
	for _, e := range Routes(base) {
		if e.Auth == route.AuthRequired && e.Doc.OperationID != "" && e.Allows(actor) {
			out = append(out, e.Doc.OperationID)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (h *Handlers) appRoutes() route.Table {
	return route.Table{
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/app",
			Auth:    route.AuthPublic,
			Handler: h.getApp,
			Doc: route.Doc{
				OperationID: "getApp",
				Summary:     "The app's name, version and contacts.",
				Response:    appJSON{},
			},
		},
	}
}

type appJSON struct {
	app.Public
	Version string `json:"version"`
}

func (h *Handlers) getApp(w http.ResponseWriter, r *http.Request) {
	p, err := h.App.Public(r.Context())
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	core.WriteJSON(w, http.StatusOK, appJSON{p, h.Version})
}

// answer writes what a module returned.
func (h *Handlers) answer(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	core.WriteJSON(w, http.StatusOK, v)
}

// done is answer for when there is nothing to say.
func (h *Handlers) done(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var pageParam = route.Param{Name: "page", Type: "integer", Description: "Counted from 1."}

// listParams is what a list can be asked for: which page, in what order (by any
// of columns), and the filters its Search S has.
func listParams[S any](columns ...string) []route.Param {
	var sorts []string
	for _, c := range columns {
		sorts = append(sorts, c, "-"+c)
	}
	out := []route.Param{
		pageParam,
		{
			Name: "size",
			Type: "integer",
			Description: fmt.Sprintf(
				"Rows on a page, from 1 to %d; %d if left out.",
				domain.MaxPageSize,
				domain.PageSize,
			),
		},
		{Name: "sort", Type: "string", Enum: sorts},
	}
	for _, f := range domain.FiltersOf[S]() {
		out = append(out, route.Param{Name: f.Name, Type: f.Type, Enum: f.Enum, Description: f.Doc})
	}
	return out
}

var searchParam = route.Param{Name: "search", Type: "string"}

// signedIn is a route for anyone with an account; what they may do there is a
// voter's to say.
func signedIn(method, path string, handler http.HandlerFunc, doc route.Doc) route.Endpoint {
	return route.Endpoint{
		Method:  method,
		Path:    "/api/v1" + path,
		Auth:    route.AuthRequired,
		Access:  route.AnyUser,
		Handler: handler,
		Doc:     doc,
	}
}

// mostOptions is how many choices a box that searches as you type is sent.
const mostOptions = 20

// FoundOptions is what such a box shows.
type FoundOptions struct {
	Options []domain.Choice `json:"options"`
	// Selected is the choice asked about by `value`, whether or not the search finds it.
	Selected *domain.Choice `json:"selected"`
}

var optionParams = []route.Param{
	searchParam,
	{Name: "value", Type: "string", Description: "The choice already made, to learn its name."},
}

// options answers with the choices that hold the words, and with the one
// already made. find is a module's own search, which says who may use it.
func (h *Handlers) options(
	w http.ResponseWriter,
	r *http.Request,
	find func(context.Context, domain.Actor, domain.Find) ([]domain.Choice, error),
) {
	q := r.URL.Query()
	out := FoundOptions{Options: []domain.Choice{}}
	found, err := find(r.Context(), core.Actor(r), domain.Find{
		Search: strings.TrimSpace(q.Get("search")),
		Limit:  mostOptions,
	})
	out.Options = append(out.Options, found...)
	if value := q.Get("value"); err == nil && value != "" {
		var picked []domain.Choice
		if picked, err = find(r.Context(), core.Actor(r), domain.Find{Picked: value, Limit: 1}); len(picked) > 0 {
			out.Selected = &picked[0]
		}
	}
	h.answer(w, r, out, err)
}
