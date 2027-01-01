package main

import (
	"strings"
	"testing"
)

const long = "aVeryLongNameThatTakesUpAGoodPartOfTheLine"

func TestLayout(t *testing.T) {
	for _, c := range []struct{ what, in, want string }{
		{
			"what fits is left",
			`x := f(a, T{A: 1}, func() { g() })`,
			`x := f(a, T{A: 1}, func() { g() })`,
		},
		{
			"a call too long has one argument to a line",
			`x := f(` + long + `, ` + long + `, b, c+d+e)`,
			"x := f(\n\t" + long + ",\n\t" + long + ",\n\tb,\n\tc+d+e,\n)",
		},
		{
			"a call partly on one line has one argument to a line",
			"x := f(T{\n\tA: 1,\n}, b, func() {\n\tg()\n})",
			"x := f(\n\tT{\n\t\tA: 1,\n\t},\n\tb,\n\tfunc() {\n\t\tg()\n\t},\n)",
		},
		{
			"or goes back on one, if it fits",
			"x := f(a,\n\tb, c)",
			"x := f(a, b, c)",
		},
		{
			"a call may end in a function",
			"x := f(ctx, func() {\n\tg()\n})",
			"x := f(ctx, func() {\n\tg()\n})",
		},
		{
			"or in a literal, which is what is broken",
			`x := f(ctx, T{A: ` + long + `, B: ` + long + `, C: 1})`,
			"x := f(ctx, T{\n\tA: " + long + ",\n\tB: " + long + ",\n\tC: 1,\n})",
		},
		{
			"each row of a table has its line",
			"x := []T{{1, 2}, {3, 4},\n\t{5, 6}, {" + long + ", " + long + "}}",
			"x := []T{\n\t{1, 2},\n\t{3, 4},\n\t{5, 6},\n\t{" + long + ", " + long + "},\n}",
		},
		{
			"values side by side have a line each",
			`x, y := f(` + long + `), f(` + long + `, 1)`,
			"x, y := f(" + long + "),\n\tf(" + long + ", 1)",
		},
		{
			"a condition is broken after its sign",
			"if " + long + " || " + long + " || " + long + " {\n}",
			"if " + long + " ||\n\t" + long + " ||\n\t" + long + " {\n}",
		},
		{
			"a log keeps each name with its value",
			`log.Info("done", "first", ` + long + `, "second", ` + long + `)`,
			"log.Info(\n\t\"done\",\n\t\"first\", " + long + ",\n\t\"second\", " + long + ",\n)",
		},
		{
			"with a context before its message too",
			`log.InfoContext(ctx, "done", "first", ` + long + `, "second", ` + long + `)`,
			"log.InfoContext(\n\tctx,\n\t\"done\",\n\t\"first\", " + long + ",\n\t\"second\", " +
				long + ",\n)",
		},
		{
			"and puts them back together",
			"log.Info(\n\t\"done\",\n\t\"first\",\n\t" + long + ",\n\t\"second\",\n\t" + long +
				",\n)",
			"log.Info(\n\t\"done\",\n\t\"first\", " + long + ",\n\t\"second\", " + long + ",\n)",
		},
		{
			"a comment stays with its argument",
			"x := f(a, // one\n\tb)",
			"x := f(\n\ta, // one\n\tb,\n)",
		},
	} {
		wrap := func(code string) string {
			return "package p\n\nfunc _() {\n\t" + strings.ReplaceAll(code, "\n", "\n\t") + "\n}\n"
		}
		out, err := Layout([]byte(wrap(c.in)))
		if err != nil || string(out) != wrap(c.want) {
			t.Errorf("%s: %v\n%s", c.what, err, out)
		}
		if again, err := Layout(out); err != nil || string(again) != string(out) {
			t.Errorf("%s, and again: %v\n%s", c.what, err, again)
		}
	}
}

func TestTheCodeIsNeverChanged(t *testing.T) {
	const code = "package p\n\nvar x = f(a, b) // c\n"
	for in, want := range map[string]bool{
		"package p\n\nvar x = f(\n\ta,\n\tb, // c\n)\n": true,
		"package p\n\nvar x = f(b, a) // c\n":           false,
		"package p\n\nvar x = f(a, b)\n":                false,
		"package p\n\nvar x = f(a, `b`) // c\n":         false,
	} {
		if same([]byte(code), []byte(in)) != want {
			t.Errorf("the same is not %v of\n%s", want, in)
		}
	}
}
