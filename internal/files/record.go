package files

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/store"
)

// Keep makes a record's files of a kind the ones with these ids, in that order: it
// attaches the new ones, and removes those left out. The record must be locked, or new.
//
// It returns what the files are, as JSON for a column of the record. A list then shows
// them without another query, and the audit log says when they change.
func Keep(
	ctx context.Context,
	q *store.Queries,
	actor domain.Actor,
	kind Kind,
	ownerID string,
	ids []string,
) ([]byte, error) {
	rows, err := q.ListFilesOf(ctx, store.ListFilesOfParams{Kind: kind.Name, OwnerID: &ownerID})
	if err != nil {
		return nil, err
	}
	had := map[string]store.File{}
	for _, row := range rows {
		had[row.ID] = row
	}

	kept, seen := []File{}, map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		row, there := had[id]
		if !there {
			if err := Attach(ctx, q, actor, kind, id, ownerID); err != nil {
				return nil, err
			}
			// In a loop: a form has a few files, and each is attached by itself.
			if row, err = q.GetFile(ctx, id); err != nil {
				return nil, err
			}
		}
		kept = append(kept, present(row))
	}
	for id := range had {
		if !seen[id] {
			if err := Remove(ctx, q, id); err != nil {
				return nil, err
			}
		}
	}
	return json.Marshal(kept)
}

// Kept is the files in a column that Keep made.
func Kept(column []byte) []File {
	out := []File{}
	// Only Keep writes the column, so there is nothing else for it to be.
	_ = json.Unmarshal(column, &out)
	return out
}

// RemoveAll forgets every file of a record that is being deleted.
func RemoveAll(ctx context.Context, q *store.Queries, ownerID string) error {
	return q.DeleteFilesOf(ctx, &ownerID)
}

// OpenOf reads a file of a record, if it is that record's and of one of these kinds.
// The caller has already decided that the person may see the record.
func (f *Files) OpenOf(
	ctx context.Context,
	ownerID, id string,
	kinds ...Kind,
) (io.ReadCloser, File, error) {
	for _, kind := range kinds {
		r, file, owner, err := f.Open(ctx, kind, id)
		if errors.Is(err, domain.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, File{}, err
		}
		if owner == "" || owner != ownerID {
			_ = r.Close()
			break
		}
		return r, file, nil
	}
	return nil, File{}, domain.ErrNotFound
}
