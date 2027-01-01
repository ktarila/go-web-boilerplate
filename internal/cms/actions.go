package cms

// The module's actions: what the web server, the command line and the
// app ask of it.

import (
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/jackc/pgx/v5"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Pages is every page, the home page first.
func (m *CMS) Pages(ctx context.Context, actor domain.Actor) ([]PageSummary, error) {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return nil, err
	}
	var out []PageSummary
	err := m.db.Read(ctx, func(q *store.Queries) error {
		rows, err := q.ListCMSPages(ctx)
		for _, r := range rows {
			s, _, err := summary(r)
			if err != nil {
				return err
			}
			out = append(out, s)
		}
		return err
	})
	return out, err
}

// Page is one page, with its draft.
func (m *CMS) Page(ctx context.Context, actor domain.Actor, id string) (Page, error) {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return Page{}, err
	}
	var row store.CmsPage
	err := m.db.Read(ctx, func(q *store.Queries) (err error) {
		row, err = q.GetCMSPage(ctx, id)
		return err
	})
	if err != nil {
		return Page{}, err
	}
	return m.present(ctx, actor, row)
}

// Create starts a page, as a draft.
func (m *CMS) Create(ctx context.Context, actor domain.Actor, in NewPage) (Page, error) {
	c := newChecker()
	c.Text("title", &in.Title, validate.Required, validate.Max(120))
	in.Slug = checkSlug(c, in.Slug)
	content := PageContent{Title: in.Title, Blocks: []Block{}}
	return m.write(ctx, actor, "", func(q *store.Queries, _ store.CmsPage) (string, error) {
		if err := slugFree(ctx, q, c, in.Slug, ""); err != nil {
			return "", err
		}
		if err := c.Err(); err != nil {
			return "", err
		}
		id := domain.NewID()
		draft, err := json.Marshal(content)
		if err != nil {
			return "", err
		}
		return id, q.InsertCMSPage(ctx, store.InsertCMSPageParams{
			ID:        id,
			Slug:      in.Slug,
			Draft:     draft,
			UpdatedBy: by(actor),
		})
	})
}

// Save replaces a page's draft. The live page stays as it is until Publish.
func (m *CMS) Save(
	ctx context.Context,
	actor domain.Actor,
	id string,
	in PageChanges,
) (Page, error) {
	c := newChecker()
	in.Draft.check(c)
	return m.write(ctx, actor, id, func(q *store.Queries, row store.CmsPage) (string, error) {
		if row.Slug == "" {
			in.Slug = "" // the home page stays at /
		} else {
			in.Slug = checkSlug(c, in.Slug)
			if err := slugFree(ctx, q, c, in.Slug, id); err != nil {
				return "", err
			}
		}
		if err := c.Err(); err != nil {
			return "", err
		}
		draft, err := json.Marshal(in.Draft)
		if err != nil {
			return "", err
		}
		// Pictures uploaded for this page become its own, so they are kept.
		for _, pic := range pictures(draft) {
			if err := files.Attach(ctx, q, actor, Picture, pic, id); err != nil && !errors.Is(err, files.ErrNotYours) {
				return "", err
			}
		}
		return id, q.SaveCMSDraft(ctx, store.SaveCMSDraftParams{
			ID:        id,
			Slug:      in.Slug,
			Draft:     draft,
			UpdatedBy: by(actor),
		})
	})
}

// Publish puts the draft live.
func (m *CMS) Publish(ctx context.Context, actor domain.Actor, id string) (Page, error) {
	return m.write(ctx, actor, id, func(q *store.Queries, row store.CmsPage) (string, error) {
		return id, q.PublishCMSPage(ctx, store.PublishCMSPageParams{
			ID:        id,
			Files:     pictures(row.Draft),
			UpdatedBy: by(actor),
		})
	})
}

// Unpublish takes a page off the website. Its draft stays.
func (m *CMS) Unpublish(ctx context.Context, actor domain.Actor, id string) (Page, error) {
	return m.writeChecked(
		ctx,
		actor,
		id,
		Unpublish,
		func(q *store.Queries, _ store.CmsPage) (string, error) {
			return id, q.UnpublishCMSPage(ctx, store.UnpublishCMSPageParams{
				ID:        id,
				UpdatedBy: by(actor),
			})
		},
	)
}

// Discard throws the draft's changes away, back to what is published.
func (m *CMS) Discard(ctx context.Context, actor domain.Actor, id string) (Page, error) {
	return m.write(ctx, actor, id, func(q *store.Queries, row store.CmsPage) (string, error) {
		if row.Published == nil {
			return "", domain.Rule(
				"It has never been published, so there is nothing to go back to.",
			)
		}
		return id, q.SaveCMSDraft(ctx, store.SaveCMSDraftParams{
			ID:        id,
			Slug:      row.Slug,
			Draft:     row.Published,
			UpdatedBy: by(actor),
		})
	})
}

// Delete removes a page, and takes it off the website.
func (m *CMS) Delete(ctx context.Context, actor domain.Actor, id string) error {
	_, err := m.writeChecked(
		ctx,
		actor,
		id,
		Delete,
		func(q *store.Queries, _ store.CmsPage) (string, error) {
			return "", q.DeleteCMSPage(ctx, id)
		},
	)
	return err
}

