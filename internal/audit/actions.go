package audit

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"context"
	"slices"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Search is one page of the log, newest first. Admins only.
func (l *Log) Search(
	ctx context.Context,
	actor domain.Actor,
	s Search,
) (domain.Page[Entry], error) {
	if !actor.Is(domain.RoleAdmin) {
		return domain.Page[Entry]{}, domain.ErrForbidden
	}
	var rows []store.SearchAuditRow
	err := l.db.Read(ctx, func(q *store.Queries) (err error) {
		rows, err = q.SearchAudit(ctx, store.SearchAuditParams{
			Subject:   s.Subject,
			SubjectID: s.SubjectID,
			FromTime:  s.From,
			ToTime:    s.To,
			Search:    s.Text,
			Sort:      s.Sort,
			Lim:       s.Limit(),
			Off:       s.Offset(),
		})
		return err
	})
	var total int64
	out := make([]Entry, 0, len(rows))
	for _, r := range rows {
		total = r.Total
		out = append(out, Entry{
			ID:           r.ID,
			At:           r.At,
			Source:       r.Source,
			IP:           r.Ip,
			Actor:        r.Actor,
			Impersonator: r.Impersonator,
			Action:       r.Action,
			Subject:      r.Subject,
			SubjectID:    r.SubjectID,
			SubjectName:  r.SubjectName,
			Changes:      r.Changes,
		})
	}
	return domain.NewPage(out, total, s.Paging), err
}

// Subjects is what the log can be about, by name, as the page's filter offers them.
// Admins only.
func (l *Log) Subjects(actor domain.Actor) ([]Subject, error) {
	if !actor.Is(domain.RoleAdmin) {
		return nil, domain.ErrForbidden
	}
	out := []Subject{}
	for _, t := range l.tables {
		if t.Label != "" {
			out = append(out, Subject{t.Name, t.Label})
		}
	}
	slices.SortFunc(out, func(a, b Subject) int { return strings.Compare(a.Label, b.Label) })
	return out, nil
}
