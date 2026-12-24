// Package files keeps uploaded files: the bytes in the bucket, and a row
// saying what each is. It asks nobody's permission. Each module owns its kinds
// of file and opens them only after its own voter agrees; the API never
// serves a file by id alone.
//
// An upload waits, unattached, until its uploader saves the record it belongs
// to, which attaches it in the same transaction. Uploads never attached, and
// files whose row has gone, are swept away after a day.
package files

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/storage"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Accept is what a kind of file may be. Combine them with |.
type Accept uint8

const (
	Images Accept = 1 << iota // PNG, JPEG, GIF or WebP; never SVG, which can hold a script
	PDF
	Sheet // an .xlsx spreadsheet, which is a zip
)

func (a Accept) words() string {
	var out []string
	if a&Images != 0 {
		out = append(out, "a PNG, JPEG, GIF or WebP picture")
	}
	if a&PDF != 0 {
		out = append(out, "a PDF")
	}
	if a&Sheet != 0 {
		out = append(out, "a spreadsheet")
	}
	return strings.Join(out, " or ")
}

// Kind is one kind of file, which one module owns.
type Kind struct {
	Name     string // in the database and the bucket: cms_image
	What     string // in messages: picture
	Accept   Accept
	MaxBytes int64
}

// SheetType is the content type of an .xlsx spreadsheet.
const SheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// MB is a megabyte.
const MB = 1 << 20

// File is what is known about a file.
type File struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ContentType string    `json:"contentType"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"createdAt"`
}

func present(r store.File) File {
	return File{
		ID:          r.ID,
		Name:        r.Name,
		ContentType: r.ContentType,
		Size:        r.Size,
		CreatedAt:   r.CreatedAt,
	}
}

// Files is the module.
type Files struct {
	db    *postgres.DB
	store storage.Store
}

// New keeps files in st.
func New(db *postgres.DB, st storage.Store) *Files { return &Files{db, st} }

func key(kind, id string) string { return kind + "/" + id }

// ErrNotYours is an upload that cannot be attached: not of this kind, not
// uploaded by this person, attached already, or not there at all.
var ErrNotYours = domain.Rule("That upload cannot be used here. Upload the file again.")

// Attach gives an upload to the record it is for, in the caller's transaction.
func Attach(
	ctx context.Context,
	q *store.Queries,
	actor domain.Actor,
	kind Kind,
	id, ownerID string,
) error {
	var by *string
	if actor.UserID != "" {
		by = &actor.UserID
	}
	n, err := q.AttachFile(ctx, store.AttachFileParams{
		ID:         id,
		Kind:       kind.Name,
		OwnerID:    &ownerID,
		UploadedBy: by,
	})
	if errors.Is(postgres.Translate(err), domain.ErrNotFound) || (err == nil && n == 0) {
		return ErrNotYours
	}
	return err
}

// Remove forgets a file, in the caller's transaction. The sweep removes its
// bytes, so a rolled-back removal loses nothing.
func Remove(ctx context.Context, q *store.Queries, id string) error { return q.DeleteFile(ctx, id) }

// Abandoned is how long an upload may wait to be attached, and how old bytes
// without a row must be before the sweep removes them, so that it never
// catches an upload between its bytes and its row.
const Abandoned = 24 * time.Hour

var pictures = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/gif":  true,
	"image/webp": true,
}

func sniff(data []byte, accept Accept) (string, bool) {
	if accept&PDF != 0 && bytes.HasPrefix(data, []byte("%PDF-")) {
		return "application/pdf", true
	}
	if accept&Sheet != 0 && bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return SheetType, true
	}
	if ct := http.DetectContentType(data); accept&Images != 0 && pictures[ct] {
		return ct, true
	}
	return "", false
}

// cleanName keeps the uploader's name for the file, without folders or
// characters that could break a download's header.
func cleanName(name, fallback string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(
		func(r rune) rune {
			if unicode.IsControl(r) || r == '"' {
				return -1
			}
			return r
		},
		strings.TrimSpace(name),
	)
	if r := []rune(name); len(r) > 120 {
		name = string(r[len(r)-120:])
	}
	if name == "" || name == "." || name == ".." {
		return fallback
	}
	return name
}
