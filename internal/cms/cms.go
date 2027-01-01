// Package cms is the public website: pages built from blocks, the links in
// its header and footer, and its pictures.
//
// A page is edited as a draft. Publishing copies the draft to the live page,
// so visitors never see work in progress; an admin previews the draft
// first. Only admins may edit.
package cms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/authz"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/files"
	"github.com/ktarila/go-web-boilerplate/internal/postgres"
	"github.com/ktarila/go-web-boilerplate/internal/store"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Picture is a picture on the website. Pictures are served to anyone who
// has their address, drafts' too: an address cannot be guessed, and a
// picture is made to be shown.
var Picture = files.Kind{
	Name:     "cms_picture",
	What:     "picture",
	Accept:   files.Images,
	MaxBytes: 5 * files.MB,
}

// CMS is the module.
type CMS struct {
	db    *postgres.DB
	files *files.Files
}

// Tables are the module's: who hears of a change, and their names in the audit
// log. Drafts are the admins'; the header and footer are on every page.
var Tables = []domain.Table{
	{Name: "cms_pages", Label: "Web page", Heard: domain.HeardBy(domain.RoleAdmin)},
	{Name: "cms_site", Label: "Header and footer", Heard: domain.Everyone},
}

// New makes the module.
func New(db *postgres.DB, f *files.Files) *CMS {
	return &CMS{db, f}
}

// PageContent is a page as it is written: the draft, or what was published.
type PageContent struct {
	Title string `json:"title"`
	// Description is the summary search engines and shared links show.
	Description string  `json:"description"`
	Blocks      []Block `json:"blocks"`
}

// State is how a page stands: never published, published as it is, or
// published with changes not yet published.
type State string

const (
	Draft     State = "draft"
	Published State = "published"
	Changed   State = "changed"
)

// PageSummary is a page in the list of pages.
type PageSummary struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	State       State      `json:"state" enum:"draft,published,changed"`
	PublishedAt *time.Time `json:"publishedAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// Page is a page for its editor.
type Page struct {
	PageSummary
	Draft PageContent `json:"draft"`
	Can   PageCan     `json:"can"`
}

// PageCan is what the person looking may do to the page.
type PageCan struct {
	Unpublish bool `json:"unpublish"`
	Delete    bool `json:"delete"`
}

// LivePage is a published page, for anyone.
type LivePage struct {
	Slug        string    `json:"slug"`
	PublishedAt time.Time `json:"publishedAt"`
	PageContent
}

func summary(r store.CmsPage) (PageSummary, PageContent, error) {
	var c PageContent
	if err := json.Unmarshal(r.Draft, &c); err != nil {
		return PageSummary{}, c, fmt.Errorf("read page %s: %w", r.ID, err)
	}
	state := Draft
	if r.Published != nil {
		state = Published
		if !bytes.Equal(r.Published, r.Draft) {
			state = Changed
		}
	}
	return PageSummary{
		ID:          r.ID,
		Slug:        r.Slug,
		Title:       c.Title,
		State:       state,
		PublishedAt: r.PublishedAt,
		UpdatedAt:   r.UpdatedAt,
	}, c, nil
}

func (m *CMS) present(ctx context.Context, actor domain.Actor, r store.CmsPage) (Page, error) {
	s, c, err := summary(r)
	return Page{
		PageSummary: s,
		Draft:       c,
		Can: PageCan{
			Unpublish: may.Can(ctx, actor, Unpublish, &r),
			Delete:    may.Can(ctx, actor, Delete, &r),
		},
	}, err
}

// NewPage is what starts a page.
type NewPage struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

// PageChanges is a page's draft, and its address.
type PageChanges struct {
	Slug  string      `json:"slug"`
	Draft PageContent `json:"draft"`
}

func (m *CMS) write(
	ctx context.Context,
	actor domain.Actor,
	id string,
	fn func(*store.Queries, store.CmsPage) (string, error),
) (Page, error) {
	return m.writeChecked(ctx, actor, id, Edit, fn)
}

// writeChecked changes a page, if the voters allow it, and returns the page
// fn names ("" for none).
func (m *CMS) writeChecked(
	ctx context.Context,
	actor domain.Actor,
	id string,
	action authz.Action,
	fn func(*store.Queries, store.CmsPage) (string, error),
) (Page, error) {
	if err := may.Check(ctx, actor, Edit, nil); err != nil {
		return Page{}, err
	}
	var row store.CmsPage
	var after string
	err := m.db.InTx(ctx, actor, func(q *store.Queries) (err error) {
		if id != "" {
			if row, err = q.GetCMSPageForUpdate(ctx, id); err != nil {
				return err
			}
			if err := may.Check(ctx, actor, action, &row); err != nil {
				return err
			}
		}
		if after, err = fn(q, row); err != nil || after == "" {
			return err
		}
		row, err = q.GetCMSPage(ctx, after)
		return err
	})
	if err != nil || after == "" {
		return Page{}, err
	}
	return m.present(ctx, actor, row)
}

// UploadedPicture is a picture, ready to be put on a page.
type UploadedPicture struct {
	ID      string `json:"id"`
	Address string `json:"address"`
}

// check tidies the page and says what is wrong, naming fields as the form
// does: blocks.2.hero.heading.
func (p *PageContent) check(c checker) {
	c.Text("title", &p.Title, validate.Required, validate.Max(120))
	c.Text("description", &p.Description, validate.Max(300))
	c.Count("blocks", len(p.Blocks), 0, 40)
	if p.Blocks == nil {
		p.Blocks = []Block{}
	}
	for i := range p.Blocks {
		p.Blocks[i].check(c.at(fmt.Sprintf("blocks.%d", i)))
	}
}

var (
	slugWords = validate.Matches(
		regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`),
		"Use small letters, numbers and dashes, such as about-us.",
	)
	// The app's own addresses.
	reserved = []string{
		"app", "admin", "api", "login", "forgot-password", "set-password", "preview", "healthz",
		"assets",
	}
)

func notReserved(slug string) string {
	if slices.Contains(reserved, slug) {
		return "The app uses that address. Choose another."
	}
	return ""
}

func checkSlug(c checker, slug string) string {
	slug = strings.Trim(strings.ToLower(strings.TrimSpace(slug)), "/")
	c.Text("slug", &slug, validate.Required, validate.Max(60), slugWords, notReserved)
	return slug
}

// slugFree is a rule that needs the database, so it runs inside the
// transaction that saves the page: Symfony's UniqueEntity. The unique
// constraint on cms_pages.slug has the last word.
func slugFree(ctx context.Context, q *store.Queries, c checker, slug, id string) error {
	if slug == "" || c.Has("slug") {
		return nil
	}
	if id == "" {
		id = "00000000-0000-0000-0000-000000000000"
	}
	taken, err := q.CMSSlugTaken(ctx, store.CMSSlugTakenParams{Slug: slug, ID: id})
	if taken {
		c.Add("slug", "Another page has that address.")
	}
	return err
}

var pictureInText = regexp.MustCompile(
	`/api/v1/site/pictures/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`,
)

// pictures is every picture a page shows, once each.
func pictures(content []byte) []string {
	out := []string{}
	for _, m := range pictureInText.FindAllSubmatch(content, -1) {
		if id := string(m[1]); !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func by(actor domain.Actor) *string {
	if actor.UserID == "" {
		return nil
	}
	return &actor.UserID
}
