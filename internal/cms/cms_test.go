package cms_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/apptest"
	"github.com/ktarila/go-web-boilerplate/internal/cms"
	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

var png = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)

func text(html string) cms.Block {
	return cms.Block{Type: "text", Text: &cms.TextBlock{HTML: html}}
}

func TestADraftIsNotPublicUntilItIsPublished(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	a.User("chidi@example.com", domain.RoleAdmin)
	_, admin := a.SignIn("chidi@example.com")

	p, err := a.CMS.Create(ctx, admin, cms.NewPage{Title: "How to order", Slug: "How-To-Order"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Slug != "how-to-order" || p.State != cms.Draft {
		t.Errorf("started as %+v", p.PageSummary)
	}
	if _, err := a.CMS.Published(ctx, "how-to-order"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("a new page is public: %v", err)
	}

	first := cms.PageChanges{
		Slug: "how-to-order",
		Draft: cms.PageContent{
			Title:  "How to order",
			Blocks: []cms.Block{text(`<p>Register first.</p><script>alert(1)</script>`)},
		},
	}
	if p, err = a.CMS.Save(ctx, admin, p.ID, first); err != nil {
		t.Fatal(err)
	}
	if got := p.Draft.Blocks[0].Text.HTML; got != "<p>Register first.</p>" {
		t.Errorf("saved as %q", got)
	}
	if p, err = a.CMS.Publish(ctx, admin, p.ID); err != nil || p.State != cms.Published {
		t.Fatalf("published: %+v, %v", p.PageSummary, err)
	}

	// A change is a draft, and the live page stays as it was.
	first.Draft.Blocks = []cms.Block{text("<p>Register, then order.</p>")}
	if p, err = a.CMS.Save(ctx, admin, p.ID, first); err != nil || p.State != cms.Changed {
		t.Fatalf("changed: %+v, %v", p.PageSummary, err)
	}
	live, err := a.CMS.Published(ctx, "how-to-order")
	if err != nil || live.Blocks[0].Text.HTML != "<p>Register first.</p>" {
		t.Errorf("live: %+v, %v", live, err)
	}
	if p, err = a.CMS.Discard(ctx, admin, p.ID); err != nil ||
		p.State != cms.Published ||
		p.Draft.Blocks[0].Text.HTML != "<p>Register first.</p>" {
		t.Errorf("discarded: %+v, %v", p, err)
	}

	if p, err = a.CMS.Unpublish(ctx, admin, p.ID); err != nil || p.State != cms.Draft {
		t.Fatalf("unpublished: %+v, %v", p.PageSummary, err)
	}
	if _, err := a.CMS.Published(ctx, "how-to-order"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("an unpublished page is public: %v", err)
	}
}

func TestOnlyEditorsAndAdminsMayEdit(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	a.User("musa@example.com", domain.RoleUser)
	a.User("amina@example.com", domain.RoleAdmin)
	_, user := a.SignIn("musa@example.com")
	_, admin := a.SignIn("amina@example.com")

	if _, err := a.CMS.Create(ctx, user, cms.NewPage{
		Title: "Mine",
		Slug:  "mine",
	}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a user made a page: %v", err)
	}
	if _, err := a.CMS.Pages(ctx, user); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a user saw the drafts: %v", err)
	}
	if _, err := a.CMS.SaveSite(ctx, user, cms.Site{}); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a user changed the footer: %v", err)
	}
	if _, err := a.CMS.Upload(ctx, user, "a.png", bytes.NewReader(png)); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("a user uploaded a picture: %v", err)
	}
	if _, err := a.CMS.Create(ctx, admin, cms.NewPage{Title: "About", Slug: "about"}); err != nil {
		t.Errorf("an admin could not: %v", err)
	}
}

