package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func TestColumnsAreNamedLikeASpreadsheetsAre(t *testing.T) {
	for i, want := range map[int]string{
		0:   "A",
		25:  "Z",
		26:  "AA",
		27:  "AB",
		701: "ZZ",
		702: "AAA",
	} {
		if got := column(i); got != want {
			t.Errorf("column %d is %q, not %q", i, got, want)
		}
	}
}

// What is written is well-formed XML, however odd the text.
func TestTextIsEscapedAndTheFileIsAZipOfXML(t *testing.T) {
	var buf bytes.Buffer
	s, err := New(&buf, "Log & more", []int{10}, "Head")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := s.Row("a < b & \"c\" \x01 ünï"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		if err := xml.NewDecoder(bytes.NewReader(b)).Decode(new(any)); err != nil &&
			!strings.Contains(err.Error(), "EOF") {
			t.Errorf("%s is not XML: %v", f.Name, err)
		}
		if f.Name == "xl/worksheets/sheet1.xml" && !strings.Contains(string(b), "a &lt; b &amp; &quot;c&quot;  ünï") {
			t.Errorf("escaped: %s", b)
		}
	}
	if s.Rows() != 1 {
		t.Errorf("rows: %d", s.Rows())
	}
}
