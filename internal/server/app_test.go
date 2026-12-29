package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/app"
	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/live"
	"github.com/ktarila/go-web-boilerplate/internal/server/api"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

// browser talks to a running app as a browser does.
type browser struct {
	t      *testing.T
	url    string
	token  string
	cookie string
}

func start(t *testing.T) (*apptest.App, *browser) {
	t.Helper()
	a := apptest.New(t)
	h, err := New(core.Base{App: a.App, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	t.Cleanup(a.Live.Close)
	return a, &browser{t: t, url: srv.URL}
}

func (b *browser) do(method, path, body string) (*http.Response, map[string]any) {
	b.t.Helper()
	return b.send(method, path, "", body)
}

// upload sends a file, as a form does.
func (b *browser) upload(path, name, content string) (*http.Response, map[string]any) {
	b.t.Helper()
	var body strings.Builder
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err == nil {
		_, err = io.WriteString(part, content)
	}
	if err == nil {
		err = form.Close()
	}
	if err != nil {
		b.t.Fatal(err)
	}
	return b.send("POST", path, form.FormDataContentType(), body.String())
}

func (b *browser) send(method, path, kind, body string) (*http.Response, map[string]any) {
	b.t.Helper()
	r, err := http.NewRequestWithContext(b.t.Context(), method, b.url+path, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	if b.token != "" {
		r.Header.Set("Authorization", "Bearer "+b.token)
	}
	if b.cookie != "" {
		r.Header.Set("Cookie", b.cookie)
	}
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	var v map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&v)
	for _, c := range resp.Cookies() {
		b.cookie = c.Name + "=" + c.Value
	}
	return resp, v
}

func (b *browser) signIn(email string) {
	b.t.Helper()
	resp, v := b.do(
		"POST",
		"/api/v1/auth/session",
		`{"email":"`+email+`","password":"`+apptest.Password+`"}`,
	)
	if resp.StatusCode != http.StatusOK {
		b.t.Fatalf("sign in: %s %v", resp.Status, v)
	}
	b.token, _ = v["token"].(string)
}

func TestSigningInAndOut(t *testing.T) {
	a, b := start(t)
	a.User("aisha@example.com")

	resp, v := b.do("POST", "/api/v1/auth/refresh", "")
	if resp.StatusCode != 200 || v["session"] != nil {
		t.Errorf("a stranger: %s %v", resp.Status, v)
	}
	resp, _ = b.do(
		"POST",
		"/api/v1/auth/session",
		`{"email":"aisha@example.com","password":"`+apptest.Password+`"}`,
	)
	c := resp.Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.MaxAge != 1800 {
		t.Errorf("the cookie is %+v", c)
	}
	a.Config.BaseURL = "https://app.example"
	resp, _ = b.do(
		"POST",
		"/api/v1/auth/session",
		`{"email":"aisha@example.com","password":"`+apptest.Password+`"}`,
	)
	if c := resp.Cookies()[0]; c.Name != "__Host-session" || !c.Secure {
		t.Errorf("over https the cookie is %+v", c)
	}

	if resp, _ := b.do("GET", "/api/v1/me", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("a cookie alone, without a token: %s", resp.Status)
	}
	_, v = b.do("POST", "/api/v1/auth/refresh", "")
	b.token = v["session"].(map[string]any)["token"].(string)
	if _, me := b.do("GET", "/api/v1/me", ""); me["email"] != "aisha@example.com" {
		t.Errorf("I am %v", me)
	}
	b.do("DELETE", "/api/v1/auth/session", "")
	if resp, _ := b.do("GET", "/api/v1/me", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("signed out: %s", resp.Status)
	}
}

// The app keeps no session in memory, so a second instance on the same database
// takes over from the first in the middle of someone's visit.
func TestAnyInstanceTakesTheToken(t *testing.T) {
	a, first := start(t)
	a.User("aisha@example.com")
	other, err := app.OpenWith(t.Context(), a.Config, slog.New(slog.DiscardHandler), a.Bucket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(other.Close)
	h, err := New(core.Base{App: other, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	first.signIn("aisha@example.com")
	second := &browser{t: t, url: srv.URL, token: first.token, cookie: first.cookie}
	if _, me := second.do("GET", "/api/v1/me", ""); me["email"] != "aisha@example.com" {
		t.Errorf("the second does not know the first's token: %v", me)
	}
	_, v := second.do("POST", "/api/v1/auth/refresh", "")
	renewed, ok := v["session"].(map[string]any)
	if !ok {
		t.Fatalf("the second did not renew it: %v", v)
	}
	first.token, _ = renewed["token"].(string)
	if resp, _ := first.do("GET", "/api/v1/me", ""); resp.StatusCode != http.StatusOK {
		t.Errorf("the first refuses the second's token: %s", resp.Status)
	}
	second.do("DELETE", "/api/v1/auth/session", "")
	if resp, _ := first.do("GET", "/api/v1/me", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("signed out on the second, and still in on the first: %s", resp.Status)
	}
}

// A page elsewhere can post a form to us without asking. As text/plain, its
// body can be made to read as JSON, so a stranger's page could sign a visitor
// in to the stranger's account.
func TestAnotherSiteCannotChangeAnything(t *testing.T) {
	a, b := start(t)
	a.User("mallory@example.com")
	// What a text/plain form sends ends with a line break, which the decoder skips.
	form := `{"email":"mallory@example.com","password":"` + apptest.Password + `"}` + "\r\n"

	post := func(headers map[string]string) *http.Response {
		t.Helper()
		r, err := http.NewRequestWithContext(
			t.Context(),
			"POST",
			b.url+"/api/v1/auth/session",
			strings.NewReader(form),
		)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", "text/plain")
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		resp, err := http.DefaultTransport.RoundTrip(r)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		return resp
	}

	for name, headers := range map[string]map[string]string{
		"another site": {
			"Sec-Fetch-Site": "cross-site",
			"Origin":         "https://evil.example",
		},
		"a sibling subdomain":              {"Sec-Fetch-Site": "same-site"},
		"a browser that sends only Origin": {"Origin": "https://evil.example"},
		"a page with no origin":            {"Origin": "null"},
	} {
		resp := post(headers)
		if resp.StatusCode != http.StatusForbidden || len(resp.Cookies()) != 0 {
			t.Errorf("%s: %s, cookies %v", name, resp.Status, resp.Cookies())
		}
	}
	for name, headers := range map[string]map[string]string{
		"our own pages":            {"Sec-Fetch-Site": "same-origin", "Origin": b.url},
		"our own, by Origin alone": {"Origin": b.url},
		"not a browser":            {},
	} {
		if resp := post(headers); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: %s", name, resp.Status)
		}
	}
}

func TestBadRequestsAreRefusedPolitely(t *testing.T) {
	_, b := start(t)
	for _, body := range []string{"", "{", "[]", `{"email":5}`, `{"surprise":1}`} {
		if resp, v := b.do("POST", "/api/v1/auth/session", body); resp.StatusCode != http.StatusBadRequest ||
			v["title"] == "" {
			t.Errorf("%q: %s %v", body, resp.Status, v)
		}
	}
}

func TestTheAuditLogKeepsTheAddress(t *testing.T) {
	a, b := start(t)
	a.User("aisha@example.com")
	b.signIn("aisha@example.com")
	if ip := apptest.One[string](
		a,
		`SELECT ip FROM audit_log WHERE action = 'signed in' ORDER BY id DESC LIMIT 1`,
	); ip != "127.0.0.1" {
		t.Errorf("signing in was noted from %q", ip)
	}
	// A change not made over the web has no address.
	if ip := apptest.One[string](
		a,
		`SELECT ip FROM audit_log WHERE action = 'created' AND subject = 'users' ORDER BY id DESC LIMIT 1`,
	); ip != "" {
		t.Errorf("a command's change was noted from %q", ip)
	}
}

// Every route is tried by every kind of person, so that a rule cannot be
// loosened without a test noticing.
func TestEveryRouteRefusesTheWrongPeople(t *testing.T) {
	a, b := start(t)
	a.User("other-admin@example.com", domain.RoleAdmin)
	for _, r := range append(domain.Roles, "") {
		email := string(r) + "x@example.com"
		if r == "" {
			a.User(email)
		} else {
			a.User(email, r)
		}
		b.signIn(email)
		for _, e := range api.Routes(core.Base{}) {
			if e.Auth == route.AuthPublic || e.Doc.OperationID == "events" {
				continue
			}
			resp, _ := b.do(e.Method, strings.ReplaceAll(e.Path, "{id}", domain.NewID()), "")
			allowed := e.Allows(domain.Web("x", []domain.Role{r}))
			if got := resp.StatusCode != http.StatusForbidden; got != allowed {
				t.Errorf("%q calling %s: %s", r, e.Key(), resp.Status)
			}
			if strings.HasPrefix(e.Path, "/api/v1/admin/") && allowed != (r == domain.RoleAdmin) {
				t.Errorf("%q may call %s", r, e.Key())
			}
			if resp.StatusCode >= 500 {
				t.Errorf("%q calling %s: %s", r, e.Key(), resp.Status)
			}
		}
	}
	b.token = "invented"
	for _, e := range api.Routes(core.Base{}) {
		if e.Auth == route.AuthPublic {
			continue
		}
		if resp, _ := b.do(
			e.Method,
			strings.ReplaceAll(e.Path, "{id}", "x"),
			"",
		); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("a stranger calling %s: %s", e.Key(), resp.Status)
		}
	}
}

func TestAnIDThatIsNotOneIsNotFound(t *testing.T) {
	a, b := start(t)
	a.User("boss@example.com", domain.RoleAdmin)
	b.signIn("boss@example.com")
	for _, id := range []string{"nope", domain.NewID()} {
		if resp, _ := b.do("GET", "/api/v1/admin/users/"+id, ""); resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: %s", id, resp.Status)
		}
	}
}

// listen opens the live updates and returns each line about an event.
func (b *browser) listen() <-chan string {
	b.t.Helper()
	ctx, stop := context.WithCancel(b.t.Context())
	b.t.Cleanup(stop)
	r, _ := http.NewRequestWithContext(ctx, "GET", b.url+"/api/v1/events", nil)
	r.Header.Set("Authorization", "Bearer "+b.token)
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		b.t.Fatal(err)
	}
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		b.t.Fatal(resp.Status)
	}
	lines := make(chan string, 100)
	in := bufio.NewScanner(resp.Body)
	in.Scan() // ": hello", so the subscription has begun
	go func() {
		defer close(lines)
		defer resp.Body.Close()
		for in.Scan() {
			if topic, ok := strings.CutPrefix(in.Text(), "event: "); ok {
				lines <- topic
			}
		}
	}()
	return lines
}

