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
	"maps"
	"strconv"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/notify"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
)

// File is what a finished export is kept as.
var File = files.Kind{
	Name:     "export",
	What:     "spreadsheet",
	Accept:   files.Sheet,
	MaxBytes: 200 * files.MB,
}

// The jobs.
const (
	BuildJob = "exports.build"
	CleanJob = "exports.clean"
)

// LinkLasts is how long the link to a finished export works.
const LinkLasts = time.Hour

// Filters narrow a list, as its page does. A blank one does not narrow it.
type Filters = domain.Filters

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
	// Filters are those the list understands. Asking for another is refused, so
	// that no spreadsheet holds more than was meant.
	Filters []domain.Filter
	// Rows writes the list as the filters narrow it.
	Rows func(ctx context.Context, actor domain.Actor, f Filters, write Write) error
}

// List is a source whose rows come from a module's own list action, read with
// the same Search S as its page is.
func List[S, T any](
	s Source,
	list func(context.Context, domain.Actor, S) (domain.Page[T], error),
	cells func(T) []string,
) Source {
	s.Filters = domain.FiltersOf[S]()
	s.Rows = func(ctx context.Context, actor domain.Actor, asked Filters, write Write) error {
		f := Filters{}
		maps.Copy(f, asked)
		f["size"] = strconv.Itoa(domain.MaxPageSize)
		for n := 1; ; n++ {
			f["page"] = strconv.Itoa(n)
			page, err := list(ctx, actor, domain.ReadFilters[S](f))
			if err != nil {
				return err
			}
			for _, item := range page.Items {
				if err := write(int(page.Total), cells(item)...); err != nil {
					return err
				}
			}
			if len(page.Items) < domain.MaxPageSize {
				return nil
			}
		}
	}
	return s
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

// Tables are the module's. A spreadsheet is heard of by the person it is for, and nobody else.
var Tables = []domain.Table{
	{Name: "exports", Label: "Spreadsheet", Heard: domain.Nobody.AndOwner("exports")},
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

// Day is a time as a spreadsheet says it, in domain.Zone; blank for none.
func Day(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.In(domain.Zone).Format("2006-01-02 15:04")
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
