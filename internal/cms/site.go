package cms

import (
	"fmt"

	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Site is what every page of the website shares. A change to it is live at
// once: it holds no page's words.
type Site struct {
	Header []SiteLink `json:"header"`
	Footer []SiteLink `json:"footer"`
	// Note is the line at the foot of every page.
	Note string `json:"note"`
}

func (s *Site) check(c checker) {
	c.Count("header", len(s.Header), 0, 6)
	c.Count("footer", len(s.Footer), 0, 12)
	for i := range s.Header {
		c.link(fmt.Sprintf("header.%d", i), &s.Header[i])
	}
	for i := range s.Footer {
		c.link(fmt.Sprintf("footer.%d", i), &s.Footer[i])
	}
	c.Text("note", &s.Note, validate.Max(300))
}
