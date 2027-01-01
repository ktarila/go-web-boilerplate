package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/tracing"
)

// What the toolbar shows of a request beyond its steps: what it changed, sent and was
// answered, which buttons it offered, and how Postgres does its queries.
func TestTheToolbarShowsAllThatARequestDid(t *testing.T) {
	a := apptest.New(t)
	recent := recordInDetail(t)
	h, err := New(core.Base{App: a.App, Logger: slog.New(slog.DiscardHandler), Traces: recent})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	t.Cleanup(a.Live.Close)
	b := &browser{t: t, url: srv.URL}

	a.User("toolbar-admin@example.com", "admin")
	colleague := a.User("toolbar-colleague@example.com")

	// Another test's requests may be there too, so each is found by what it asked for. They also
	// push out the older ones, so it is looked for at once.
	find := func(route, sent string) (tracing.Trace, tracing.Exchange) {
		t.Helper()
		for _, trace := range recent.List() {
			e, ok := recent.Exchange(trace.ID)
			if ok && trace.Name == route && strings.Contains(e.Path+e.Sent.Text, sent) {
				return trace, e
			}
		}
		t.Fatalf("no %s", route)
		return tracing.Trace{}, tracing.Exchange{}
	}

	b.signIn("toolbar-admin@example.com")
	_, signIn := find("POST /api/v1/auth/session", "toolbar-admin@example.com")
	if all := signIn.Sent.Text + signIn.Answered.Text; strings.Contains(all, apptest.Password) ||
		strings.Contains(all, b.token) || !strings.Contains(all, tracing.Hidden) {
		t.Errorf("the secrets are shown: %s", all)
	}

	b.do("GET", "/api/v1/admin/users?search=toolbar&token=abc", "")
	list, asked := find("GET /api/v1/admin/users", "")
	if len(asked.Query) != 2 || asked.Query[0].Value != "toolbar" || asked.Query[1].Value != tracing.Hidden {
		t.Errorf("the address: %+v", asked.Query)
	}
	if asked.Answered.Size == 0 || !strings.Contains(asked.Answered.Text, "toolbar-colleague") {
		t.Errorf("the answer: %+v", asked.Answered)
	}
	offered := 0
	for _, o := range list.Offers {
		if o.Action == "user.deactivate" {
			offered = o.Yes + o.No
			if o.No != 1 || len(o.Reasons) != 1 {
				t.Errorf("an admin may not deactivate themselves: %+v", o)
			}
		}
	}
	if offered != 2 {
		t.Errorf("%d answers about a button, for two people", offered)
	}

	var query tracing.Step
	for _, s := range list.Steps {
		if s.Name == "ListUsers" {
			query = s
		}
	}
	if query.Rows != 2 || !strings.Contains(strings.Join(query.Values, " "), "toolbar") {
		t.Errorf("the query: %+v", query)
	}
	explain := func(step string) (int, postgres.Plan) {
		t.Helper()
		address := srv.URL + "/api/dev/traces/" + list.ID + "/steps/" + step + "/explain"
		r, err := http.NewRequestWithContext(t.Context(), "POST", address, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var plan postgres.Plan
		_ = json.NewDecoder(resp.Body).Decode(&plan)
		return resp.StatusCode, plan
	}
	if code, plan := explain(query.ID); code != 200 || !plan.Ran ||
		!strings.Contains(plan.Text, "actual") {
		t.Errorf("%d %+v", code, plan)
	}
	if code, _ := explain("nothing"); code != 404 {
		t.Errorf("a step that is not there: %d", code)
	}

	b.do("POST", "/api/v1/admin/users/"+colleague+"/password-link", "")
	link, _ := find("POST /api/v1/admin/users/{id}/password-link", colleague)
	for _, s := range link.Steps {
		if all := strings.Join(s.Values, " "); strings.Contains(all, "token=") ||
			strings.Contains(all, "http") {
			t.Errorf("%s shows the link that signs them in: %s", s.Name, all)
		}
	}
	if len(link.Started) != 1 || link.Started[0].Kind != "email" {
		t.Errorf("it started %+v", link.Started)
	}

	b.do("PUT", "/api/v1/admin/users/"+colleague+"/active", `{"active":false}`)
	change, _ := find("PUT /api/v1/admin/users/{id}/active", colleague)
	found := false
	for _, c := range change.Changes {
		found = found || c.Table == "users" && c.ID == colleague && c.Action == "changed" &&
			strings.Contains(string(c.Changes), "active")
	}
	if !found {
		t.Errorf("it changed %+v", change.Changes)
	}
}

func TestSecretsInJSONAreHidden(t *testing.T) {
	k := &keeper{}
	_, _ = k.Write(
		[]byte(`{"name": "Ada", "hasPassword": true, "in": [{"password": "x1", "pin_hash": 77}]}`),
	)
	got := shown("application/json; charset=utf-8", k).Text
	for _, name := range []string{"password", "pin_hash"} {
		if !strings.Contains(got, `"`+name+`": "`+tracing.Hidden+`"`) {
			t.Errorf("%s is shown: %s", name, got)
		}
	}
	if !strings.Contains(got, `"Ada"`) || !strings.Contains(got, `"hasPassword": true`) {
		t.Errorf("too much is hidden: %s", got)
	}
}
