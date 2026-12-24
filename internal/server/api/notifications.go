package api

import (
	"net/http"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

func (h *Handlers) notificationRoutes() route.Table {
	const get, post = http.MethodGet, http.MethodPost
	required := route.AuthRequired
	return route.Table{
		{
			Method:  get,
			Path:    "/api/v1/notifications",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.inbox,
			Doc: route.Doc{
				OperationID: "listNotifications",
				Summary:     "Your latest notifications, and how many are unread.",
				Response:    notify.Inbox{},
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/notifications/read",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.readAllNotifications,
			Doc: route.Doc{
				OperationID: "readAllNotifications",
				Summary:     "Mark all your notifications read.",
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/notifications/{id}/read",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.readNotification,
			Doc: route.Doc{
				OperationID: "readNotification",
				Summary:     "Mark one of your notifications read.",
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/notifications/all",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.allNotifications,
			Doc: route.Doc{
				OperationID: "pageNotifications",
				Summary:     "All your notifications, a page at a time.",
				Response:    domain.Page[notify.Notification]{},
				Query: []route.Param{
					pageParam,
					{Name: "size", Type: "integer"},
					{Name: "unread", Type: "boolean", Description: "Only those not read."},
				},
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/notifications/read-link",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.readNotificationsOfLink,
			Doc: route.Doc{
				OperationID: "readNotificationsOfLink",
				Summary:     "Mark read the notifications that lead to a page you have opened.",
				Request:     notify.LinkOpened{},
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/api/v1/notifications",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.clearNotifications,
			Doc: route.Doc{
				OperationID: "clearNotifications",
				Summary:     "Delete your notifications: all, or only those read.",
				Status:      http.StatusNoContent,
				Query: []route.Param{
					{Name: "read", Type: "boolean", Description: "Only those already read."},
				},
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/api/v1/notifications/{id}",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.deleteNotification,
			Doc: route.Doc{
				OperationID: "deleteNotification",
				Summary:     "Delete one of your notifications.",
				Status:      http.StatusNoContent,
			},
		},
	}
}

func (h *Handlers) allNotifications(w http.ResponseWriter, r *http.Request) {
	page, err := h.App.Notify.Page(
		r.Context(),
		core.Actor(r),
		r.URL.Query().Get("unread") == "true",
		core.Query[domain.Paging](r),
	)
	h.answer(w, r, page, err)
}

func (h *Handlers) readNotificationsOfLink(w http.ResponseWriter, r *http.Request) {
	if in, ok := core.Read[notify.LinkOpened](w, r); ok {
		h.done(w, r, h.App.Notify.ReadLink(r.Context(), core.Actor(r), in.Link))
	}
}

func (h *Handlers) clearNotifications(w http.ResponseWriter, r *http.Request) {
	h.done(
		w,
		r,
		h.App.Notify.Clear(r.Context(), core.Actor(r), r.URL.Query().Get("read") == "true"),
	)
}

func (h *Handlers) deleteNotification(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Notify.Delete(r.Context(), core.Actor(r), r.PathValue("id")))
}

func (h *Handlers) inbox(w http.ResponseWriter, r *http.Request) {
	out, err := h.App.Notify.Inbox(r.Context(), core.Actor(r))
	h.answer(w, r, out, err)
}

func (h *Handlers) readNotification(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Notify.Read(r.Context(), core.Actor(r), r.PathValue("id")))
}

func (h *Handlers) readAllNotifications(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Notify.ReadAll(r.Context(), core.Actor(r)))
}
