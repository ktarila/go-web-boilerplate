package cms

import (
	"fmt"

	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Site is what every page of the website shares. A change to it is live at
// once: it holds no page's words.
type Site struct {
	Header []SiteLink `json:"header" count:"0,6"`
	Footer []SiteLink `json:"footer" count:"0,12"`
	// Note is the line at the foot of every page.
	Note string `json:"note"`
}

func (s *Site) check(c checker) {
	// Left out is not the same as none: saving would take every link off the website.
	if s.Header == nil {
		c.Add("header", "Send the header's links, or an empty list for none.")
	}
	if s.Footer == nil {
		c.Add("footer", "Send the footer's links, or an empty list for none.")
	}
	c.Counts(s)
	for i := range s.Header {
		c.link(fmt.Sprintf("header.%d", i), &s.Header[i])
	}
	for i := range s.Footer {
		c.link(fmt.Sprintf("footer.%d", i), &s.Footer[i])
	}
	c.Text("note", &s.Note, validate.Max(300))
}