func hear(t *testing.T, lines <-chan string, want string) {
	t.Helper()
	for {
		select {
		case got, open := <-lines:
			if !open {
				t.Fatalf("the stream ended before %q", want)
			}
			if got == want {
				return
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("did not hear %q", want)
		}
	}
}

func TestLiveUpdates(t *testing.T) {
	a, b := start(t)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); a.Live.Run(ctx) }()
	defer func() { stop(); <-done }()

	a.User("boss@example.com", domain.RoleAdmin)
	musa := a.User("musa@example.com")
	b.signIn("boss@example.com")
	admin := b.listen()
	other := *b
	other.signIn("musa@example.com")
	staff := other.listen()
	// The hub says reset once it is listening, or is listening already.
	for apptest.One[int](
		a,
		`SELECT count(*) FROM pg_stat_activity WHERE query = 'LISTEN live' AND datname = current_database()`,
	) == 0 {
		time.Sleep(10 * time.Millisecond)
	}

	if err := live.Ping(t.Context(), a.DB, apptest.Admin); err != nil {
		t.Fatal(err)
	}
	hear(t, admin, "ping")
	hear(t, staff, "ping")

	a.User("new@example.com")
	hear(t, admin, "users")
	if err := live.Ping(t.Context(), a.DB, apptest.Admin); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-staff:
		if got != "ping" {
			t.Errorf("someone who is not an admin heard %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("no ping")
	}

	// Their own account changing reaches them, and ends the stream so that
	// the next one has their new roles.
	if _, err := a.Users.SetRoles(t.Context(), apptest.Admin, musa, []domain.Role{domain.RoleAgent}); err != nil {
		t.Fatal(err)
	}
	hear(t, staff, "me")
	if got, open := <-staff; open {
		t.Errorf("the stream went on, with %q", got)
	}

	// Losing the database connection is recovered from, and said.
	a.SQL(
		`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE query = 'LISTEN live' AND datname = current_database()`,
	)
	hear(t, admin, "reset")
	a.Live.Close()
	for range admin { //nolint:revive // until it ends, which it must for the server to stop
	}
}

