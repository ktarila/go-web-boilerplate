// Package exports makes spreadsheets in the background. Asking is quick: it
// queues a job and answers at once. The job reads as much as it needs, writes
// the file, and tells the person; the page, listening for live news, shows it
// done with a link that works for a while.
//
// What can be exported is given by sources. Each module says which of its
// lists it offers, and reads them with its own list actions, so a spreadsheet
// holds what the person's page holds and nothing they may not see.
package exports

import (
	"context"
	"errors"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
)

// File is what a finished export is kept as.
var File = files.Kind{Name: "export", What: "spreadsheet", Accept: files.Sheet, MaxBytes: 200 * files.MB}

// The jobs.
const (
	BuildJob = "exports.build"
	CleanJob = "exports.clean"
)

// LinkLasts is how long the link to a finished export works.
const LinkLasts = time.Hour

// Filters narrow a list, named as they are in its page's address. A blank one does not narrow it.
type Filters map[string]string

// Column is a column of a spreadsheet, and its width in characters.
type Column struct {
	Head  string
	Width int
}

// Write adds a row. total is how many rows there will be, for showing how far
// it has got.
type Write func(total int, cells ...string) error

// Source is a list that can be exported.
type Source struct {
	// Kind names it to the page, and in the file's name.
	Kind string
	// What it is called in a sentence, such as "tickets".
	What string
	// Page is where in the app the spreadsheet is downloaded.
	Page    string
	Columns []Column
	// May says whether the person may see the list.
	May func(domain.Actor) bool
	// Rows writes the list as the filters narrow it.
	Rows func(ctx context.Context, actor domain.Actor, f Filters, write Write) error
}

// Actors says who a user is now: a job acts as the person who asked.
type Actors func(ctx context.Context, userID string) (domain.Actor, error)

// errFull stops a source once the sheet can hold no more.
var errFull = errors.New("the sheet is full")

// Exports makes and keeps them.
type Exports struct {
	db      *postgres.DB
	files   *files.Files
	notify  *notify.Notifier
	actors  Actors
	sources map[string]Source
}

// New makes exports kept as files, announced by notifier, and offering the audit log.
func New(db *postgres.DB, f *files.Files, n *notify.Notifier, actors Actors) *Exports {
	e := &Exports{db: db, files: f, notify: n, actors: actors, sources: map[string]Source{}}
	e.Add(e.audit())
	return e
}

// Add offers more lists. Call it before the app starts.
func (e *Exports) Add(sources ...Source) {
	for _, s := range sources {
		e.sources[s.Kind] = s
	}
}

// Pages writes a paged list, a page at a time.
func Pages[T any](write Write, list func(domain.Paging) (domain.Page[T], error), cells func(T) []string) error {
	p := domain.Paging{Page: 1, Size: domain.PageSizes[len(domain.PageSizes)-1]}
	for ; ; p.Page++ {
		page, err := list(p)
		if err != nil {
			return err
		}
		for _, item := range page.Items {
			if err := write(int(page.Total), cells(item)...); err != nil {
				return err
			}
		}
		if len(page.Items) < p.Size {
			return nil
		}
	}
}

// All writes a list that is read whole, keeping the rows keep says to. A nil keep keeps all.
func All[T any](write Write, items []T, keep func(T) bool, cells func(T) []string) error {
	kept := items
	if keep != nil {
		kept = nil
		for _, item := range items {
			if keep(item) {
				kept = append(kept, item)
			}
		}
	}
	for _, item := range kept {
		if err := write(len(kept), cells(item)...); err != nil {
			return err
		}
	}
	return nil
}

// Day is a time as a spreadsheet says it, in domain.Zone; blank for none.
func Day(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.In(domain.Zone).Format("2006-01-02 15:04")
}

// InRange says whether a day, or a time, falls within the filters' "from" and
// "to" days, both included. A blank end is open.
func InRange(date string, f Filters) bool {
	if f["from"] == "" && f["to"] == "" {
		return true
	}
	if len(date) < len(time.DateOnly) {
		return false
	}
	day := date[:len(time.DateOnly)]
	return (f["from"] == "" || day >= f["from"]) && (f["to"] == "" || day <= f["to"])
}

// Export is one, as its owner's page shows it.
type Export struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Status is of the job making it.
	Status    string     `json:"status" enum:"queued,running,succeeded,failed"`
	Progress  int        `json:"progress"`
	Total     int        `json:"total"`
	Rows      int        `json:"rows"`
	FileName  string     `json:"fileName"`
	Size      int64      `json:"size"`
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt"`
	// Ready: done, and the link still works.
	Ready bool   `json:"ready"`
	Error string `json:"error"`
}

// Request is what is asked to be exported.
type Request struct {
	Kind    string  `json:"kind"`
	Filters Filters `json:"filters"`
}