func TestTheHomePageStays(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	if added, err := a.CMS.Seed(ctx, apptest.Admin); err != nil || !added {
		t.Fatalf("seeded: %v, %v", added, err)
	}
	if added, err := a.CMS.Seed(ctx, apptest.Admin); err != nil || added {
		t.Fatalf("seeded twice: %v, %v", added, err)
	}
	home, err := a.CMS.Published(ctx, "")
	if err != nil || home.Blocks[0].Type != "hero" {
		t.Fatalf("home: %+v, %v", home, err)
	}
	pages, err := a.CMS.Pages(ctx, apptest.Admin)
	if err != nil || len(pages) != 2 || pages[1].Slug != "about" || pages[1].State != cms.Draft {
		t.Fatalf("pages: %+v, %v", pages, err)
	}
	if _, err := a.CMS.Published(ctx, "about"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("the draft is public: %v", err)
	}
	id := pages[0].ID
	p, err := a.CMS.Page(ctx, apptest.Admin, id)
	if err != nil || p.Can.Delete || p.Can.Unpublish {
		t.Errorf("home may be removed: %+v, %v", p.Can, err)
	}
	if err := a.CMS.Delete(ctx, apptest.Admin, id); err == nil || err.Error() != "The home page cannot be deleted." {
		t.Errorf("deleted: %v", err)
	}
	if _, err := a.CMS.Unpublish(ctx, apptest.Admin, id); err == nil {
		t.Error("unpublished")
	}
	// Its address cannot change either.
	if p, err = a.CMS.Save(ctx, apptest.Admin, id, cms.PageChanges{
		Slug:  "elsewhere",
		Draft: p.Draft,
	}); err != nil || p.Slug != "" {
		t.Errorf("moved: %q, %v", p.Slug, err)
	}
}

func TestWhatIsWrongIsSaidFieldByField(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	p, err := a.CMS.Create(ctx, apptest.Admin, cms.NewPage{Title: "About", Slug: "about"})
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"admin", "two words", ""} {
		_, err := a.CMS.Create(ctx, apptest.Admin, cms.NewPage{Title: "x", Slug: slug})
		var fields domain.FieldErrors
		if !errors.As(err, &fields) || fields["slug"] == "" {
			t.Errorf("%q: %v", slug, err)
		}
	}
	_, err = a.CMS.Create(ctx, apptest.Admin, cms.NewPage{Title: "Again", Slug: "about"})
	var fields domain.FieldErrors
	if !errors.As(err, &fields) || fields["slug"] != "Another page has that address." {
		t.Errorf("same address: %v", err)
	}

	_, err = a.CMS.Save(ctx, apptest.Admin, p.ID, cms.PageChanges{
		Slug: "about",
		Draft: cms.PageContent{
			Title: "About",
			Blocks: []cms.Block{
				{
					Type: "hero",
					Hero: &cms.HeroBlock{
						Heading: "",
						Visual:  "picture",
						Primary: &cms.SiteLink{Label: "Go", Href: "javascript:alert(1)"},
					},
				},
				{Type: "faq", FAQ: &cms.FAQBlock{Heading: "Questions"}},
				{Type: "stats", Hero: &cms.HeroBlock{}},
			},
		},
	})
	fields = nil
	if !errors.As(err, &fields) {
		t.Fatalf("saved: %v", err)
	}
	for _, k := range []string{
		"blocks.0.hero.heading",
		"blocks.0.hero.primary.href",
		"blocks.0.hero.picture",
		"blocks.0.hero.alt",
		"blocks.1.faq.items",
		"blocks.2.type",
	} {
		if fields[k] == "" {
			t.Errorf("nothing said of %s: %v", k, fields)
		}
	}
}

func TestAPictureBelongsToThePageThatShowsIt(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	up, err := a.CMS.Upload(ctx, apptest.Admin, "site.png", bytes.NewReader(png))
	if err != nil {
		t.Fatal(err)
	}
	p, err := a.CMS.Create(ctx, apptest.Admin, cms.NewPage{Title: "About", Slug: "about"})
	if err != nil {
		t.Fatal(err)
	}
	hero := cms.Block{
		Type: "hero",
		Hero: &cms.HeroBlock{
			Heading: "About us",
			Visual:  "picture",
			Picture: up.Address,
			Alt:     "Our building",
		},
	}
	if _, err := a.CMS.Save(ctx, apptest.Admin, p.ID, cms.PageChanges{
		Slug:  "about",
		Draft: cms.PageContent{Title: "About", Blocks: []cms.Block{hero}},
	}); err != nil {
		t.Fatal(err)
	}
	if owner := apptest.One[string](a, `SELECT owner_id::text FROM files WHERE id = $1`, up.ID); owner != p.ID {
		t.Errorf("owned by %q", owner)
	}
	if _, err := a.CMS.Publish(ctx, apptest.Admin, p.ID); err != nil {
		t.Fatal(err)
	}
	if shown := apptest.One[[]string](
		a,
		`SELECT published_files::text[] FROM cms_pages WHERE id = $1`,
		p.ID,
	); len(shown) != 1 || shown[0] != up.ID {
		t.Errorf("published pictures: %v", shown)
	}
	r, f, err := a.CMS.OpenPicture(ctx, up.ID)
	if err != nil || f.ContentType != "image/png" {
		t.Fatalf("opened: %+v, %v", f, err)
	}
	_ = r.Close()
}

