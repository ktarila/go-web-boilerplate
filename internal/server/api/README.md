# server/api

*In Symfony: Controllers.*

The routes of the JSON API and their handlers, one file per subject.

A handler reads the request, calls a module and writes the answer. If you find
yourself writing an `if` about the business here, it belongs in the module, where
commands and jobs meet it too.

```go
func (h *Handlers) openTicket(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[tickets.NewTicket](w, r); ok {
		t, err := h.App.Tickets.Open(r.Context(), core.Actor(r), in)
		h.answer(w, r, t, err)
	}
}
```

**To add a route:** a line in the file's `…Routes()` table and a handler, then
`make openapi`, which gives React its types. A new file's table goes in `Routes`
in `api.go`. Access is a list of roles; admins hold them all. For anyone signed
in, say `route.AnyUser`; for everyone, `route.AuthPublic`.
