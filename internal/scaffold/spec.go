package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Spec is the answers a feature is made from, whether they were typed or read
// from a file. It is used once: the rules are then in the code, and are changed
// there.
type Spec struct {
	Name     string  `json:"name"`     // the table's name: purchase_orders
	Singular string  `json:"singular"` // one of them: purchase_order
	Title    string  `json:"title"`    // what the menu calls them: Purchase orders
	Fields   []Field `json:"fields"`

	View   string `json:"view"`   // who sees the list: everyone, or a role
	Create string `json:"create"` // who adds one: a role
	Verb   string `json:"verb"`   // what adding one is called: post
	Delete string `json:"delete"` // who deletes one: see deleters
	Notify string `json:"notify"` // who is told of a change: nobody

	// file marks the fields of an import, which are headings and not columns: none
	// has to come first, or to keep clear of what a table already has.
	file bool
}

// Field is one thing a person fills in.
type Field struct {
	Name     string   `json:"name"` // the column's name: due_on
	Label    string   `json:"label"`
	Type     Type     `json:"type"`
	Required *bool    `json:"required"`
	Max      int      `json:"max,omitempty"`    // characters of text
	Least    string   `json:"least,omitempty"`  // of a number
	Most     string   `json:"most,omitempty"`   // of a number
	Places   int      `json:"places,omitempty"` // decimal places
	Choices  []Choice `json:"choices,omitempty"`
}

// Choice is one option of a field.
type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Type is a kind of field.
type Type string

// The kinds of field.
const (
	Text     Type = "text"
	LongText Type = "long text"
	Whole    Type = "whole number"
	Decimal  Type = "decimal"
	YesNo    Type = "yes or no"
	Date     Type = "date"
	Chosen   Type = "choice"
)

// Types is every kind of field.
var Types = []Type{Text, LongText, Whole, Decimal, YesNo, Date, Chosen}

const (
	everyone = "everyone"
	nobody   = "nobody"
	author   = "author"
	orAuthor = "author or " // and a role
)

// unsupported are answers people may expect to give, and what to do instead.
var unsupported = map[string]string{
	"edit":     "a generated feature has no editing. Add an action by hand, as SetRoles is in internal/users",
	"update":   "a generated feature has no editing. Add an action by hand, as SetRoles is in internal/users",
	"workflow": "states and approvals are not generated. Add them by hand: see internal/workflow/README.md",
	"approval": "states and approvals are not generated. Add them by hand: see internal/workflow/README.md",
	"states":   "states and approvals are not generated. Add them by hand: see internal/workflow/README.md",
	"jobs":     "jobs are not generated. Add them by hand: see internal/jobs/README.md",
	"export":   "exports are not generated. Add one by hand: see internal/exports/README.md",
	"emails":   "emails are not generated. Send them by hand: see internal/notify/README.md",
}

// ReadSpec reads a spec from JSON. Whatever it does not know is refused, so that
// a rule is never silently left out.
func ReadSpec(r io.Reader) (Spec, error) {
	text, err := io.ReadAll(r)
	if err != nil {
		return Spec{}, err
	}
	var given map[string]json.RawMessage
	if err := json.Unmarshal(text, &given); err != nil {
		return Spec{}, fmt.Errorf("the spec is not JSON: %w", err)
	}
	for name := range given {
		if why, ok := unsupported[name]; ok {
			return Spec{}, fmt.Errorf("%s: %s", name, why)
		}
	}
	var s Spec
	strict := json.NewDecoder(bytes.NewReader(text))
	strict.DisallowUnknownFields()
	if err := strict.Decode(&s); err != nil {
		return Spec{}, fmt.Errorf("the spec cannot be used: %w", err)
	}
	return s, s.Check()
}

var (
	snake  = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z][a-z0-9]*)*$`)
	word   = regexp.MustCompile(`^[a-z]{2,20}$`)
	label  = regexp.MustCompile(`^[\pL\pN][\pL\pN ,.()/%-]{0,39}$`)
	number = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,14})(\.[0-9]{1,6})?$`)
)

// problems gathers everything wrong with a spec, to say it all at once.
type problems []error

func (p *problems) add(format string, args ...any) { *p = append(*p, fmt.Errorf(format, args...)) }

// Check reports every answer that is missing, or that no code is written for.
func (s Spec) Check() error {
	var p problems
	if why := s.checkName(); why != "" {
		p.add("name: %s", why)
	}
	if why := s.checkSingular(); why != "" {
		p.add("singular: %s", why)
	}
	if why := checkLabel(s.Title); why != "" {
		p.add("title: %s", why)
	}
	if why := checkView(s.View); why != "" {
		p.add("view: %s", why)
	}
	if why := s.checkCreate(); why != "" {
		p.add("create: %s", why)
	}
	if why := checkVerb(s.Verb); why != "" {
		p.add("verb: %s", why)
	}
	if why := s.checkDelete(); why != "" {
		p.add("delete: %s", why)
	}
	if why := checkNotify(s.Notify); why != "" {
		p.add("notify: %s", why)
	}
	s.checkFields(&p)
	return errors.Join(p...)
}

