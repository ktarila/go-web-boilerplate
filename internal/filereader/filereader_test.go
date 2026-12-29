package filereader

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/xlsx"
)

func all(t *testing.T, file io.Reader) []Row {
	t.Helper()
	var out []Row
	for row, err := range Rows(file) {
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	return out
}

func TestEveryKindOfFileGivesTheSameRows(t *testing.T) {
	var made bytes.Buffer
	sheet, err := xlsx.New(&made, "People", []int{10, 10}, "Name", "Phone")
	if err != nil {
		t.Fatal(err)
	}
	for _, cells := range [][]string{{"Ada, Obi", "0803"}, {"", ""}, {"Musa", ""}} {
		if _, err := sheet.Row(cells...); err != nil {
			t.Fatal(err)
		}
	}
	if err := sheet.Close(); err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{
		"excel":      made.String(),
		"commas":     "Name,Phone\n\"Ada, Obi\",0803\n,\nMusa\n",
		"semicolons": "\uFEFFName;Phone\r\n\"Ada, Obi\"; 0803 \r\n;\r\nMusa;\r\n",
		"tabs":       "Name\tPhone\n\"Ada, Obi\"\t0803\n\t\nMusa\t\t\n",
		"a list":     ` [{"Name": "Ada, Obi", "Phone": "0803"}, {}, {"Name": "Musa", "Phone": null}]`,
		"objects": `{"Name": "Ada, Obi", "Phone": "0803"}` + "\n{}\n" +
			`{"Name": "Musa", "Phone": ""}`,
	} {
		rows := all(t, strings.NewReader(file))
		if len(rows) != 2 {
			t.Errorf("%s: %+v", name, rows)
			continue
		}
		want := map[string]string{"Name": "Ada, Obi", "Phone": "0803"}
		if !reflect.DeepEqual(rows[0].Map(), want) || rows[1].Get("NAME") != "Musa" {
			t.Errorf("%s: %+v", name, rows)
		}
		if rows[1].Number-rows[0].Number != 2 {
			t.Errorf("%s: a blank row was not counted: %+v", name, rows)
		}
	}
}

func TestAnExcelCellIsReadAsWhatItIs(t *testing.T) {
	book := excelize.NewFile()
	defer func() { _ = book.Close() }()
	custom := "dd/mm/yyyy"
	day, _ := book.NewStyle(&excelize.Style{CustomNumFmt: &custom})
	built, _ := book.NewStyle(&excelize.Style{NumFmt: 14})
	currency := `"days" #,##0.00 [Red]`
	money, _ := book.NewStyle(&excelize.Style{CustomNumFmt: &currency})
	when := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	want := map[string]string{}
	for i, c := range []struct {
		value any
		style int
		want  string
	}{
		{when, day, "2026-12-31"},
		{when, built, "2026-12-31"},
		{when.Add(14*time.Hour + 5*time.Minute), day, "2026-12-31 14:05:00"},
		{1234.5, money, "1234.5"},
		{0.1 + 0.2, 0, "0.3"},
		{2348031234567, 0, "2348031234567"},
		{true, 0, "true"},
		{"007", 0, "007"},
	} {
		head, _ := excelize.CoordinatesToCellName(i+1, 1)
		at, _ := excelize.CoordinatesToCellName(i+1, 2)
		if err := errors.Join(
			book.SetCellValue("Sheet1", head, head),
			book.SetCellValue("Sheet1", at, c.value),
		); err != nil {
			t.Fatal(err)
		}
		if c.style != 0 {
			if err := book.SetCellStyle("Sheet1", at, at, c.style); err != nil {
				t.Fatal(err)
			}
		}
		want[head] = c.want
	}
	var file bytes.Buffer
	if err := book.Write(&file); err != nil {
		t.Fatal(err)
	}
	if rows := all(t, &file); len(rows) != 1 || !reflect.DeepEqual(rows[0].Map(), want) {
		t.Errorf("%+v\nwant %v", rows, want)
	}
}

type item struct {
	Name  string `head:"Name"`
	Stock *int64 `head:"In stock"`
	Paid  bool   `head:"Paid"`
	Note  string // from nowhere
}

func TestARowIsReadIntoAStruct(t *testing.T) {
	var got []Record[item]
	for row, err := range Read[item](
		strings.NewReader(
			"paid,IN_STOCK,name,other\nYes,5,Pen,x\nno,,Ink,x\nmaybe,1.5,Cap,x\n",
		),
	) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, row)
	}
	want := []Record[item]{
		{2, item{Name: "Pen", Stock: new(int64(5)), Paid: true}, domain.FieldErrors{}},
		{3, item{Name: "Ink"}, domain.FieldErrors{}},
		{
			4,
			item{Name: "Cap"},
			domain.FieldErrors{
				"In stock": "Enter a whole number.",
				"Paid":     "Enter yes or no.",
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
}

func TestAFileThatCannotBeReadSaysWhy(t *testing.T) {
	for want, file := range map[string]string{
		"no column called In stock or Paid": "Name\nPen\n",
		"Two columns are called name":       "Name,name\na,b\n",
		"Row 2 has 4 cells":                 "Name,In stock,Paid\na,b,c,d\n",
		"Line 2 cannot be read":             "Name,In stock,Paid\n\"a\"b,c,d\n",
		"Save the file as CSV UTF-8":        "Name,In stock,Paid\nJos\xe9,1,yes\n",
		"old Excel file":                    "\xD0\xCF\x11\xE0 and so on",
		"cannot be opened":                  "PK\x03\x04 and nothing else",
		"ends before it is finished":        `[{"name": "Pen", "paid": "yes"}`,
		"has to be an object":               `["Pen"]`,
		"cannot be read at record 2":        `[{"name": "Pen", "paid": "no"}, {"name" "Ink"}]`,
	} {
		var last error
		for _, err := range Read[item](strings.NewReader(file)) {
			last = err
		}
		var rule *domain.RuleError
		if !errors.As(last, &rule) || !strings.Contains(rule.Message, want) {
			t.Errorf("no %q in: %v", want, last)
		}
	}
}

func TestReadingCanStopEarly(t *testing.T) {
	for range Rows(strings.NewReader("Name\na\nb\n")) {
		break
	}
	for range Read[item](strings.NewReader(`[{"paid": "no"}, {"paid": "no"}]`)) {
		break
	}
}