func TestTheFooterIsChecked(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	site, err := a.CMS.Site(ctx)
	if err != nil || site.Header == nil || len(site.Footer) != 0 {
		t.Fatalf("before any: %+v, %v", site, err)
	}
	_, err = a.CMS.SaveSite(ctx, apptest.Admin, cms.Site{
		Footer: []cms.SiteLink{{Label: "Help", Href: "ftp://help"}},
	})
	var fields domain.FieldErrors
	if !errors.As(err, &fields) || fields["footer.0.href"] == "" {
		t.Errorf("a bad link: %v", err)
	}
	want := cms.Site{
		Header: []cms.SiteLink{{Label: "How to order", Href: "/how-to-order"}},
		Footer: []cms.SiteLink{{Label: "Help", Href: "https://help.example"}},
		Note:   "Hello",
	}
	if _, err := a.CMS.SaveSite(ctx, apptest.Admin, want); err != nil {
		t.Fatal(err)
	}
	if site, err = a.CMS.Site(ctx); err != nil || site.Header[0] != want.Header[0] || site.Note != "Hello" {
		t.Errorf("saved: %+v, %v", site, err)
	}

	// A request that leaves the links out is refused, and one that says "none" is not.
	_, err = a.CMS.SaveSite(ctx, apptest.Admin, cms.Site{})
	if !errors.As(err, &fields) || fields["header"] == "" || fields["footer"] == "" {
		t.Errorf("nothing sent: %v", err)
	}
	if site, err = a.CMS.Site(ctx); err != nil || len(site.Header) != 1 || len(site.Footer) != 1 {
		t.Errorf("after nothing sent: %+v, %v", site, err)
	}
	none := cms.Site{Header: []cms.SiteLink{}, Footer: []cms.SiteLink{}}
	if _, err := a.CMS.SaveSite(ctx, apptest.Admin, none); err != nil {
		t.Errorf("no links: %v", err)
	}
}

func TestTheLandingBlocksAreCheckedAndTheHomeCanBeReset(t *testing.T) {
	a := apptest.New(t)
	ctx := t.Context()
	if _, err := a.CMS.Seed(ctx, apptest.Admin); err != nil {
		t.Fatal(err)
	}
	pages, _ := a.CMS.Pages(ctx, apptest.Admin)
	home, err := a.CMS.Page(ctx, apptest.Admin, pages[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	types := []string{}
	for _, b := range home.Draft.Blocks {
		types = append(types, b.Type)
	}
	if got := strings.Join(types, ","); got != "hero,proof,steps,features,faq,action" {
		t.Errorf("the landing's blocks: %s", got)
	}
	// A card needs its title; an anchor is a lowercase word; an icon is one of ours.
	bad := home.Draft
	bad.Blocks = append([]cms.Block(nil), bad.Blocks...)
	hero := *bad.Blocks[0].Hero
	hero.Card = &cms.HeroCard{Points: []cms.HeroPoint{{Title: "One"}}}
	bad.Blocks[0].Hero = &hero
	bad.Blocks[2].Anchor = "Not An Anchor"
	bad.Blocks[3].Features = &cms.FeaturesBlock{
		Heading: "Included",
		Items:   []cms.Feature{{Icon: "gear", Title: "One", Text: "Two"}},
	}
	var fields domain.FieldErrors
	_, err = a.CMS.Save(ctx, apptest.Admin, home.ID, cms.PageChanges{Draft: bad})
	if !errors.As(err, &fields) ||
		fields["blocks.0.hero.card.title"] == "" ||
		fields["blocks.2.anchor"] == "" ||
		fields["blocks.3.features.items.0.icon"] == "" {
		t.Errorf("what was wrong: %v", err)
	}

	// Editing the home page, then putting the built-in one back.
	edited := home.Draft
	edited.Title = "Our own words"
	if _, err := a.CMS.Save(ctx, apptest.Admin, home.ID, cms.PageChanges{Draft: edited}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CMS.Publish(ctx, apptest.Admin, home.ID); err != nil {
		t.Fatal(err)
	}
	if err := a.CMS.ResetHome(ctx, apptest.Admin); err != nil {
		t.Fatal(err)
	}
	live, err := a.CMS.Published(ctx, "")
	if err != nil || live.Title != "Go boilerplate" {
		t.Errorf("after the reset: %+v, %v", live, err)
	}
}
