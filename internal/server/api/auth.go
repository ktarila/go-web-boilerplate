package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/reqctx"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/users"
)

func (h *Handlers) authRoutes() route.Table {
	const post, get, put, del = http.MethodPost, http.MethodGet, http.MethodPut, http.MethodDelete
	public, required := route.AuthPublic, route.AuthRequired
	return route.Table{
		{
			Method:  post,
			Path:    "/api/v1/auth/session",
			Auth:    public,
			Handler: h.signIn,
			Doc: route.Doc{
				OperationID: "signIn",
				Summary:     "Sign in with a password.",
				Request:     signInJSON{},
				Response:    sessionJSON{},
			},
		},
		{
			Method:  del,
			Path:    "/api/v1/auth/session",
			Auth:    public,
			Handler: h.signOut,
			Doc: route.Doc{
				OperationID: "signOut",
				Summary:     "Sign out.",
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/auth/refresh",
			Auth:    public,
			Handler: h.refresh,
			Doc: route.Doc{
				OperationID: "refresh",
				Summary:     "Exchange the cookie for an access token. The session is null if there is nobody signed in.",
				Response:    refreshJSON{},
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/auth/password/forgot",
			Auth:    public,
			Handler: h.forgotPassword,
			Doc: route.Doc{
				OperationID: "forgotPassword",
				Summary:     "Email a link to set a password, if there is such an account.",
				Request:     forgotJSON{},
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/auth/password",
			Auth:    public,
			Handler: h.setPassword,
			Doc: route.Doc{
				OperationID: "setPassword",
				Summary:     "Set a password with an emailed link.",
				Request:     setPasswordJSON{},
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  post,
			Path:    "/api/v1/auth/impersonation/stop",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.stopImpersonating,
			Doc: route.Doc{
				OperationID: "stopImpersonating",
				Summary:     "Go back to being yourself.",
				Response:    sessionJSON{},
			},
		},

		{
			Method:  get,
			Path:    "/api/v1/me",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.me,
			Doc: route.Doc{
				OperationID: "getMe",
				Summary:     "Who is signed in.",
				Response:    users.Me{},
			},
		},
		{
			Method:  put,
			Path:    "/api/v1/me/password",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.changePassword,
			Doc: route.Doc{
				OperationID: "changePassword",
				Summary:     "Change your own password.",
				Request:     changePasswordJSON{},
				Status:      http.StatusNoContent,
			},
		},
		{
			Method:  get,
			Path:    "/api/v1/events",
			Auth:    required,
			Access:  route.AnyUser,
			Handler: h.events,
			Doc: route.Doc{
				OperationID: "events",
				Summary:     "Live updates, as server-sent events.",
				Produces:    []string{"text/event-stream"},
			},
		},
	}
}

type signInJSON struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type sessionJSON struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type refreshJSON struct {
	Session *sessionJSON `json:"session"`
}

type forgotJSON struct {
	Email string `json:"email"`
}

type setPasswordJSON struct {
	Link     string `json:"link"`
	Password string `json:"password"`
}

type changePasswordJSON struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

// sessionCookie holds the secret that is exchanged for access tokens. Only
// this site, and no script, can read it. An empty value removes it.
func (h *Handlers) sessionCookie(value string, lasts time.Duration) *http.Cookie {
	name := "session"
	secure := strings.HasPrefix(h.App.Config.BaseURL, "https://")
	if secure {
		name = "__Host-" + name // the browser refuses one set from anywhere else
	}
	c := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(lasts.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	}
	if value == "" {
		c.MaxAge = -1
	}
	return c
}

func sent(r *http.Request, like *http.Cookie) string {
	c, err := r.Cookie(like.Name)
	if err != nil {
		return ""
	}
	return c.Value
}

// session answers with a sign-in.
func (h *Handlers) session(w http.ResponseWriter, r *http.Request, g users.Grant, err error) {
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	http.SetCookie(w, h.sessionCookie(g.Cookie, g.CookieFor))
	core.WriteJSON(w, http.StatusOK, sessionJSON{g.Token, g.ExpiresAt})
}

func (h *Handlers) signIn(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[signInJSON](w, r)
	if !ok {
		return
	}
	g, err := h.App.Users.SignIn(r.Context(), core.Place(r), in.Email, in.Password)
	h.session(w, r, g, err)
}

func (h *Handlers) signOut(w http.ResponseWriter, r *http.Request) {
	err := h.App.Users.SignOut(r.Context(), sent(r, h.sessionCookie("", 0)))
	http.SetCookie(w, h.sessionCookie("", 0))
	h.done(w, r, err)
}

func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) {
	secret := sent(r, h.sessionCookie("", 0))
	if secret == "" {
		core.WriteJSON(w, http.StatusOK, refreshJSON{})
		return
	}
	g, err := h.App.Users.Refresh(r.Context(), secret)
	if errors.Is(err, domain.ErrUnauthenticated) {
		http.SetCookie(w, h.sessionCookie("", 0))
		core.WriteJSON(w, http.StatusOK, refreshJSON{})
		return
	}
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	http.SetCookie(w, h.sessionCookie(g.Cookie, g.CookieFor))
	core.WriteJSON(w, http.StatusOK, refreshJSON{&sessionJSON{g.Token, g.ExpiresAt}})
}

func (h *Handlers) forgotPassword(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[forgotJSON](w, r)
	if ok {
		h.done(w, r, h.App.Users.ForgotPassword(r.Context(), core.Place(r), in.Email))
	}
}

func (h *Handlers) setPassword(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[setPasswordJSON](w, r)
	if ok {
		h.done(w, r, h.App.Users.SetPassword(r.Context(), in.Link, in.Password))
	}
}

func (h *Handlers) stopImpersonating(w http.ResponseWriter, r *http.Request) {
	g, err := h.App.Users.StopImpersonating(r.Context(), core.Actor(r))
	h.session(w, r, g, err)
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) {
	actor := core.Actor(r)
	me, err := h.App.Users.Me(r.Context(), actor)
	me.Can = Abilities(h.Base, actor)
	h.answer(w, r, me, err)
}

func (h *Handlers) changePassword(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[changePasswordJSON](w, r)
	if ok {
		h.done(
			w,
			r,
			h.App.Users.ChangePassword(r.Context(), core.Actor(r), in.Current, in.Password),
		)
	}
}

// events streams live updates until the access token expires. The browser
// then reconnects with a fresh one.
func (h *Handlers) events(w http.ResponseWriter, r *http.Request) {
	actor := core.Actor(r)
	sub := h.App.Live.Subscribe(actor)
	defer sub.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no") // nginx would hold it back
	out := http.NewResponseController(w)
	write := func(format string, args ...any) bool {
		_ = out.SetWriteDeadline(time.Now().Add(30 * time.Second))
		_, err := fmt.Fprintf(w, format, args...)
		return err == nil && out.Flush() == nil
	}
	if !write(": hello\n\n") {
		return
	}
	expired := time.NewTimer(time.Until(reqctx.Expiry(r.Context())))
	defer expired.Stop()
	alive := time.NewTicker(25 * time.Second)
	defer alive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-expired.C:
			return
		case <-alive.C:
			if !write(": still here\n\n") {
				return
			}
		case e, ok := <-sub.Events():
			if !ok || !write("event: %s\ndata: %s\n\n", e.Topic, e.ID) {
				return
			}
			if e.Topic == "me" {
				return // their roles may have changed, and so what they may hear
			}
		}
	}
}
