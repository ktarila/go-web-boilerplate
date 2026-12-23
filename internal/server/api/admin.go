package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/doctor"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/mail"
	"github.com/ktarila/go-web-boilerplate/internal/overview"
	"github.com/ktarila/go-web-boilerplate/internal/server/core"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/settings"
)

func (h *Handlers) adminRoutes() route.Table {
	const post, get, put = http.MethodPost, http.MethodGet, http.MethodPut
	status := func(of ...string) route.Param { return route.Param{Name: "status", Type: "string", Enum: of} }
	return route.Table{
		admin(get, "/overview", h.overview, route.Doc{OperationID: "getOverview", Summary: "How the app is doing: counts, and the last fourteen days.", Response: overview.Overview{}}),
		admin(get, "/settings", h.listSettings, route.Doc{OperationID: "listSettings", Summary: "Every setting.", Response: []settings.Current{}}),
		admin(put, "/settings", h.saveSettings, route.Doc{OperationID: "saveSettings", Response: []settings.Current{},
			Summary: "Change settings, named by key: all of them, or none if any is wrong. Null resets one.", Request: map[string]json.RawMessage{}}),
		admin(get, "/jobs", h.listJobs, route.Doc{OperationID: "listJobs", Summary: "Background jobs, newest first.", Response: domain.Page[jobs.Job]{},
			Query: append(listParams("kind", "status", "created"), searchParam, status("queued", "running", "succeeded", "failed"), route.Param{Name: "kind", Type: "string"})}),
		admin(get, "/jobs/kinds", h.listJobKinds, route.Doc{OperationID: "listJobKinds", Summary: "Every kind of background job.", Response: []jobs.Kind{}}),
		admin(post, "/jobs", h.startJob, route.Doc{OperationID: "startJob", Summary: "Start a nightly job now.", Request: startJobJSON{}, Status: http.StatusNoContent}),
		admin(post, "/jobs/{id}/retry", h.retryJob, route.Doc{OperationID: "retryJob", Summary: "Run a failed job again.", Status: http.StatusNoContent}),
		admin(get, "/emails", h.listEmails, route.Doc{OperationID: "listEmails", Summary: "Emails, newest first.", Response: domain.Page[mail.Email]{},
			Query: append(listParams("to", "subject", "status", "when"), searchParam, status("queued", "sent", "failed"))}),
		admin(get, "/emails/{id}", h.getEmail, route.Doc{OperationID: "getEmail", Summary: "An email and what it said, private links left out.", Response: mail.Opened{}}),
		admin(post, "/emails/{id}/retry", h.retryEmail, route.Doc{OperationID: "retryEmail", Summary: "Send a failed email again.", Status: http.StatusNoContent}),
		admin(post, "/emails/test", h.testEmail, route.Doc{OperationID: "sendTestEmail", Summary: "Send a test email.", Request: testEmailJSON{}, Status: http.StatusNoContent}),
		admin(get, "/audit", h.searchAudit, route.Doc{OperationID: "searchAudit", Summary: "The audit log, newest first.", Response: domain.Page[audit.Entry]{},
			Query: append(listParams("when", "who", "action"), searchParam, route.Param{Name: "subject", Type: "string"}, route.Param{Name: "subjectId", Type: "string"},
				route.Param{Name: "from", Type: "string", Description: "A day, such as 2026-12-31."}, route.Param{Name: "to", Type: "string", Description: "A day, included."})}),
		admin(get, "/connections", h.connections, route.Doc{OperationID: "checkConnections", Summary: "Check every service the app depends on.", Response: []doctor.Result{}}),
	}
}

type startJobJSON struct {
	Kind string `json:"kind"`
}

type testEmailJSON struct {
	To string `json:"to"`
}

func (h *Handlers) overview(w http.ResponseWriter, r *http.Request) {
	o, err := overview.Get(r.Context(), h.App.DB, core.Actor(r))
	h.answer(w, r, o, err)
}

func (h *Handlers) listSettings(w http.ResponseWriter, r *http.Request) {
	list, err := h.App.Settings.List(r.Context(), core.Actor(r))
	h.answer(w, r, list, err)
}

func (h *Handlers) saveSettings(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[map[string]json.RawMessage](w, r)
	if !ok {
		return
	}
	if err := h.App.Settings.Save(r.Context(), core.Actor(r), in); err != nil {
		h.Fail(w, r, err)
		return
	}
	h.listSettings(w, r)
}

func (h *Handlers) listJobs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, err := h.App.Jobs.List(r.Context(), core.Actor(r), jobs.Search{Text: q.Get("search"), Status: q.Get("status"), Kind: q.Get("kind"), Paging: paging(r)})
	h.answer(w, r, page, err)
}

func (h *Handlers) listJobKinds(w http.ResponseWriter, r *http.Request) {
	h.answer(w, r, h.App.Jobs.Kinds(), nil)
}

func (h *Handlers) startJob(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[startJobJSON](w, r)
	if !ok {
		return
	}
	_, err := h.App.Jobs.Start(r.Context(), core.Actor(r), in.Kind)
	h.done(w, r, err)
}

func (h *Handlers) retryJob(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Jobs.Retry(r.Context(), core.Actor(r), r.PathValue("id")))
}

func (h *Handlers) listEmails(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, err := h.App.Mail.List(r.Context(), core.Actor(r), mail.Search{Text: q.Get("search"), Status: q.Get("status"), Paging: paging(r)})
	h.answer(w, r, page, err)
}

func (h *Handlers) getEmail(w http.ResponseWriter, r *http.Request) {
	e, err := h.App.Mail.Read(r.Context(), core.Actor(r), r.PathValue("id"))
	h.answer(w, r, e, err)
}

func (h *Handlers) retryEmail(w http.ResponseWriter, r *http.Request) {
	h.done(w, r, h.App.Mail.Retry(r.Context(), core.Actor(r), r.PathValue("id")))
}

func (h *Handlers) testEmail(w http.ResponseWriter, r *http.Request) {
	in, ok := core.Read[testEmailJSON](w, r)
	if ok {
		h.done(w, r, h.App.Mail.SendTest(r.Context(), core.Actor(r), in.To))
	}
}

func (h *Handlers) searchAudit(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	day := func(name string, add int) *time.Time {
		t, err := time.ParseInLocation(time.DateOnly, q.Get(name), domain.Zone)
		if err != nil {
			return nil
		}
		t = t.AddDate(0, 0, add)
		return &t
	}
	page, err := h.App.Audit.Search(r.Context(), core.Actor(r), audit.Search{Text: q.Get("search"), Subject: q.Get("subject"),
		SubjectID: q.Get("subjectId"), From: day("from", 0), To: day("to", 1), Paging: paging(r)})
	h.answer(w, r, page, err)
}

func (h *Handlers) connections(w http.ResponseWriter, r *http.Request) {
	h.answer(w, r, doctor.Check(r.Context(), h.App.Config), nil)
}