// The checks answer with what is wrong, or "", so that the guided questions can
// ask again.

func (s Spec) checkName() string {
	switch {
	case s.Name == "":
		return "say what the feature is called, such as notices"
	case !snake.MatchString(s.Name) || len(s.Name) > 40:
		return "use small letters and numbers, with _ between words, such as purchase_orders"
	}
	return taken(s.Name)
}

func (s Spec) checkSingular() string {
	switch {
	case s.Singular == "":
		return "say what one of them is called, such as notice"
	case !snake.MatchString(s.Singular) || len(s.Singular) > 40:
		return "use small letters and numbers, with _ between words, such as purchase_order"
	case goName(s.Singular) == goName(s.Name):
		return "it has to differ from the name, as both become types in Go"
	case slices.Contains(typesInUse, goName(s.Singular)):
		return "that is the name of something else in the module or the page; choose another"
	}
	return ""
}

func checkLabel(text string) string {
	switch {
	case text == "":
		return "say what people see it called"
	case !label.MatchString(text) || strings.TrimSpace(text) != text:
		return "use letters, numbers, spaces and , . ( ) / % -, 40 at most"
	}
	return ""
}

func roleNames() string {
	names := make([]string, len(domain.Roles))
	for i, r := range domain.Roles {
		names[i] = string(r)
	}
	return strings.Join(names, ", ")
}

func checkRole(name string) string {
	if _, ok := domain.ParseRole(name); !ok {
		return fmt.Sprintf("%q is not a role; there are %s", name, roleNames())
	}
	return ""
}

func checkView(view string) string {
	switch view {
	case "":
		return "say who sees the list: everyone (who is signed in), or a role: " + roleNames()
	case everyone:
		return ""
	case author, "own", "owner", "mine":
		return "a list where each person sees only their own is not generated. " +
			"Choose everyone or a role, or write the feature by hand from docs/new-feature.md"
	}
	return checkRole(view)
}

// sees reports whether someone with a role sees the list.
func (s Spec) sees(role string) bool {
	return s.View == everyone || holds(domain.Role(role), s.View)
}

// holds reports whether someone with role may do what needs may.
func holds(role domain.Role, needs string) bool {
	return slices.Contains(domain.Expand([]domain.Role{role}), domain.Role(needs))
}

func (s Spec) checkCreate() string {
	if s.Create == "" {
		return "say which role adds one: " + roleNames()
	}
	if why := checkRole(s.Create); why != "" {
		return why
	}
	if s.View != "" && !s.sees(s.Create) {
		return fmt.Sprintf(
			"the %s could add one and not see it, as only the %s sees the list. Change one of the two",
			s.Create,
			s.View,
		)
	}
	return ""
}

func checkVerb(verb string) string {
	switch {
	case verb == "":
		return "say what adding one is called, such as post or create: it names the button and the operation"
	case !word.MatchString(verb):
		return "use one word, in small letters"
	case slices.Contains(
		[]string{"list", "delete", "new", "vote", "tables", "search"},
		verb,
	), taken(verb) != "":
		return "that already means something else in the code; choose another"
	}
	return ""
}

func (s Spec) checkDelete() string {
	switch s.Delete {
	case "":
		return "say who deletes one: nobody, author, a role, or for example: author or admin"
	case nobody, author:
		return ""
	}
	role := strings.TrimPrefix(s.Delete, orAuthor)
	if why := checkRole(role); why != "" {
		return why
	}
	if s.View != "" && !s.sees(role) {
		return fmt.Sprintf("the %s does not see the list, so could not delete from it", role)
	}
	return ""
}

func checkNotify(who string) string {
	switch who {
	case nobody:
		return ""
	case "":
		return "say who is told of a change. Only nobody is generated: open lists are refreshed, and no one is notified"
	}
	return "notifications are not generated. Choose nobody, and send them by hand: see internal/notify/README.md"
}

func (s Spec) checkFields(p *problems) {
	if len(s.Fields) == 0 {
		p.add("fields: add at least one")
		return
	}
	most := 20
	if s.file {
		most = 100
	}
	if len(s.Fields) > most {
		p.add("fields: %d at most", most)
	}
	for i, f := range s.Fields {
		if why := s.checkFieldName(i); why != "" {
			p.add("fields.%d.name: %s", i, why)
		}
		if why := s.checkFieldLabel(i); why != "" {
			p.add("fields.%d.label (%s): %s", i, f.Name, why)
		}
		f.check(p, i, i == 0 && !s.file)
	}
}

