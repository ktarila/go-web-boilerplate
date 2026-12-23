package cms

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/richtext"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Block is one section of a page. Its type says which one of the fields
// below holds its content; the others are left out.
type Block struct {
	ID   string `json:"id"`
	Type string `json:"type" enum:"hero,proof,steps,features,stats,text,faq,action,callout"`
	// Anchor lets a link reach this block: "overview" is reached by /#overview. Optional.
	Anchor   string         `json:"anchor"`
	Hero     *HeroBlock     `json:"hero,omitempty"`
	Proof    *ProofBlock    `json:"proof,omitempty"`
	Steps    *StepsBlock    `json:"steps,omitempty"`
	Features *FeaturesBlock `json:"features,omitempty"`
	Stats    *StatsBlock    `json:"stats,omitempty"`
	Text     *TextBlock     `json:"text,omitempty"`
	FAQ      *FAQBlock      `json:"faq,omitempty"`
	Action   *ActionBlock   `json:"action,omitempty"`
	Callout  *CalloutBlock  `json:"callout,omitempty"`
}

// SiteLink is a button or a link: to a page of this site ("/about"), or to
// another site ("https://…"), or an email address ("mailto:…").
type SiteLink struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// HeroBlock is the large opening section of a page.
type HeroBlock struct {
	Eyebrow   string    `json:"eyebrow"`
	Heading   string    `json:"heading"`
	Text      string    `json:"text"`
	Primary   *SiteLink `json:"primary,omitempty"`
	Secondary *SiteLink `json:"secondary,omitempty"`
	// Visual is what is beside the words: a card of numbered points, a
	// picture, or nothing.
	Visual  string `json:"visual" enum:"card,picture,none"`
	Picture string `json:"picture"` // an uploaded picture's address
	Alt     string `json:"alt"`     // what the picture shows, for those who cannot see it
	// Card is the numbered points beside the words, when Visual is "card".
	Card *HeroCard `json:"card,omitempty"`
}

// HeroCard is a card of numbered points, set beside a hero's words.
type HeroCard struct {
	Kicker string `json:"kicker"`
	Title  string `json:"title"`
	// Badge is a small status, such as "Now open". Optional.
	Badge  string      `json:"badge"`
	Points []HeroPoint `json:"points"`
}

// HeroPoint is one numbered point in HeroCard.
type HeroPoint struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// ProofBlock is a strip of short reassurances under a hero, each with an icon.
type ProofBlock struct {
	Items []Feature `json:"items"`
}

// StepsBlock is numbered steps, each a card: "01 / SIGN UP".
type StepsBlock struct {
	Heading string    `json:"heading"`
	Text    string    `json:"text"`
	Items   []HowStep `json:"items"`
}

