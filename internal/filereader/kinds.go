package filereader

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// How each kind of file is read. To add a kind, write a function like these, and
// say in Rows how to tell it.

// csvRows reads values with commas, semicolons, tabs or bars between them.
func csvRows(in *bufio.Reader, give func(Row) error) error {
	start, _ := in.Peek(in.Size())
	r := csv.NewReader(in)
	r.Comma = separator(start)
	r.FieldsPerRecord = -1 // a short line has blank cells at its end
	t := table{give: give}
	for {
		cells, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		var wrong *csv.ParseError
		if errors.As(err, &wrong) {
			return domain.Rule(fmt.Sprintf("Line %d cannot be read: %v.", wrong.Line, wrong.Err))
		}
		if err != nil {
			return err
		}
		line, _ := r.FieldPos(0)
		for _, c := range cells {
			if !utf8.ValidString(c) || strings.ContainsRune(c, 0) {
				return domain.Rule(
					fmt.Sprintf(
						"Line %d is not text that can be read. Save the file as CSV UTF-8, or as .xlsx.",
						line,
					),
				)
			}
		}
		if err := t.line(line, cells); err != nil {
			return err
		}
	}
}

// separator is whichever is most used in the first line, outside quotes.
func separator(start []byte) rune {
	count, quoted := map[rune]int{}, false
	for _, r := range string(bytes.TrimLeft(start, "\r\n")) {
		if r == '"' {
			quoted = !quoted
		} else if r == '\n' && !quoted {
			break
		} else if !quoted {
			count[r]++
		}
	}
	most := ','
	for _, r := range []rune{';', '\t', '|'} {
		if count[r] > count[most] {
			most = r
		}
	}
	return most
}

// jsonRows reads a list of objects, or objects one after another.
func jsonRows(in *bufio.Reader, give func(Row) error) error {
	d := json.NewDecoder(in)
	d.UseNumber()
	list := firstBytes(in)[0] == '['
	if list {
		if _, err := d.Token(); err != nil {
			return jsonError(0, err)
		}
	}
	number := 0
	for d.More() {
		number++
		row := Row{Number: number}
		if err := object(d, &row); err != nil {
			return jsonError(number, err)
		}
		if err := give(row); err != nil {
			return err
		}
	}
	// The end of the list, or of the file: anything else was cut short.
	if _, err := d.Token(); err != nil && (list || !errors.Is(err, io.EOF)) {
		return jsonError(number, err)
	}
	return nil
}

var errNotObject = errors.New(`each record has to be an object, such as {"name": "Ada"}`)

// object reads one record, keeping its values in order.
func object(d *json.Decoder, row *Row) error {
	if start, err := d.Token(); err != nil {
		return err
	} else if start != json.Delim('{') {
		return errNotObject
	}
	seen := map[string]bool{}
	for d.More() {
		name, err := d.Token()
		if err != nil {
			return err
		}
		head := fmt.Sprint(name)
		if seen[key(head)] {
			return fmt.Errorf("it has two values called %s", head)
		}
		seen[key(head)] = true
		var value any
		if err := d.Decode(&value); err != nil {
			return err
		}
		text := ""
		switch v := value.(type) {
		case nil:
		case string:
			text = v
		case json.Number, bool:
			text = fmt.Sprint(v)
		default: // a list, or an object inside this one, stays as JSON
			inner, err := json.Marshal(v)
			if err != nil {
				return err
			}
			text = string(inner)
		}
		row.Cells = append(row.Cells, Cell{Head: head, Value: text})
	}
	_, err := d.Token() // }
	return err
}

func jsonError(number int, err error) error {
	var syntax *json.SyntaxError
	cut := errors.As(err, &syntax) && syntax.Error() == "unexpected end of JSON input"
	if cut || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return domain.Rule("The JSON ends before it is finished.")
	}
	if syntax != nil || number > 0 {
		return domain.Rule(
			fmt.Sprintf("The JSON cannot be read at record %d: %v.", max(number, 1), err),
		)
	}
	return err
}

// largest is the most a workbook may unpack to: a small file can hold a huge one.
const largest = 512 << 20

