// Package filereader reads a file of rows, whichever kind it is: an Excel
// workbook, a CSV or JSON. What the rows mean is for whoever reads them.
//
//	for row, err := range filereader.Rows(file) {
//		row.Get("Email") // or row.Map()
//	}
//
//	type Customer struct {
//		Name  string `head:"Name"`
//		Stock *int64 `head:"In stock"`
//	}
//	for row, err := range filereader.Read[Customer](file) {
//		row.Value.Name
//	}
//
// What is wrong with a file is a domain.Rule, in words for whoever sent it.
package filereader

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"iter"
	"strings"
	"unicode"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Cell is one value, as text, under its heading.
type Cell struct {
	Head  string
	Value string
}

// Row is one row that is not blank.
type Row struct {
	// Number is where the row is in the file: the row of a sheet or the line of a
	// CSV, whose first is the headings, or which record of a JSON list.
	Number int
	Cells  []Cell
	// table marks a row with a cell for every heading. A JSON record may leave one out.
	table bool
}

// Get is the value under a heading, or "". Capitals, spaces and punctuation in
// the heading do not matter: "E-mail" finds "email".
func (r Row) Get(head string) string {
	value, _ := r.find(head)
	return value
}

func (r Row) find(head string) (string, bool) {
	for _, c := range r.Cells {
		if key(c.Head) == key(head) {
			return c.Value, true
		}
	}
	return "", false
}

// Map is the values by heading, ready to be made into JSON.
func (r Row) Map() map[string]string {
	out := make(map[string]string, len(r.Cells))
	for _, c := range r.Cells {
		out[c.Head] = c.Value
	}
	return out
}

func (r Row) blank() bool {
	for _, c := range r.Cells {
		if c.Value != "" {
			return false
		}
	}
	return true
}

// Rows reads the rows of a file, telling its kind by what is in it. Blank rows are
// passed over. An error ends it.
//
// Every value is text without spaces around it. From Excel, a date is 2026-12-31,
// with the time after it if it has one, and a number is written in full, without
// the commas or currency it is shown with.
func Rows(file io.Reader) iter.Seq2[Row, error] {
	return func(yield func(Row, error) bool) {
		in := bufio.NewReader(file)
		if mark, _ := in.Peek(len(byteOrderMark)); bytes.Equal(mark, byteOrderMark) {
			_, _ = in.Discard(len(byteOrderMark))
		}
		read := csvRows
		switch start := firstBytes(in); {
		case bytes.HasPrefix(start, []byte("PK\x03\x04")):
			read = excelRows
		case bytes.HasPrefix(start, []byte("\xD0\xCF\x11\xE0")):
			yield(
				Row{},
				domain.Rule(
					"This is an old Excel file, or one with a password. Save it as .xlsx without a password.",
				),
			)
			return
		case bytes.HasPrefix(start, []byte("[")), bytes.HasPrefix(start, []byte("{")):
			read = jsonRows
		}
		err := read(in, func(r Row) error {
			for i := range r.Cells {
				r.Cells[i].Value = strings.TrimSpace(r.Cells[i].Value)
			}
			if r.blank() || yield(r, nil) {
				return nil
			}
			return errStopped
		})
		if err != nil && !errors.Is(err, errStopped) {
			yield(Row{}, err)
		}
	}
}

// errStopped is whoever asked for the rows wanting no more of them.
var errStopped = errors.New("stopped")

var byteOrderMark = []byte("\xEF\xBB\xBF")

// firstBytes is the start of the file after any blank space, which stays to be read.
func firstBytes(in *bufio.Reader) []byte {
	start, _ := in.Peek(512)
	return bytes.TrimLeft(start, " \t\r\n")
}

// key is a heading with only its letters and numbers, so that a heading typed a
// little differently is still found.
func key(head string) string {
	out := strings.Map(
		func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				return unicode.ToLower(r)
			}
			return -1
		},
		head,
	)
	if out == "" {
		return strings.TrimSpace(head)
	}
	return out
}

// table turns lines of cells into rows: the first that is not blank is the headings.
type table struct {
	heads []string
	give  func(Row) error
}

func (t *table) line(number int, cells []string) error {
	for len(cells) > 0 && strings.TrimSpace(cells[len(cells)-1]) == "" {
		cells = cells[:len(cells)-1]
	}
	if len(cells) == 0 {
		return nil
	}
	if t.heads == nil {
		return t.headings(cells)
	}
	if len(cells) > len(t.heads) {
		return domain.Rule(
			fmt.Sprintf(
				"Row %d has %d cells, and there are only %d headings.",
				number,
				len(cells),
				len(t.heads),
			),
		)
	}
	row := Row{Number: number, Cells: make([]Cell, len(t.heads)), table: true}
	for i, head := range t.heads {
		row.Cells[i].Head = head
		if i < len(cells) {
			row.Cells[i].Value = cells[i]
		}
	}
	return t.give(row)
}

func (t *table) headings(cells []string) error {
	seen := map[string]bool{}
	for i, head := range cells {
		head = strings.TrimSpace(head)
		if head == "" {
			head = fmt.Sprintf("Column %d", i+1)
		}
		if seen[key(head)] {
			return domain.Rule(fmt.Sprintf("Two columns are called %s.", head))
		}
		seen[key(head)] = true
		t.heads = append(t.heads, head)
	}
	return nil
}
