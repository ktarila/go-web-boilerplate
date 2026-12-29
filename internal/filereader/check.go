package filereader

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Problem is what is wrong with one row, by heading.
type Problem struct {
	Row    int
	Fields domain.FieldErrors
}

// Problems is every row that was refused. It is a domain.Rule to whoever asks.
type Problems []Problem

// mostShown is how many problems are put into words.
const mostShown = 20

func (p Problems) Error() string {
	var lines []string
	for _, row := range p {
		for _, head := range slices.Sorted(maps.Keys(row.Fields)) {
			lines = append(lines, fmt.Sprintf("Row %d, %s: %s", row.Row, head, row.Fields[head]))
		}
	}
	if more := len(lines) - mostShown; more > 0 {
		lines = append(lines[:mostShown], fmt.Sprintf("And %d more.", more))
	}
	return strings.Join(lines, "\n")
}

// Unwrap makes it an answer of 409 from the web server.
func (p Problems) Unwrap() error { return domain.Rule(p.Error()) }

// Checked reads every row, as Read does, and checks it, before anything is done with
// any of them. check answers with domain.FieldErrors, by heading. If a row is wrong the
// error is Problems, with all that are, and there are no rows: the file can be put
// right and sent again without adding anything twice.
func Checked[T any](file io.Reader, check func(*T) error) ([]Record[T], error) {
	var rows []Record[T]
	var problems Problems
	for row, err := range Read[T](file) {
		if err != nil {
			return nil, err
		}
		wrong := domain.FieldErrors{}
		if err := check(&row.Value); err != nil {
			var fields domain.FieldErrors
			if !errors.As(err, &fields) {
				return nil, err
			}
			maps.Copy(wrong, fields)
		}
		// A cell that could not be read says so, and not that it is empty.
		maps.Copy(wrong, row.Problems)
		if len(wrong) > 0 {
			problems = append(problems, Problem{row.Number, wrong})
			continue
		}
		rows = append(rows, row)
	}
	if len(problems) > 0 {
		return nil, problems
	}
	if len(rows) == 0 {
		return nil, domain.Rule("There are no rows in the file.")
	}
	return rows, nil
}

// Choice is the option a cell means, as people type it: "Extra large" is
// extra_large. Text that is none of them is left for validate.OneOf to refuse.
func Choice(text string, options ...string) string {
	typed := strings.ReplaceAll(strings.TrimSpace(text), " ", "_")
	for _, option := range options {
		if strings.EqualFold(typed, option) {
			return option
		}
	}
	return text
}

// Shown is a number that may be left out, for the log.
func Shown(n *int64) any {
	if n == nil {
		return ""
	}
	return *n
}
