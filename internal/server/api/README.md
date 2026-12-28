# server/api

*In Symfony: Controllers.*

This package contains the routes of the JSON API and their handlers, with one file per subject.

A handler reads the request, calls a module, and writes the response. Business rules belong in the module, so that they
also apply to commands and jobs.

```go
func (h *Handlers) createPage(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[cms.NewPage](w, r); ok {
		p, err := h.App.CMS.Create(r.Context(), core.Actor(r), in)
		h.answer(w, r, p, err)
	}
}
```

**To add a route:** add an entry to the `…Routes()` table in the file, write its handler, and run `make openapi`, which
generates the React types. The table of a new file has to be added to `Routes` in `api.go`. `Access` is a list of roles, and
administrators have all of them. `route.AnyUser` allows any signed-in user, and `route.AuthPublic` makes a route public.
