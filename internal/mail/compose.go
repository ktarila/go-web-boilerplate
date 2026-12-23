package mail

import (
	_ "embed"
	"html/template"
	"strings"
)

// Content is what an email says. It is drawn twice, as HTML and as plain
// text, so the two cannot disagree and no other package writes markup.
type Content struct {
	Subject    string
	Heading    string
	Paragraphs []string
	Action     *Action // the one button
	Closing    []string
}

// Action is a button.
type Action struct {
	Label, URL string
	// Private marks a link that lets whoever holds it act for the recipient,
	// such as one to set a password. It is left out of the copy kept for reading.
	Private bool
}

// forReading is the content as it may be kept: without a private link.
func (c Content) forReading() Content {
	if c.Action != nil && c.Action.Private {
		c.Action = &Action{Label: c.Action.Label, URL: "(private link, not kept)"}
	}
	return c
}

func (c Content) text(footer string) string {
	parts := append([]string{c.Heading}, c.Paragraphs...)
	if c.Action != nil {
		parts = append(parts, c.Action.Label+":\n"+c.Action.URL)
	}
	parts = append(parts, c.Closing...)
	if footer != "" {
		parts = append(parts, footer)
	}
	return strings.Join(parts, "\n\n") + "\n"
}

func (c Content) html(appName, footer string) (string, error) {
	var b strings.Builder
	err := layout.Execute(&b, map[string]any{"C": c, "App": appName, "Footer": footer})
	return b.String(), err
}

// onScreen makes a kept copy fit to show in the app: its links do nothing.
func onScreen(html string) string {
	if html == "" {
		return ""
	}
	return strings.Replace(html, "</head>", "<style>a{pointer-events:none}</style>\n</head>", 1)
}

// Tables and inline styles, because mail programs understand little else.
var layout = template.Must(template.New("email").Parse(layoutHTML))

//go:embed layout.html
var layoutHTML string
