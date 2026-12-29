package scaffold

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Guide asks a person for a spec, one question at a time. A question is asked
// again until its answer will do, and none has an answer filled in: who may do
// what is for the person to decide.
type Guide struct {
	Out io.Writer
	Ask func(question string) (string, error)
}

// Spec asks everything about the feature called name.
func (g Guide) Spec(name string) (Spec, error) {
	s := Spec{Name: name}
	if why := s.checkName(); why != "" {
		return s, fmt.Errorf("name: %s", why)
	}
	fmt.Fprintf(g.Out, "A new feature: %s\n\n", name)
	err := g.all(
		g.text(
			"What one of them is called in the code, such as notice",
			&s.Singular,
			func() string {
				return s.checkSingular()
			},
		),
		g.text("What the menu calls them, such as Notices", &s.Title, func() string {
			return checkLabel(s.Title)
		}),
		func() error { return g.fields(&s) },
		func() error {
			fmt.Fprintf(
				g.Out,
				"\nWho may do what. The roles are %s; an admin holds them all.\n",
				roleNames(),
			)
			return nil
		},
		g.text("Who sees the list: everyone (who is signed in), or a role", &s.View, func() string {
			return checkView(s.View)
		}),
		g.text("Which role adds one", &s.Create, func() string { return s.checkCreate() }),
		g.text(
			"What adding one is called, in a word, such as post or create",
			&s.Verb,
			func() string {
				return checkVerb(s.Verb)
			},
		),
		g.text(
			"Who edits one: nobody, author, a role, or for example: author or admin",
			&s.Edit,
			func() string { return s.checkEdit() },
		),
		g.text(
			"Who deletes one, for good: nobody, author, a role, or for example: author or admin",
			&s.Delete,
			func() string { return s.checkDelete() },
		),
		g.text(
			"Who is notified of a change. Open lists are refreshed for those who see them. Type nobody",
			&s.Notify,
			func() string { return checkNotify(s.Notify) },
		),
	)
	if err != nil {
		return s, err
	}
	return s, s.Check()
}

func (g Guide) all(steps ...func() error) error {
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// text asks until check has nothing to say.
func (g Guide) text(question string, answer *string, check func() string) func() error {
	return func() error {
		for {
			text, err := g.Ask(question)
			if err != nil {
				return err
			}
			*answer = strings.TrimSpace(text)
			why := check()
			if why == "" {
				return nil
			}
			fmt.Fprintf(g.Out, "  %s\n", why)
		}
	}
}

func (g Guide) fields(s *Spec) error {
	about := "The first is a required text, which names the record: a title, or a name."
	if s.file {
		about = "There is one for each column that is wanted from the file."
	}
	fmt.Fprintf(g.Out, "\nThe fields. %s\n", about)
	for {
		s.Fields = append(s.Fields, Field{})
		i := len(s.Fields) - 1
		f := &s.Fields[i]
		done := false
		question := "The first field's name, such as title"
		if i > 0 {
			question = "The next field's name, or nothing when there are no more"
		}
		err := g.text(question, &f.Name, func() string {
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
		g.text(label, &f.Label, func() string { return s.checkFieldLabel(i) }),
		g.text("  Its type: "+s.typeNames(), &kind, func() string {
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
		if err := g.text("  Is it required: yes or no", &required, func() string {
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
		return g.text(question, &typed, func() string {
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
			g.text("  The least it may be", &f.Least, func() string {
				return checkBound(*f, f.Least)
			}),
			g.text("  The most it may be", &f.Most, func() string { return bad("most") }),
		)
	case Files:
		return g.all(
			g.text(
				"  What they may be, with commas between: pictures, PDFs, spreadsheets",
				&typed,
				func() string {
					f.Accept = strings.Split(strings.ReplaceAll(typed, ", ", ","), ",")
					return checkAccept(f.Accept)
				},
			),
			g.text("  How many one record may have", &f.Most, func() string {
				return checkMostFiles(f.Most)
			}),
			count("  How large one may be, in megabytes", "megabytes", &f.Megabytes),
		)
	case Chosen:
		return g.text(
			"  The choices, as value=Label, with commas between: low=Low, high=High",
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
