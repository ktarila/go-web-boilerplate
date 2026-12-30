package scaffold

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ktarila/go-web-boilerplate/internal/style"
)

// Guide asks a person for a spec, one question at a time. A question is asked
// again until its answer will do, and none has an answer filled in: who may do
// what is for the person to decide.
type Guide struct {
	Out io.Writer
	Ask func(question string) (string, error)
	// Paint colours what is printed to Out.
	Paint style.Paint
}

// Spec asks everything about the feature called name.
func (g Guide) Spec(name string) (Spec, error) {
	s := Spec{Name: name}
	if why := s.checkName(); why != "" {
		return s, fmt.Errorf("name: %s", why)
	}
	g.title("A new feature: " + name)
	err := g.all(
		g.section(1, "The feature"),
		g.text(
			"What one of them is called in the code",
			"such as notice",
			&s.Singular,
			func() string { return s.checkSingular() },
		),
		g.text(
			"What the menu calls them",
			"such as Notices",
			&s.Title,
			func() string { return checkLabel(s.Title) },
		),
		g.section(2, "The fields"),
		func() error { return g.fields(&s) },
		g.section(3, "Who may do what"),
		g.note("The roles are "+roleNames()+"; an admin holds them all."),
		g.choose(
			"Who sees the list",
			"everyone means whoever is signed in",
			append([]string{everyone}, roles()...),
			&s.View,
			func() string { return checkView(s.View) },
		),
		g.choose(
			"Which role adds one",
			"",
			roles(),
			&s.Create,
			func() string { return s.checkCreate() },
		),
		g.text(
			"What adding one is called, in a word",
			"such as post or add",
			&s.Verb,
			func() string { return checkVerb(s.Verb) },
		),
		g.choose(
			"Who edits one",
			"or for example: author or admin",
			append([]string{nobody, author}, roles()...),
			&s.Edit,
			func() string { return s.checkEdit() },
		),
		g.choose(
			"Who deletes one, for good",
			"or for example: author or admin",
			append([]string{nobody, author}, roles()...),
			&s.Delete,
			func() string { return s.checkDelete() },
		),
		g.choose(
			"Who is notified of a change",
			"open lists are refreshed for those who see them",
			[]string{nobody},
			&s.Notify,
			func() string { return checkNotify(s.Notify) },
		),
	)
	if err != nil {
		return s, err
	}
	if err := s.Check(); err != nil {
		return s, err
	}
	g.recap(s)
	return s, nil
}

func (g Guide) title(text string) {
	fmt.Fprintf(
		g.Out,
		"\n%s %s\n%s\n",
		g.Paint.Cyan("◆"),
		g.Paint.Bold(text),
		g.Paint.Dim("  Ctrl-C stops. No file is written while you answer."),
	)
}

// section heads one of the three parts of the questions about a feature.
func (g Guide) section(n int, name string) func() error {
	return func() error {
		head := fmt.Sprintf("── %d/3  %s ", n, name)
		rule := strings.Repeat("─", max(2, 48-utf8.RuneCountInString(head)))
		fmt.Fprintf(g.Out, "\n%s\n", g.Paint.Cyan(head+rule))
		return nil
	}
}

func (g Guide) note(text string) func() error {
	return func() error {
		fmt.Fprintln(g.Out, g.Paint.Dim("  "+text))
		return nil
	}
}

// recap shows the answers together, to be read before any code is written.
func (g Guide) recap(s Spec) {
	fmt.Fprintf(g.Out, "\n%s %s\n", g.Paint.Cyan("◆"), g.Paint.Bold(s.Title+", as answered"))
	line := func(name, value string) {
		fmt.Fprintf(g.Out, "  %s %s\n", g.Paint.Dim(fmt.Sprintf("%-14s", name)), value)
	}
	for _, f := range s.Fields {
		line(f.Name, f.summary())
	}
	line("sees the list", s.View)
	line("adds ("+s.Verb+")", s.Create)
	line("edits", s.Edit)
	line("deletes", s.Delete)
	line("notified", s.Notify)
	fmt.Fprintln(g.Out)
}

