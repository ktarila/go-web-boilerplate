// Package style is the colour and weight of what a terminal shows, for the commands and
// for the questions that scaffold asks.
package style

// Paint adds colour, if it is true. The zero value leaves text as it is, which is what a
// file, a pipe or a test wants.
type Paint bool

func (p Paint) Bold(s string) string   { return p.code("1", s) }
func (p Paint) Dim(s string) string    { return p.code("2", s) }
func (p Paint) Red(s string) string    { return p.code("31", s) }
func (p Paint) Green(s string) string  { return p.code("32", s) }
func (p Paint) Yellow(s string) string { return p.code("33", s) }
func (p Paint) Cyan(s string) string   { return p.code("36", s) }

func (p Paint) code(code, s string) string {
	if !p || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
