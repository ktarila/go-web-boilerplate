// Package xlsx writes a spreadsheet Excel, Numbers and LibreOffice open: one
// sheet of text, a bold first row, written row by row so that a large one
// never has to be held whole.
package xlsx

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// MaxRows is what a sheet can hold, the header included.
const MaxRows = 1_048_576

// Sheet is a spreadsheet being written.
type Sheet struct {
	zip  *zip.Writer
	body io.Writer
	rows int
}

// New starts a sheet on w with this header row and these column widths (in
// characters). Close it to finish the file.
func New(w io.Writer, name string, widths []int, header ...string) (*Sheet, error) {
	z := zip.NewWriter(w)
	for _, f := range []struct{ path, content string }{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRels},
		{"xl/workbook.xml", fmt.Sprintf(workbook, escape(name))},
		{"xl/_rels/workbook.xml.rels", workbookRels},
		{"xl/styles.xml", styles},
	} {
		part, err := z.Create(f.path)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(part, f.content); err != nil {
			return nil, err
		}
	}
	body, err := z.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return nil, err
	}
	var cols strings.Builder
	for i, width := range widths {
		fmt.Fprintf(&cols, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, i+1, i+1, width)
	}
	if _, err := fmt.Fprintf(body, sheetStart, cols.String()); err != nil {
		return nil, err
	}
	s := &Sheet{zip: z, body: body}
	return s, s.row(1, header)
}

// Row adds a row of text. It reports false, and adds nothing, once the sheet is full.
func (s *Sheet) Row(cells ...string) (bool, error) {
	if s.rows+2 > MaxRows {
		return false, nil
	}
	s.rows++
	return true, s.row(0, cells)
}

// Rows is how many rows of data there are.
func (s *Sheet) Rows() int { return s.rows }

func (s *Sheet) row(style int, cells []string) error {
	var b strings.Builder
	fmt.Fprintf(&b, `<row r="%d">`, s.rows+1)
	for i, c := range cells {
		// A cell holds at most 32,767 characters.
		if utf8.RuneCountInString(c) > 32_000 {
			c = string([]rune(c)[:32_000]) + "…"
		}
		fmt.Fprintf(
			&b,
			`<c r="%s%d" t="inlineStr" s="%d"><is><t xml:space="preserve">%s</t></is></c>`,
			column(i),
			s.rows+1,
			style,
			escape(c),
		)
	}
	b.WriteString(`</row>`)
	_, err := io.WriteString(s.body, b.String())
	return err
}

// Close finishes the file. It does not close the writer given to New.
func (s *Sheet) Close() error {
	if _, err := io.WriteString(s.body, `</sheetData></worksheet>`); err != nil {
		return err
	}
	return s.zip.Close()
}

// column is A, B, … Z, AA, AB, … for a zero-based index.
func column(i int) string {
	out := ""
	for i++; i > 0; i = (i - 1) / 26 {
		out = string(rune('A'+(i-1)%26)) + out
	}
	return out
}

// escape makes text safe in XML, dropping the characters XML cannot hold.
func escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' ||
			r == '\n' ||
			r == '\r' ||
			(r >= 0x20 && r != 0xFFFE && r != 0xFFFF && !(r >= 0xD800 && r <= 0xDFFF)):
			b.WriteRune(r)
		}
	}
	return b.String()
}

const (
	contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>`
	rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`
	workbook = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<sheets><sheet name="%s" sheetId="1" r:id="rId1"/></sheets></workbook>`
	workbookRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`
	// Style 0 is plain; style 1 is bold.
	styles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
		`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
		`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
		`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs>` +
		`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`
	sheetStart = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>` +
		`<cols>%s</cols><sheetData>`
)