// summary is a field's answers in a line.
func (f Field) summary() string {
	words := []string{string(f.Type)}
	if f.Required != nil && *f.Required {
		words = append(words, "required")
	} else if f.Required != nil {
		words = append(words, "optional")
	}
	switch f.Type {
	case Text, LongText:
		words = append(words, fmt.Sprintf("up to %d characters", f.Max))
	case Decimal:
		words = append(words, fmt.Sprintf("%d places", f.Places))
		fallthrough
	case Whole:
		words = append(words, f.Least+" to "+f.Most)
	case Files:
		words = append(
			words,
			strings.Join(f.Accept, " or "),
			fmt.Sprintf("up to %s of %d MB", f.Most, f.Megabytes),
		)
	case Chosen:
		var labels []string
		for _, c := range f.Choices {
			labels = append(labels, c.Label)
		}
		words = append(words, strings.Join(labels, " / "))
	}
	return strings.Join(words, " · ")
}

func (g Guide) all(steps ...func() error) error {
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// text asks until check has nothing to say. hint is an example, or empty.
func (g Guide) text(question, hint string, answer *string, check func() string) func() error {
	return g.choose(question, hint, nil, answer, check)
}

// choose is text with the likely answers listed, any of which can be typed as its number.
func (g Guide) choose(
	question, hint string,
	choices []string,
	answer *string,
	check func() string,
) func() error {
	return func() error {
		// The indent stays outside the colour, for the prompt to see it.
		words := strings.TrimLeft(question, " ")
		indent := question[:len(question)-len(words)]
		asked := indent + g.Paint.Bold(words)
		if hint != "" {
			asked += g.Paint.Dim(" (" + hint + ")")
		}
		if len(choices) > 0 {
			// The choices go under the question, and the answer under them.
			asked += "\n" + g.list(indent+"  ", choices) + "\n" + indent
		}
		for {
			text, err := g.Ask(asked)
			if err != nil {
				return err
			}
			*answer = chosen(strings.TrimSpace(text), choices)
			why := check()
			if why == "" {
				return nil
			}
			fmt.Fprintf(g.Out, "  %s %s\n", g.Paint.Red("✗"), g.Paint.Red(why))
		}
	}
}

// list numbers the choices, on as many lines as they need, each after indent.
func (g Guide) list(indent string, choices []string) string {
	var out strings.Builder
	out.WriteString(indent)
	width := 0
	for i, c := range choices {
		number := strconv.Itoa(i + 1)
		size := len(number) + utf8.RuneCountInString(c) + 4
		if width > 0 && width+size > 76 {
			out.WriteString("\n" + indent)
			width = 0
		}
		if width > 0 {
			out.WriteString("   ")
		}
		width += size
		out.WriteString(g.Paint.Cyan(number) + " " + c)
	}
	return out.String()
}

// chosen is the choice that was meant: by its number, or a yes or no by its first letter.
// Anything else is as typed.
func chosen(typed string, choices []string) string {
	if n, err := strconv.Atoi(typed); err == nil && n >= 1 && n <= len(choices) {
		return choices[n-1]
	}
	for _, c := range choices {
		if (c == "yes" || c == "no") && strings.EqualFold(typed, c[:1]) {
			return c
		}
	}
	return typed
}

func (g Guide) fields(s *Spec) error {
	about := "The first is a required text, which names the record: a title, or a name."
	if s.file {
		about = "There is one for each column that is wanted from the file."
	}
	fmt.Fprintln(g.Out, g.Paint.Dim("  "+about))
	for {
		s.Fields = append(s.Fields, Field{})
		i := len(s.Fields) - 1
		f := &s.Fields[i]
		done := false
		question, hint := "The first field's name", "such as title"
		if i > 0 {
			question, hint = "The next field's name", "or nothing when there are no more"
		}
		fmt.Fprintln(g.Out)
		err := g.text(question, hint, &f.Name, func() string {
			if done = i > 0 && f.Name == ""; done {
				return ""
			}
			return s.checkFieldName(i)
		})()
		if err != nil {
			return err
		}
		if done {
			s.Fields = s.Fields[:i]
			return nil
		}
		if err := g.field(s, i); err != nil {
			return err
		}
		added := s.Fields[i]
		fmt.Fprintf(
			g.Out,
			"  %s %s %s\n",
			g.Paint.Green("✓"),
			g.Paint.Bold(added.Name),
			g.Paint.Dim(added.summary()),
		)
	}
}

func (g Guide) field(s *Spec, i int) error {
	f, first := &s.Fields[i], i == 0 && !s.file
	label := "  Its label"
	if s.file {
		label = "  Its heading in the file"
	}
	kind, required := "", ""
	err := g.all(
		g.text(label, "", &f.Label, func() string { return s.checkFieldLabel(i) }),
		g.choose("  Its type", "", s.typeList(), &kind, func() string {
			f.Type = Type(kind)
			if !slices.Contains(s.types(), f.Type) {
				return "choose one of those"
			}
			if why := s.checkFieldType(i); why != "" {
				return why
			}
			if first && f.Type != Text {
				return "the first field has to be a text"
			}
			return ""
		}),
	)
	if err != nil {
		return err
	}
	if f.Type != YesNo {
		yesOrNo := []string{"yes", "no"}
		if err := g.choose("  Is it required", "", yesOrNo, &required, func() string {
			yes := required == "yes"
			f.Required = &yes
			if !yes && required != "no" {
				return "type yes or no"
			}
			if first && !yes {
				return "the first field has to be required"
			}
			return ""
		})(); err != nil {
			return err
		}
	}
	return g.limits(f)
}

func (g Guide) limits(f *Field) error {
	// bad is what limits has to say of one of them.
	bad := func(name string) string {
		for _, l := range f.limits() {
			if l.name == name && l.why != "" {
				return l.why
			}
		}
		return ""
	}
	var typed string
	count := func(question, name string, into *int) func() error {
		return g.text(question, "", &typed, func() string {
			n, err := strconv.Atoi(typed)
			if err != nil {
				return "type a number"
			}
			*into = n
			return bad(name)
		})
	}
	switch f.Type {
	case Text, LongText:
		return count("  The most characters it may have", "max", &f.Max)()
	case Decimal:
		if err := count("  How many decimal places", "places", &f.Places)(); err != nil {
			return err
		}
		fallthrough
	case Whole:
		return g.all(
			g.text("  The least it may be", "", &f.Least, func() string {
				return checkBound(*f, f.Least)
			}),
			g.text("  The most it may be", "", &f.Most, func() string { return bad("most") }),
		)
	case Files:
		return g.all(
			g.text(
				"  What they may be",
				"with commas between: pictures, PDFs, spreadsheets",
				&typed,
				func() string {
					f.Accept = strings.Split(strings.ReplaceAll(typed, ", ", ","), ",")
					return checkAccept(f.Accept)
				},
			),
			g.text("  How many one record may have", "", &f.Most, func() string {
				return checkMostFiles(f.Most)
			}),
			count("  How large one may be, in megabytes", "megabytes", &f.Megabytes),
		)
	case Chosen:
		return g.text(
			"  The choices",
			"as value=Label, with commas between: low=Low, high=High",
			&typed,
			func() string {
				choices, err := readChoices(typed)
				if err != nil {
					return err.Error()
				}
				f.Choices = choices
				return checkChoices(f.Choices)
			},
		)()
	}
	return nil
}

func readChoices(text string) ([]Choice, error) {
	var out []Choice
	for part := range strings.SplitSeq(text, ",") {
		value, label, ok := strings.Cut(part, "=")
		if !ok {
			return nil, errors.New("give each as value=Label")
		}
		out = append(out, Choice{strings.TrimSpace(value), strings.TrimSpace(label)})
	}
	return out, nil
}
