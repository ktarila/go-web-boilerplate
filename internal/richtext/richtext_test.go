package richtext

import (
	"strings"
	"testing"
)

// What the editor makes, from its own test of pasting from Word.
const fromEditor = `<h2>Scope of work</h2><p style="text-align: center">We need <strong>two new servers</strong>.</p>` +
	`<ol start="3" type="a"><li><p>Deliver the servers</p></li><li><p>Install <em>them</em></p></li></ol>` +
	`<ul><li><p>Racks</p></li></ul><blockquote><p>Approved.</p></blockquote><hr>` +
	`<table><tbody><tr><th colspan="2"><p><strong>Lot 1</strong></p></th></tr><tr><td><p>Servers</p></td><td colwidth="120"><p>4</p></td></tr></tbody></table>` +
	`<p><u>under</u> <s>struck</s><br><a href="/about" rel="nofollow noreferrer">about us</a></p>` +
	`<img src="/api/v1/site/files/0193" alt="The site">`

func TestWhatTheEditorMakesIsKept(t *testing.T) {
	if got := Clean(fromEditor); got != fromEditor {
		t.Errorf("changed:\n%s\n%s", fromEditor, got)
	}
}

func TestEverythingElseIsDropped(t *testing.T) {
	for in, want := range map[string]string{
		`<p onclick="steal()">Hi<script>steal()</script></p>`:                `<p>Hi</p>`,
		`<a href="javascript:steal()">x</a>`:                                 `x`,
		`<a href="https://example.com">Example</a>`:                          `<a href="https://example.com" rel="nofollow noreferrer noopener" target="_blank">Example</a>`,
		`<p style="color: red; text-align: right">x</p>`:                     `<p style="text-align: right">x</p>`,
		`<p style="text-align: expression(steal())">x</p>`:                   `<p>x</p>`,
		`<img src="data:image/png;base64,AAAA"><img src="file:///C:/a.png">`: ``,
		`<img src="https://x.example/a.png" onerror="steal()">`:              `<img src="https://x.example/a.png">`,
		`<h1>Title</h1><iframe src="https://evil.example"></iframe>`:         `Title`,
		`<p><span style="font-family: Calibri">Word</span></p>`:              `<p>Word</p>`,
		`<table style="min-width: 50px"><colgroup><col style="min-width: 25px"></colgroup><tbody><tr><td><p>x</p></td></tr></tbody></table>`: `<table><tbody><tr><td><p>x</p></td></tr></tbody></table>`,
		`<ol type="disc" start="x"><li>a</li></ol>`: `<ol><li>a</li></ol>`,
		`<p></p>`: ``,
		`<ul><li><p>a</p></li></ul><p></p><p></p>`: `<ul><li><p>a</p></li></ul>`,
		`  `: ``,
	} {
		if got := Clean(in); got != want {
			t.Errorf("%s\n  gave %s\n  want %s", in, got, want)
		}
	}
	if strings.Contains(Clean(`<svg><script>x</script></svg>`), "svg") {
		t.Error("an svg was kept")
	}
}