// excelRows reads the first sheet of a workbook.
func excelRows(in *bufio.Reader, give func(Row) error) (err error) {
	book, err := excelize.OpenReader(in, excelize.Options{
		RawCellValue:   true,
		UnzipSizeLimit: largest,
	})
	if err != nil {
		return domain.Rule("This Excel file cannot be opened. Save it again as .xlsx.")
	}
	defer func() { err = errors.Join(err, book.Close()) }()
	names := book.GetSheetList()
	if len(names) == 0 {
		return domain.Rule("This Excel file has no sheet.")
	}
	s := sheet{book: book, name: names[0], dates: map[int]bool{}}
	if props, err := book.GetWorkbookProps(); err == nil && props.Date1904 != nil {
		s.from1904 = *props.Date1904
	}
	rows, err := book.Rows(s.name)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	t := table{give: give}
	for number := 1; rows.Next(); number++ {
		cells, err := rows.Columns()
		if err != nil {
			return err
		}
		for i, raw := range cells {
			if cells[i], err = s.text(i+1, number, raw); err != nil {
				return err
			}
		}
		if err := t.line(number, cells); err != nil {
			return err
		}
	}
	return rows.Error()
}

type sheet struct {
	book     *excelize.File
	name     string
	from1904 bool
	dates    map[int]bool // whether each style shows a date
}

// text is a cell as it should be read. Excel keeps a date as a number of days, and
// only the cell's style tells it from any other number.
func (s sheet) text(column, row int, raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	at, err := excelize.CoordinatesToCellName(column, row)
	if err != nil {
		return "", err
	}
	kind, err := s.book.GetCellType(s.name, at)
	if err != nil {
		return "", err
	}
	switch kind {
	case excelize.CellTypeBool:
		return strconv.FormatBool(raw == "1" || strings.EqualFold(raw, "true")), nil
	case excelize.CellTypeUnset, excelize.CellTypeNumber:
	default:
		return raw, nil
	}
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return raw, nil
	}
	isDate, err := s.isDate(at)
	if err != nil {
		return "", err
	}
	if !isDate {
		return plain(n), nil
	}
	when, err := excelize.ExcelDateToTime(n, s.from1904)
	if err != nil {
		return raw, nil
	}
	when = when.Round(time.Second)
	switch {
	case n < 1:
		return when.Format(time.TimeOnly), nil
	case when.Equal(when.Truncate(24 * time.Hour)):
		return when.Format(time.DateOnly), nil
	}
	return when.Format(time.DateTime), nil
}

func (s sheet) isDate(at string) (bool, error) {
	id, err := s.book.GetCellStyle(s.name, at)
	if err != nil {
		return false, err
	}
	if known, ok := s.dates[id]; ok {
		return known, nil
	}
	style, err := s.book.GetStyle(id)
	if err != nil {
		return false, err
	}
	n := style.NumFmt // Excel's own formats: these are its dates and times
	is := n >= 14 && n <= 22 || n >= 27 && n <= 36 || n >= 45 && n <= 47 || n >= 50 && n <= 58
	if style.CustomNumFmt != nil {
		is = showsDate(*style.CustomNumFmt)
	}
	s.dates[id] = is
	return is, nil
}

// showsDate reports whether a format such as dd/mm/yyyy shows a date or a time:
// it has one of their letters outside quotes, brackets and escapes.
func showsDate(format string) bool {
	format, _, _ = strings.Cut(format, ";") // the rest is for negative numbers and text
	if strings.EqualFold(format, "general") {
		return false
	}
	var quoted, bracket, skip bool
	for _, r := range strings.ToLower(format) {
		switch {
		case skip:
			skip = false
		case r == '"':
			quoted = !quoted
		case quoted:
		case r == '[':
			bracket = true
		case r == ']':
			bracket = false
		case bracket:
		case r == '\\' || r == '_' || r == '*':
			skip = true
		case strings.ContainsRune("ymdhs", r):
			return true
		}
	}
	return false
}

// plain writes a number in full, with the 15 digits Excel is exact to: 0.3, and
// not 0.30000000000000004.
func plain(n float64) string {
	d, err := decimal.NewFromString(strconv.FormatFloat(n, 'e', 14, 64))
	if err != nil {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return d.String()
}