// checkFirst is the one rule that is about the first field alone.
func (f Field) checkFirst() string {
	if f.Type != Text || f.Required == nil || !*f.Required {
		return "the first field has to be a required text: it is what the list and the delete box call the record"
	}
	return ""
}

func (s Spec) checkFieldName(i int) string {
	name := s.Fields[i].Name
	if !snake.MatchString(name) || len(name) > 40 {
		return "use small letters and numbers, with _ between words, such as due_on"
	}
	if !s.file && slices.Contains(columnsOfAll, name) {
		return "every record has or uses that already; choose another"
	}
	for _, other := range s.Fields[:i] {
		if goName(other.Name) == goName(name) {
			return "there are two with that name"
		}
	}
	if !s.file && sqlWords[name] {
		return "that word is SQL's own; choose another"
	}
	return ""
}

// Two boxes with one label could not be told apart.
func (s Spec) checkFieldLabel(i int) string {
	text := s.Fields[i].Label
	for _, other := range s.Fields[:i] {
		if strings.EqualFold(other.Label, text) && text != "" {
			return "there are two with that label"
		}
	}
	return checkLabel(text)
}

func (f Field) check(p *problems, i int, namesRecord bool) {
	bad := func(what, format string, args ...any) {
		p.add("fields.%d.%s (%s): %s", i, what, f.Name, fmt.Sprintf(format, args...))
	}
	if !slices.Contains(Types, f.Type) {
		bad("type", "choose one of %s", typeNames())
		return
	}
	switch {
	case f.Type == YesNo && f.Required != nil && !*f.Required:
		bad("required", "a yes or no always has an answer, so it cannot be optional")
	case f.Type != YesNo && f.Required == nil:
		bad("required", "say true or false")
	}
	if namesRecord {
		if why := f.checkFirst(); why != "" {
			bad("type", "%s", why)
		}
	}
	for _, limit := range f.limits() {
		if limit.why != "" {
			bad(limit.name, "%s", limit.why)
		}
	}
}

type limit struct{ name, why string }

// limits are what is wrong with a field's limits: each that its type needs, and
// each it was given for no reason.
func (f Field) limits() []limit {
	isText, isNumber := f.Type == Text || f.Type == LongText, f.Type == Whole || f.Type == Decimal
	var out []limit
	add := func(name, why string) { out = append(out, limit{name, why}) }

	longest := 500
	if f.Type == LongText {
		longest = 20_000
	}
	if isText && (f.Max < 1 || f.Max > longest) {
		add("max", fmt.Sprintf("say how many characters it may have, from 1 to %d", longest))
	}
	if !isText && f.Max != 0 {
		add("max", "only text has one")
	}

	if f.Type == Decimal && (f.Places < 1 || f.Places > 6) {
		add("places", "say how many decimal places it has, from 1 to 6")
	}
	if f.Type != Decimal && f.Places != 0 {
		add("places", "only a decimal has them")
	}

	if isNumber {
		least, most := checkBound(f, f.Least), checkBound(f, f.Most)
		add("least", least)
		add("most", most)
		if least == "" && most == "" &&
			decimal.RequireFromString(f.Least).GreaterThanOrEqual(
				decimal.RequireFromString(f.Most),
			) {
			add("most", "it has to be more than the least")
		}
	} else if f.Least != "" || f.Most != "" {
		add("least", "only a number has a least and a most")
	}

	if f.Type == Chosen {
		add("choices", checkChoices(f.Choices))
	} else if len(f.Choices) > 0 {
		add("choices", "only a choice has them")
	}
	return out
}

func checkBound(f Field, text string) string {
	if !number.MatchString(text) {
		return `say the number, as text: "0"`
	}
	if places := -decimal.RequireFromString(text).Exponent(); int(places) > f.Places {
		return "it has more decimal places than the field"
	}
	return ""
}

func checkChoices(all []Choice) string {
	if len(all) < 2 || len(all) > 20 {
		return "give from 2 to 20"
	}
	for i, c := range all {
		if !snake.MatchString(c.Value) {
			return fmt.Sprintf("%q: use small letters and numbers, with _ between words", c.Value)
		}
		if why := checkLabel(c.Label); why != "" {
			return fmt.Sprintf("the label of %s: %s", c.Value, why)
		}
		if slices.ContainsFunc(all[:i], func(o Choice) bool {
			return o.Value == c.Value || strings.EqualFold(o.Label, c.Label)
		}) {
			return fmt.Sprintf("%s or its label is there twice", c.Value)
		}
	}
	return ""
}

func typeNames() string {
	names := make([]string, len(Types))
	for i, t := range Types {
		names[i] = string(t)
	}
	return strings.Join(names, ", ")
}
