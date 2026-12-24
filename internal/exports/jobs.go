package exports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/jobs"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/xlsx"
)

// RegisterJobs says how to do this module's jobs.
func (e *Exports) RegisterJobs(q *jobs.Queue) {
	q.Register(BuildJob, "Make a spreadsheet", e.build)
	q.Nightly(
		CleanJob,
		"Remove spreadsheets whose links have expired",
		4,
		func(ctx context.Context, j jobs.Running) (string, error) {
			n, err := e.Clean(ctx, domain.Job(j.Kind))
			return fmt.Sprintf("Removed %d.", n), err
		},
	)
}

// every is how often, in rows, the job says how far it has got.
const every = 500

// build writes a source into a spreadsheet, keeps it and tells whoever asked.
// It is safe to run again: one already made is left alone.
func (e *Exports) build(ctx context.Context, j jobs.Running) (string, error) {
	job := domain.Job(j.Kind)
	var row store.Export
	if err := e.db.Read(ctx, func(q *store.Queries) (err error) {
		row, err = q.GetExport(ctx, j.ID)
		return err
	}); err != nil {
		return "", err
	}
	if row.FileID != nil {
		return "Already made.", nil
	}
	source, ok := e.sources[row.Kind]
	if !ok {
		return "", fmt.Errorf("nothing exports %q", row.Kind)
	}
	var f Filters
	if err := json.Unmarshal(row.Filters, &f); err != nil {
		return "", err
	}
	actor, err := e.actors(ctx, row.UserID)
	if err != nil {
		return "", err
	}

	tmp, err := os.CreateTemp("", "export-*.xlsx")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmp.Name()); _ = tmp.Close() }()
	widths, heads := make([]int, len(source.Columns)), make([]string, len(source.Columns))
	for i, c := range source.Columns {
		widths[i], heads[i] = c.Width, c.Head
	}
	sheet, err := xlsx.New(tmp, source.Kind, widths, heads...)
	if err != nil {
		return "", err
	}
	total := 0
	err = source.Rows(ctx, actor, f, func(of int, cells ...string) error {
		if sheet.Rows()%every == 0 {
			if err := j.Progress(ctx, sheet.Rows(), of); err != nil {
				return err
			}
		}
		total = of
		ok, err := sheet.Row(cells...)
		if err == nil && !ok {
			return errFull
		}
		return err
	})
	if err != nil && !errors.Is(err, errFull) {
		return "", err
	}
	done := sheet.Rows()
	if err := j.Progress(ctx, done, max(total, done)); err != nil {
		return "", err
	}
	if err := sheet.Close(); err != nil {
		return "", err
	}
	if _, err := tmp.Seek(0, 0); err != nil {
		return "", err
	}
	name := source.Kind + "-" + time.Now().In(domain.Zone).Format("2006-01-02-1504") + ".xlsx"
	file, err := e.files.Upload(ctx, job, File, name, tmp)
	if err != nil {
		return "", err
	}
	expires := time.Now().Add(LinkLasts)
	err = e.db.InTx(ctx, job, func(q *store.Queries) error {
		if err := files.Attach(ctx, q, job, File, file.ID, row.ID); err != nil {
			return err
		}
		if err := q.FinishExport(ctx, store.FinishExportParams{
			ID:        row.ID,
			FileID:    &file.ID,
			RowCount:  int32(done),
			ExpiresAt: &expires,
		}); err != nil {
			return err
		}
		return e.notify.Send(ctx, q, []string{row.UserID}, notify.Message{
			Kind:  "export",
			Title: "Your spreadsheet of the " + source.What + " is ready",
			Body: fmt.Sprintf(
				"%d rows. Download it from the page you asked on within the hour.",
				done,
			),
			Link:    source.Page,
			NoEmail: true,
		})
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d rows.", done), nil
}