func TestWhereARequestIsFrom(t *testing.T) {
	for _, c := range []struct{ remote, forwarded, want string }{
		{"203.0.113.9:1", "", "203.0.113.9"},
		{"203.0.113.9:1", "1.2.3.4", "203.0.113.9"}, // not our proxy, so not believed
		{"127.0.0.1:1", "1.2.3.4", "1.2.3.4"},
		{"10.0.0.2:1", "6.6.6.6, 1.2.3.4", "1.2.3.4"}, // only what our proxy added
		{"127.0.0.1:1", "rubbish", "127.0.0.1"},
		{"127.0.0.1:1", "", "127.0.0.1"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		if got := core.Place(r); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}

// The API's description is a map of everything there is to try, so only a
// development machine hands it out.
func TestTheAPIDocumentationIsNotServedInProduction(t *testing.T) {
	a := apptest.New(t)
	t.Cleanup(a.Live.Close)
	for env, want := range map[string]int{"dev": http.StatusOK, "prod": http.StatusNotFound} {
		a.Config.Env = env
		h, err := New(core.Base{App: a.App, Logger: slog.New(slog.DiscardHandler)})
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/api/docs/", "/api/openapi.json"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", path, nil))
			if w.Code != want {
				t.Errorf("%s, %s: %d, want %d", env, path, w.Code, want)
			}
		}
	}
}
