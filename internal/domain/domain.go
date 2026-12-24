// Package domain is the vocabulary every other package shares. It imports
// nothing from the rest of the application.
package domain

import (
	"errors"
	"sort"
	"strings"
	"time"
	_ "time/tzdata" // the server may have no time zones of its own

	"github.com/google/uuid"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrInvalidInput    = errors.New("invalid input")
	ErrForbidden       = errors.New("forbidden")
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrTooMany         = errors.New("too many tries")
)

// RuleError is a business rule refusing a request, in words meant for the
// person who made it.
type RuleError struct{ Message string }

func (e *RuleError) Error() string { return e.Message }

// Rule is a RuleError.
func Rule(message string) error { return &RuleError{message} }

// FieldErrors is what is wrong with a form: a message for each field.
type FieldErrors map[string]string

func (f FieldErrors) Error() string {
	parts := make([]string, 0, len(f))
	for field, message := range f {
		parts = append(parts, field+": "+message)
	}
	sort.Strings(parts)
	return strings.Join(parts, "; ")
}

// Err is the errors as an error, or nil when there are none.
func (f FieldErrors) Err() error {
	if len(f) == 0 {
		return nil
	}
	return f
}

// PageSize is how many rows a page of a list holds, unless asked for another.
const PageSize = 25

// Page is one page of a list.
type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

// NewPage is the page p asked for, of total rows.
func NewPage[T any](items []T, total int64, p Paging) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total, Page: max(p.Page, 1), Size: int(p.Limit())}
}

// MaxPageSize is the most rows a page can be asked to hold.
const MaxPageSize = 100

// Paging is which page of a list, and in what order. The zero value is the
// first page in the list's usual order.
type Paging struct {
	Page int `query:"page"` // counted from 1
	Size int `query:"size"` // from 1 to MaxPageSize; anything else is PageSize
	// Sort is a column, or "-" and a column for the other way round. Each
	// list's query has its own; one it does not know changes nothing.
	Sort string `query:"sort"`
}

// Limit is how many rows to fetch.
func (p Paging) Limit() int32 {
	if p.Size >= 1 && p.Size <= MaxPageSize {
		return int32(p.Size)
	}
	return PageSize
}

// Offset is how many rows come before the page.
func (p Paging) Offset() int32 { return int32(min(max(p.Page, 1), 1_000_000)-1) * p.Limit() }

// Zone is the time zone of anything said to a person: emails, spreadsheets, the
// hour a nightly job runs. config.Load sets it from APP_TIMEZONE, once, before
// anything else starts. Times are stored and sent as moments, whatever it is.
var Zone = time.UTC

// NewID returns a time-ordered id, so rows insert in index order.
func NewID() string { return uuid.Must(uuid.NewV7()).String() }

// IsID reports whether s is an id, as NewID makes.
func IsID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil && len(s) == 36
}
