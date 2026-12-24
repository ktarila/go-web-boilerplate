// Package audit reads the audit log, and adds the events that change no row
// and so no trigger sees.
package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Note records an event: what was done, to which row of which table. It is
// part of the caller's transaction, which says who did it.
func Note(
	ctx context.Context,
	q *store.Queries,
	action, subject, subjectID string,
	details map[string]string,
) error {
	b, err := json.Marshal(details)
	if err != nil {
		return err
	}
	if details == nil {
		b = []byte("{}")
	}
	return q.InsertAudit(ctx, store.InsertAuditParams{
		Action:    action,
		Subject:   subject,
		SubjectID: subjectID,
		Changes:   b,
	})
}

// Entry is one line of the log.
type Entry struct {
	ID           int64     `json:"id"`
	At           time.Time `json:"at"`
	Source       string    `json:"source"`
	Actor        string    `json:"actor"`
	Impersonator string    `json:"impersonator"` // the admin who was acting as Actor, or ""
	IP           string    `json:"ip"`           // where a web request came from, or ""
	Action       string    `json:"action"`
	Subject      string    `json:"subject"`
	SubjectID    string    `json:"subjectId"`
	SubjectName  string    `json:"subjectName"`
	// Changes is column to [before, after], or an event's details.
	Changes json.RawMessage `json:"changes"`
}

// Search narrows the log. A zero field does not.
type Search struct {
	Text      string     `query:"search"`
	Subject   string     `query:"subject"`
	SubjectID string     `query:"subjectId"`
	From      *time.Time `query:"from" doc:"A day, such as 2026-12-31."`
	To        *time.Time `query:"to,end" doc:"A day, included."`
	domain.Paging
}

// Tables are the module's: who hears of a change, and their names in the audit log.
var Tables = []domain.Table{
	{Name: "audit_log", Label: "Audit log", Heard: domain.HeardBy(domain.RoleAdmin)},
}

// Subject is a kind of thing the log is about.
type Subject struct {
	Name  string `json:"name"`  // its table, such as cms_pages
	Label string `json:"label"` // one of them, such as "Web page"
}

// Log reads the audit log.
type Log struct {
	db     *postgres.DB
	tables []domain.Table
}

// New reads from db. The tables are every module's.
func New(db *postgres.DB, tables []domain.Table) *Log { return &Log{db, tables} }
