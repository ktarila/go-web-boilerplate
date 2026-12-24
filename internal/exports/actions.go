package exports

// The module's actions: what the web server asks of it.

import (
	"context"
	"encoding/json"
	"io"
	"slices"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/audit"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Ask queues an export of a list as it is filtered, and answers at once: for
// whoever may see the list.
func (e *Exports) Ask(ctx context.Context, actor domain.Actor, in Request) (Export, error) {
	source, err := e.allowed(actor, in.Kind)
	if err != nil {
		return Export{}, err
	}
	if len(in.Filters) > 10 {
		return Export{}, domain.Rule("There are too many filters.")
	}
	for name, v := range in.Filters {
		if len(v) > 300 {
			return Export{}, domain.FieldErrors{name: "It is too long."}
		}
		if name != "sort" &&
			!slices.ContainsFunc(source.Filters, func(f domain.Filter) bool {
				return f.Name == name
			}) {
			return Export{}, domain.Rule(
				"The " + source.What + " cannot be narrowed by " + name + ".",
			)
		}
	}
	var id string
	err = e.db.InTx(ctx, actor, func(q *store.Queries) (err error) {
		if id, err = jobs.Enqueue(ctx, q, BuildJob, nil); err != nil {
			return err
		}
		b, err := json.Marshal(in.Filters)
		if err != nil {
			return err
		}
		if err := q.InsertExport(ctx, store.InsertExportParams{
			ID:      id,
			UserID:  actor.UserID,
			Kind:    source.Kind,
			Filters: b,
		}); err != nil {
			return err
		}
		subject := "exports"
		if source.Kind == "audit-log" {
			subject = "audit_log"
		}
		return audit.Note(ctx, q, "asked for a spreadsheet of", subject, id, map[string]string{
			"list": source.What,
		})
	})
	if err != nil {
		return Export{}, err
	}
	return Export{ID: id, Kind: source.Kind, Status: "queued", CreatedAt: time.Now()}, nil
}

// allowed is the source of a kind, if the person may see it.
func (e *Exports) allowed(actor domain.Actor, kind string) (Source, error) {
	source, ok := e.sources[kind]
	if !ok {
		return Source{}, domain.ErrNotFound
	}
	if actor.UserID == "" || !source.May(actor) {
		return Source{}, domain.ErrForbidden
	}
	return source, nil
}

// Mine lists the person's latest exports of a list, newest first.
func (e *Exports) Mine(ctx context.Context, actor domain.Actor, kind string) ([]Export, error) {
	if _, err := e.allowed(actor, kind); err != nil {
		return nil, err
	}
	var rows []store.ListExportsOfUserRow
	err := e.db.Read(ctx, func(q *store.Queries) (err error) {
		rows, err = q.ListExportsOfUser(ctx, store.ListExportsOfUserParams{
			UserID: actor.UserID,
			Kind:   kind,
		})
		return err
	})
	out := make([]Export, 0, len(rows))
	for _, r := range rows {
		x := Export{
			ID:        r.ID,
			Kind:      r.Kind,
			Status:    r.Status,
			Progress:  int(r.Progress),
			Total:     int(r.Total),
			Rows:      int(r.RowCount),
			CreatedAt: r.CreatedAt,
			ExpiresAt: r.ExpiresAt,
			Error:     r.LastError,
		}
		if r.FileName != nil {
			x.FileName = *r.FileName
		}
		if r.FileSize != nil {
			x.Size = *r.FileSize
		}
		x.Ready = r.FileID != nil && r.ExpiresAt != nil && r.ExpiresAt.After(time.Now())
		out = append(out, x)
	}
	return out, err
}

// Open reads a finished export, for the person who asked, while its link works.
func (e *Exports) Open(
	ctx context.Context,
	actor domain.Actor,
	id string,
) (io.ReadCloser, files.File, error) {
	if actor.UserID == "" {
		return nil, files.File{}, domain.ErrForbidden
	}
	var row store.Export
	err := e.db.Read(ctx, func(q *store.Queries) (err error) {
		if !domain.IsID(id) {
			return domain.ErrNotFound
		}
		row, err = q.GetExport(ctx, id)
		return err
	})
	if err != nil {
		return nil, files.File{}, err
	}
	switch {
	case row.UserID != actor.UserID:
		return nil, files.File{}, domain.ErrNotFound
	case !e.may(actor, row.Kind): // their role may have changed since they asked
		return nil, files.File{}, domain.ErrForbidden
	case row.FileID == nil:
		return nil, files.File{}, domain.Rule("This spreadsheet is not ready yet.")
	case row.ExpiresAt == nil || !row.ExpiresAt.After(time.Now()):
		return nil, files.File{}, domain.Rule(
			"This link has expired. Ask for the spreadsheet again.",
		)
	}
	r, f, _, err := e.files.Open(ctx, File, *row.FileID)
	return r, f, err
}

// may is allowed as a yes or no.
func (e *Exports) may(actor domain.Actor, kind string) bool {
	_, err := e.allowed(actor, kind)
	return err == nil
}

// Clean removes exports whose links have expired, with their files.
func (e *Exports) Clean(ctx context.Context, actor domain.Actor) (removed int, err error) {
	var old []store.ListExpiredExportsRow
	if err := e.db.Read(ctx, func(q *store.Queries) (err error) {
		old, err = q.ListExpiredExports(ctx)
		return err
	}); err != nil {
		return 0, err
	}
	for _, x := range old {
		err := e.db.InTx(ctx, actor, func(q *store.Queries) error {
			if err := q.DeleteExport(ctx, x.ID); err != nil {
				return err
			}
			if x.FileID != nil {
				return files.Remove(ctx, q, *x.FileID)
			}
			return nil
		})
		if err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