// HowStep is one step in StepsBlock.
type HowStep struct {
	// Label is the small word after the number: SIGN UP, PAY.
	Label string `json:"label"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// FeaturesBlock is a grid of short points, each with an icon.
type FeaturesBlock struct {
	Heading string    `json:"heading"`
	Text    string    `json:"text"`
	Items   []Feature `json:"items"`
}

// Feature is one point in FeaturesBlock.
type Feature struct {
	Icon  string `json:"icon" enum:"eye,shield,file,contrast,clock,users,scale,megaphone,award,mail"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// StatsBlock is a row of figures.
type StatsBlock struct {
	Heading string `json:"heading"`
	Items   []Stat `json:"items"`
}

// Stat is one figure in StatsBlock.
type Stat struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// TextBlock is written text, from the shared editor.
type TextBlock struct {
	HTML string `json:"html"`
}

// FAQBlock is questions and their answers.
type FAQBlock struct {
	Heading string     `json:"heading"`
	Items   []Question `json:"items"`
}

// Question is one question in FAQBlock, and its answer in plain words.
type Question struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// ActionBlock is a band asking the reader to do one thing.
type ActionBlock struct {
	Heading   string    `json:"heading"`
	Text      string    `json:"text"`
	Button    SiteLink  `json:"button"`
	Secondary *SiteLink `json:"secondary,omitempty"`
}

// CalloutBlock is a short note set apart from the text around it.
type CalloutBlock struct {
	Tone  string `json:"tone" enum:"info,warning"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

var icons = []string{"eye", "shield", "file", "contrast", "clock", "users", "scale", "megaphone", "award", "mail"}

// checker is a validate.Validator that also knows a link.
type checker struct{ *validate.Validator }

func newChecker() checker { return checker{validate.New()} }

func (c checker) at(path string) checker { return checker{c.At(path)} }

func (c checker) link(field string, l *SiteLink) {
	c.Text(field+".label", &l.Label, validate.Required, validate.Max(40))
	c.Text(field+".href", &l.Href, goodHref)
}

// optional checks a link that may be left out: both its boxes empty.
func (c checker) optional(field string, l **SiteLink) {
	if *l == nil {
		return
	}
	if strings.TrimSpace((*l).Label) == "" && strings.TrimSpace((*l).Href) == "" {
		*l = nil
		return
	}
	c.link(field, *l)
}

var (
	anchor = validate.Matches(regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`),
		"Use lowercase words joined by dashes, such as how-it-works.")
	internalPath = regexp.MustCompile(`^/[a-z0-9\-/]*(#[a-z0-9\-]+)?$`)
	// pictureAddress is where the site serves an uploaded picture.
	pictureAddress = regexp.MustCompile(`^/api/v1/site/pictures/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)
)

// goodHref is a rule of this module's own: any function of this shape is one.
func goodHref(href string) string {
	const wrong = "Give a page of this site, such as /about, or a full address starting https://."
	if internalPath.MatchString(href) {
		return ""
	}
	u, err := url.Parse(href)
	if err != nil || len(href) > 500 {
		return wrong
	}
	switch {
	case (u.Scheme == "https" || u.Scheme == "http") && u.Host != "":
		return ""
	case u.Scheme == "mailto" && u.Opaque != "":
		return ""
	}
	return wrong
}

// content is what every kind of block can do: tidy itself, and say what is
// wrong. To add a kind, write its struct and its check, and give it a line
// in contents.
type content interface{ check(checker) }

// contents is what the block holds, by type. A sound block holds one.
func (b *Block) contents() map[string]content {
	out := map[string]content{}
	if b.Hero != nil {
		out["hero"] = b.Hero
	}
	if b.Proof != nil {
		out["proof"] = b.Proof
	}
	if b.Steps != nil {
		out["steps"] = b.Steps
	}
	if b.Features != nil {
		out["features"] = b.Features
	}
	if b.Stats != nil {
		out["stats"] = b.Stats
	}
	if b.Text != nil {
		out["text"] = b.Text
	}
	if b.FAQ != nil {
		out["faq"] = b.FAQ
	}
	if b.Action != nil {
		out["action"] = b.Action
	}
	if b.Callout != nil {
		out["callout"] = b.Callout
	}
	return out
}

func (b *Block) check(c checker) {
	if !domain.IsID(b.ID) {
		b.ID = domain.NewID()
	}
	c.Text("anchor", &b.Anchor, anchor)
	all := b.contents()
	if len(all) != 1 || all[b.Type] == nil {
		c.Add("type", "Each block has one kind of content, which its type names.")
		return
	}
	all[b.Type].check(c.at(b.Type))
}

func (h *HeroBlock) check(c checker) {
	c.Text("eyebrow", &h.Eyebrow, validate.Max(80))
	c.Text("heading", &h.Heading, validate.Required, validate.Max(120))
	c.Text("text", &h.Text, validate.Max(400))
	c.optional("primary", &h.Primary)
	c.optional("secondary", &h.Secondary)
	c.Text("alt", &h.Alt, validate.Max(200))
	switch h.Visual {
	case "picture":
		if !pictureAddress.MatchString(h.Picture) {
			c.Add("picture", "Upload a picture.")
		}
		if h.Alt == "" {
			c.Add("alt", "Say what the picture shows, for people who cannot see it.")
		}
	case "card":
		h.Picture, h.Alt = "", ""
		if h.Card == nil {
			c.Add("card", "Fill in the card.")
			return
		}
		h.Card.check(c.at("card"))
	case "none":
		h.Picture, h.Alt = "", ""
	default:
		c.Add("visual", "Choose what goes beside the words.")
	}
}

func (k *HeroCard) check(c checker) {
	c.Text("kicker", &k.Kicker, validate.Max(60))
	c.Text("title", &k.Title, validate.Required, validate.Max(80))
	c.Text("badge", &k.Badge, validate.Max(40))
	c.Count("points", len(k.Points), 1, 4)
	for i := range k.Points {
		at := fmt.Sprintf("points.%d.", i)
		c.Text(at+"title", &k.Points[i].Title, validate.Required, validate.Max(60))
		c.Text(at+"text", &k.Points[i].Text, validate.Max(160))
	}
}

func (f *Feature) check(c checker, title, text int) {
	c.Text("icon", &f.Icon, validate.Required, validate.OneOf(icons...))
	c.Text("title", &f.Title, validate.Required, validate.Max(title))
	c.Text("text", &f.Text, validate.Required, validate.Max(text))
}

func (p *ProofBlock) check(c checker) {
	c.Count("items", len(p.Items), 1, 4)
	for i := range p.Items {
		p.Items[i].check(c.at(fmt.Sprintf("items.%d", i)), 60, 120)
	}
}

func (s *StepsBlock) check(c checker) {
	c.Text("heading", &s.Heading, validate.Required, validate.Max(120))
	c.Text("text", &s.Text, validate.Max(300))
	c.Count("items", len(s.Items), 1, 6)
	for i := range s.Items {
		at := fmt.Sprintf("items.%d.", i)
		c.Text(at+"label", &s.Items[i].Label, validate.Max(20))
		c.Text(at+"title", &s.Items[i].Title, validate.Required, validate.Max(80))
		c.Text(at+"text", &s.Items[i].Text, validate.Required, validate.Max(300))
	}
}

func (f *FeaturesBlock) check(c checker) {
	c.Text("heading", &f.Heading, validate.Required, validate.Max(120))
	c.Text("text", &f.Text, validate.Max(300))
	c.Count("items", len(f.Items), 1, 12)
	for i := range f.Items {
		f.Items[i].check(c.at(fmt.Sprintf("items.%d", i)), 80, 300)
	}
}

func (s *StatsBlock) check(c checker) {
	c.Text("heading", &s.Heading, validate.Max(120))
	c.Count("items", len(s.Items), 1, 6)
	for i := range s.Items {
		at := fmt.Sprintf("items.%d.", i)
		c.Text(at+"value", &s.Items[i].Value, validate.Required, validate.Max(20))
		c.Text(at+"label", &s.Items[i].Label, validate.Required, validate.Max(80))
	}
}

// Rich text is cleaned here, so what is saved is what is shown.
func (t *TextBlock) check(c checker) {
	t.HTML = richtext.Clean(t.HTML)
	c.Text("html", &t.HTML, validate.Required)
	if len(t.HTML) > 200_000 {
		c.Add("html", "This text is too long for one block. Split it.")
	}
}

func (f *FAQBlock) check(c checker) {
	c.Text("heading", &f.Heading, validate.Required, validate.Max(120))
	c.Count("items", len(f.Items), 1, 30)
	for i := range f.Items {
		at := fmt.Sprintf("items.%d.", i)
		c.Text(at+"question", &f.Items[i].Question, validate.Required, validate.Max(200))
		c.Text(at+"answer", &f.Items[i].Answer, validate.Required, validate.Max(2000))
	}
}

func (a *ActionBlock) check(c checker) {
	c.Text("heading", &a.Heading, validate.Required, validate.Max(120))
	c.Text("text", &a.Text, validate.Max(300))
	c.link("button", &a.Button)
	c.optional("secondary", &a.Secondary)
}

func (o *CalloutBlock) check(c checker) {
	c.Text("tone", &o.Tone, validate.Required, validate.OneOf("info", "warning"))
	c.Text("title", &o.Title, validate.Max(120))
	c.Text("text", &o.Text, validate.Required, validate.Max(600))
}
