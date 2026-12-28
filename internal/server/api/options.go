package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

// mostOptions is how many choices a box that searches as you type is sent.
const mostOptions = 20

// FoundOptions is what such a box shows.
type FoundOptions struct {
	Options []domain.Choice `json:"options"`
	// Selected is the choice asked about by `value`, whether or not the search finds it.
	Selected *domain.Choice `json:"selected"`
}

var optionParams = []route.Param{
	{Name: "search", Type: "string"},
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
