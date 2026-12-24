// Package richtext cleans HTML from the editor (frontend/src/components/editor)
// before it is saved. It keeps exactly what the editor can make, so nothing
// typed there disappears on saving, and drops everything else: scripts,
// event handlers, styles other than alignment, and links that are not to web
// pages or email addresses.
package richtext

import (
	"regexp"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
)

var policy = sync.OnceValue(func() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements(
		"p",
		"br",
		"hr",
		"h2",
		"h3",
		"h4",
		"strong",
		"em",
		"u",
		"s",
		"ul",
		"ol",
		"li",
		"blockquote",
		"table",
		"thead",
		"tbody",
		"tr",
		"th",
		"td",
	)

	p.AllowAttrs("href").OnElements("a")
	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowRelativeURLs(true)
	p.RequireNoFollowOnLinks(true)
	p.RequireNoReferrerOnLinks(true)
	p.AddTargetBlankToFullyQualifiedLinks(true)
	p.AllowAttrs("target").Matching(regexp.MustCompile(`^_blank$`)).OnElements("a")

	p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^[1aAiI]$`)).OnElements("ol")
	p.AllowAttrs("colspan", "rowspan").Matching(bluemonday.Integer).OnElements("th", "td")
	p.AllowAttrs("colwidth").Matching(regexp.MustCompile(`^\d+(,\d+)*$`)).OnElements("th", "td")
	p.AllowStyles("text-align").MatchingEnum(
		"left",
		"center",
		"right",
		"justify",
	).OnElements("p", "h2", "h3", "h4")

	// Pictures only from this app or the web, never data: or a local file.
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^(https://|/)[^\s"'<>]*$`)).OnElements("img")
	p.AllowAttrs("alt", "title").OnElements("img")
	p.AllowAttrs("width", "height").Matching(bluemonday.Integer).OnElements("img")
	return p
})

// Clean is html with only what the editor makes, without empty paragraphs
// at the end. Empty text is "".
func Clean(html string) string {
	out := strings.TrimSpace(policy().Sanitize(html))
	// The editor keeps an empty paragraph after a list or table, for the cursor.
	for strings.HasSuffix(out, "<p></p>") {
		out = strings.TrimSpace(strings.TrimSuffix(out, "<p></p>"))
	}
	return out
}
