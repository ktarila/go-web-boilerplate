package api

import (
	"net/http"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

var admins = []domain.Role{domain.RoleAdmin}

// admin is a route only admins may call.
func admin(method, path string, handler http.HandlerFunc, doc route.Doc) route.Endpoint {
	return route.Endpoint{
		Method:  method,
		Path:    "/api/v1/admin" + path,
		Auth:    route.AuthRequired,
		Access:  admins,
		Handler: handler,
		Doc:     doc,
	}
}

func (h *Handlers) userRoutes() route.Table {
	const post, get, put = http.MethodPost, http.MethodGet, http.MethodPut
	return route.Table{
		admin(get, "/users", h.listUsers, route.Doc{
			OperationID: "listUsers",
			Summary:     "Users, by name.",
			Response:    domain.Page[users.User]{},
			Query:       listParams[users.Search]("name", "state", "signedIn"),
		}),
		admin(post, "/users", h.addUser, route.Doc{
			OperationID: "addUser",
			Summary:     "Give someone an account, and email them how to sign in.",
			Request:     users.Account{},
			Response:    users.User{},
		}),
		admin(get, "/users/{id}", h.getUser, route.Doc{
			OperationID: "getUser",
			Summary:     "A user.",
			Response:    users.User{},
		}),
		admin(put, "/users/{id}/roles", h.setRoles, route.Doc{
			OperationID: "setUserRoles",
			Summary:     "Replace a user's roles.",
			Request:     rolesJSON{},
			Response:    users.User{},
		}),
		admin(put, "/users/{id}/active", h.setActive, route.Doc{
			OperationID: "setUserActive",
			Summary:     "Let a user sign in, or stop them.",
			Request:     activeJSON{},
			Response:    users.User{},
		}),
		admin(post, "/users/{id}/password-link", h.sendPasswordLink, route.Doc{
			OperationID: "sendPasswordLink",
			Summary:     "Email a user a link to set their password.",
			Status:      http.StatusNoContent,
		}),
		admin(post, "/users/{id}/impersonate", h.impersonate, route.Doc{
			OperationID: "impersonate",
			Summary:     "Act as a user.",
			Response:    sessionJSON{},
		}),
		admin(get, "/impersonations", h.listImpersonations, route.Doc{
			OperationID: "listImpersonations",
			Summary:     "Each time an admin acted as someone else.",
			Response:    domain.Page[users.Impersonation]{},
			Query:       listParams[domain.Paging]("admin", "person", "started", "ended"),
		}),
	}
}

type rolesJSON struct {
	Roles []domain.Role `json:"roles"`
}

type activeJSON struct {
	Active bool `json:"active"`
}

func (h *Handlers) listUsers(w http.ResponseWriter, r *http.Request) {
	page, err := h.App.Users.List(r.Context(), core.Actor(r), core.Query[users.Search](r))
	h.answer(w, r, page, err)
}

func (h *Handlers) getUser(w http.ResponseWriter, r *http.Request) {
	u, err := h.App.Users.Get(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, u, err)
}

func (h *Handlers) addUser(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[users.Account](w, r)
	if !ok {
		return
	}
	id, err := h.App.Users.Add(r.Context(), core.Actor(r), in)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	u, err := h.App.Users.Get(r.Context(), core.Actor(r), id)
	h.answer(w, r, u, err)
}

func (h *Handlers) setRoles(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[rolesJSON](w, r)
	if !ok {
		return
	}
	u, err := h.App.Users.SetRoles(r.Context(), core.Actor(r), r.PathValue("id"), in.Roles)
	h.answer(w, r, u, err)
}

func (h *Handlers) setActive(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[activeJSON](w, r)
	if !ok {
		return
	}
	u, err := h.App.Users.SetActive(r.Context(), core.Actor(r), r.PathValue("id"), in.Active)
	h.answer(w, r, u, err)
}

func (h *Handlers) sendPasswordLink(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Users.SendPasswordLink(r.Context(), core.Actor(r), r.PathValue("id")))
}

func (h *Handlers) impersonate(w http.ResponseWriter, r *http.Request) {
	g, err := h.App.Users.Impersonate(r.Context(), core.Actor(r), r.PathValue("id"))
	h.session(w, r, g, err)
}

func (h *Handlers) listImpersonations(w http.ResponseWriter, r *http.Request) {
	page, err := h.App.Users.Impersonations(
		r.Context(),
		core.Actor(r),
		core.Query[domain.Paging](r),
	)
	h.answer(w, r, page, err)
}