// Published is the live page at an address: "" for the home page.
func (m *CMS) Published(ctx context.Context, slug string) (LivePage, error) {
	var out LivePage
	err := m.db.Read(ctx, func(q *store.Queries) error {
		r, err := q.GetPublishedCMSPage(ctx, slug)
		if err != nil {
			return err
		}
		out.Slug = r.Slug
		if r.PublishedAt != nil {
			out.PublishedAt = *r.PublishedAt
		}
		return json.Unmarshal(r.Published, &out.PageContent)
	})
	return out, err
}

// Upload keeps a picture for a page. It belongs to the page once the page
// that shows it is saved; until then it is kept for a day.
func (m *CMS) Upload(
	ctx context.Context,
	actor domain.Actor,
	name string,
	r io.Reader,
) (UploadedPicture, error) {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return UploadedPicture{}, err
	}
	f, err := m.files.Upload(ctx, actor, Picture, name, r)
	return UploadedPicture{ID: f.ID, Address: "/api/v1/site/pictures/" + f.ID}, err
}

// OpenPicture reads a picture, for anyone.
func (m *CMS) OpenPicture(ctx context.Context, id string) (io.ReadCloser, files.File, error) {
	r, f, _, err := m.files.Open(ctx, Picture, id)
	return r, f, err
}

// Seed adds a published home page, a draft About page, and the header
// and footer, where they are missing. It reports whether it added anything.
func (m *CMS) Seed(ctx context.Context, actor domain.Actor) (bool, error) {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return false, err
	}
	added := false
	err := m.db.InTx(ctx, actor, func(q *store.Queries) error {
		if _, err := q.GetCMSSite(ctx); errors.Is(err, pgx.ErrNoRows) {
			raw, _ := json.Marshal(site())
			if err := q.SaveCMSSite(ctx, store.SaveCMSSiteParams{Content: raw, UpdatedBy: by(actor)}); err != nil {
				return err
			}
			added = true
		} else if err != nil {
			return err
		}
		pages, err := q.ListCMSPages(ctx)
		if err != nil {
			return err
		}
		has := map[string]bool{}
		for _, p := range pages {
			has[p.Slug] = true
		}
		// The home page published; the About page a draft, to finish first.
		for _, s := range []struct {
			slug    string
			content PageContent
			publish bool
		}{{"", home(), true}, {"about", about(), false}} {
			if has[s.slug] {
				continue
			}
			page := s.content
			c := newChecker()
			page.check(c)
			if err := c.Err(); err != nil {
				return err
			}
			id := domain.NewID()
			draft, _ := json.Marshal(page)
			if err := q.InsertCMSPage(ctx, store.InsertCMSPageParams{
				ID:        id,
				Slug:      s.slug,
				Draft:     draft,
				UpdatedBy: by(actor),
			}); err != nil {
				return err
			}
			added = true
			if s.publish {
				if err := q.PublishCMSPage(ctx, store.PublishCMSPageParams{
					ID:        id,
					Files:     []string{},
					UpdatedBy: by(actor),
				}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return added, err
}

// ResetHome puts the built-in home page, header and footer in place of the
// current ones, and publishes it. Only the home page and the site's links are
// touched: other pages stay as they are. The old home page is kept in the audit log.
func (m *CMS) ResetHome(ctx context.Context, actor domain.Actor) error {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return err
	}
	page := home()
	c := newChecker()
	page.check(c)
	if err := c.Err(); err != nil {
		return err
	}
	draft, _ := json.Marshal(page)
	links, _ := json.Marshal(site())
	return m.db.InTx(ctx, actor, func(q *store.Queries) error {
		if err := q.SaveCMSSite(ctx, store.SaveCMSSiteParams{Content: links, UpdatedBy: by(actor)}); err != nil {
			return err
		}
		pages, err := q.ListCMSPages(ctx)
		if err != nil {
			return err
		}
		id := ""
		for _, p := range pages {
			if p.Slug == "" {
				id = p.ID
			}
		}
		if id == "" {
			id = domain.NewID()
			if err := q.InsertCMSPage(ctx, store.InsertCMSPageParams{
				ID:        id,
				Slug:      "",
				Draft:     draft,
				UpdatedBy: by(actor),
			}); err != nil {
				return err
			}
		} else if err := q.SaveCMSDraft(ctx, store.SaveCMSDraftParams{
			ID:        id,
			Slug:      "",
			Draft:     draft,
			UpdatedBy: by(actor),
		}); err != nil {
			return err
		}
		return q.PublishCMSPage(ctx, store.PublishCMSPageParams{
			ID:        id,
			Files:     []string{},
			UpdatedBy: by(actor),
		})
	})
}

// Site is the header, footer and note, for anyone.
func (m *CMS) Site(ctx context.Context) (Site, error) {
	out := Site{Header: []SiteLink{}, Footer: []SiteLink{}}
	err := m.db.Read(ctx, func(q *store.Queries) error {
		raw, err := q.GetCMSSite(ctx)
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, &out)
	})
	if errors.Is(err, domain.ErrNotFound) {
		err = nil
	}
	return out, err
}

// SaveSite replaces the header, footer and note.
func (m *CMS) SaveSite(ctx context.Context, actor domain.Actor, in Site) (Site, error) {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return Site{}, err
	}
	if in.Header == nil {
		in.Header = []SiteLink{}
	}
	if in.Footer == nil {
		in.Footer = []SiteLink{}
	}
	c := newChecker()
	in.check(c)
	if err := c.Err(); err != nil {
		return Site{}, err
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return Site{}, err
	}
	err = m.db.InTx(ctx, actor, func(q *store.Queries) error {
		return q.SaveCMSSite(ctx, store.SaveCMSSiteParams{Content: raw, UpdatedBy: by(actor)})
	})
	return in, err
}
