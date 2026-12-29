package filereader

import (
	"fmt"
	"io"
	"iter"
	"reflect"
	"strconv"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Record is a row as a struct.
type Record[T any] struct {
	Number int // see Row
	Value  T
	// Problems are the cells that could not be read as their field's type, by
	// heading. The others are filled in, so all that is wrong can be said at once.
	Problems domain.FieldErrors
}

// Read reads each row into a T, a struct whose fields say which heading they are
// under: `head:"Email"`. A field is a string, an *int64, which is nil for a blank
// cell, or a bool, from yes or no. A heading that no field asks for is left out.
//
// A cell that does not fit its field is in the record's Problems. An error is about
// the whole file, such as a column that is missing, and ends it.
func Read[T any](file io.Reader) iter.Seq2[Record[T], error] {
	return func(yield func(Record[T], error) bool) {
		fields, err := fieldsOf[T]()
		if err != nil {
			yield(Record[T]{}, err)
			return
		}
		checked := false
		for row, err := range Rows(file) {
			if err == nil && !checked {
				err, checked = missing(row, fields), true
			}
			if err != nil {
				yield(Record[T]{}, err)
				return
			}
			out := Record[T]{Number: row.Number, Problems: domain.FieldErrors{}}
			into := reflect.ValueOf(&out.Value).Elem()
			for _, f := range fields {
				if why := set(into.Field(f.index), row.Get(f.head)); why != "" {
					out.Problems[f.head] = why
				}
			}
			if !yield(out, nil) {
				return
			}
		}
	}
}

type field struct {
	head  string
	index int
}

func fieldsOf[T any]() ([]field, error) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("filereader: %s is not a struct", t)
	}
	var out []field
	for i := range t.NumField() {
		f := t.Field(i)
		head, ok := f.Tag.Lookup("head")
		if !ok {
			continue
		}
		switch f.Type {
		case reflect.TypeFor[string](), reflect.TypeFor[*int64](), reflect.TypeFor[bool]():
		default:
			return nil, fmt.Errorf(
				"filereader: %s.%s has to be a string, an *int64 or a bool",
				t,
				f.Name,
			)
		}
		out = append(out, field{head, i})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf(`filereader: no field of %s has a tag such as head:"Name"`, t)
	}
	return out, nil
}

// missing reports the columns a table does not have. A mistyped heading would
// otherwise look like a column of blanks.
func missing(row Row, fields []field) error {
	if !row.table {
		return nil
	}
	var none []string
	for _, f := range fields {
		if _, ok := row.find(f.head); !ok {
			none = append(none, f.head)
		}
	}
	if len(none) == 0 {
		return nil
	}
	has := make([]string, len(row.Cells))
	for i, c := range row.Cells {
		has[i] = c.Head
	}
	return domain.Rule(
		fmt.Sprintf(
			"The file has no column called %s. It has: %s.",
			strings.Join(none, " or "),
			strings.Join(has, ", "),
		),
	)
}

// set fills in a field, and says what is wrong with the text if it does not fit.
func set(field reflect.Value, text string) string {
	switch into := field.Addr().Interface().(type) {
	case *string:
		*into = text
	case **int64:
		if text == "" {
			return ""
		}
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return "Enter a whole number."
		}
		*into = &n
	case *bool:
		switch strings.ToLower(text) {
		case "yes", "y", "true", "1":
			*into = true
		case "no", "n", "false", "0":
		default:
			return "Enter yes or no."
		}
	}
	return ""
}
