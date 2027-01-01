package main

import (
	"bytes"
	"errors"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

const (
	// widest is the most columns a line of code may take. A long string is left.
	widest = 100
	// widestTest is the most for the line of an if, which reads worse broken:
	// if _, err := do(…); err != nil {
	widestTest = 120
	// tab is how many columns a tab takes.
	tab = 4
)

// list is something in brackets: arguments, parameters, the fields of a
// literal, or the statements of a function written on one line.
type list struct {
	open, end int // where its brackets are
	items     []item
	node      ast.Node
}

type item struct {
	from, to int
	node     ast.Node
}

// edit replaces what is between two places.
type edit struct {
	from, to int
	with     string
}

// Layout is the file with its long lines broken, and each bracketed list on
// one line or with one item to a line. The code itself is never changed.
func Layout(src []byte) ([]byte, error) {
	out, err := layout(src)
	if err == nil && !same(src, out) {
		return nil, errors.New("laying it out would change the code; this is a bug in cmd/layout")
	}
	return out, err
}

func layout(src []byte) ([]byte, error) {
	src, err := format.Source(src)
	if err != nil {
		return nil, err
	}
	for range 200 {
		p, err := parse(src)
		if err != nil {
			return nil, err
		}
		edits := p.edits()
		if len(edits) == 0 {
			return src, nil
		}
		next, err := format.Source(apply(src, edits))
		if err != nil {
			return nil, err
		}
		if bytes.Equal(next, src) {
			return src, nil
		}
		src = next
	}
	return nil, errors.New("the layout does not settle")
}

// apply makes the edits, leaving out any that overlaps one before it.
func apply(src []byte, edits []edit) []byte {
	slices.SortStableFunc(edits, func(a, b edit) int { return a.from - b.from })
	var out bytes.Buffer
	at := 0
	for _, e := range edits {
		if e.from < at {
			continue
		}
		out.Write(src[at:e.from])
		out.WriteString(e.with)
		at = e.to
	}
	out.Write(src[at:])
	return out.Bytes()
}

// page is a file being laid out.
type page struct {
	src   []byte
	file  *token.File
	lists []list
	// comments are where each one starts and ends.
	comments []item
	// apart are the gaps in a log's pairs that are on two lines.
	apart []edit
	// tests are the lines of an if, by where the line starts.
	tests map[int]bool
}

func parse(src []byte) (*page, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	p := &page{src: src, file: fset.File(f.Pos()), tests: map[int]bool{}}
	for _, group := range f.Comments {
		for _, c := range group.List {
			p.comments = append(p.comments, p.item(c))
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IfStmt:
			from, _ := p.lineOf(p.file.Offset(n.If))
			p.tests[from] = true
		case *ast.AssignStmt:
			p.addRow(n, items(p, n.Rhs))
		case *ast.ValueSpec:
			p.addRow(n, items(p, n.Values))
		case *ast.BinaryExpr:
			p.addRow(n, items(p, joinedBy(n, n.Op)))
		case *ast.CallExpr:
			p.add(n, n.Lparen, n.Rparen, p.paired(n, items(p, n.Args)))
		case *ast.CompositeLit:
			p.add(n, n.Lbrace, n.Rbrace, items(p, n.Elts))
		case *ast.FuncType:
			p.add(n, n.Params.Opening, n.Params.Closing, items(p, n.Params.List))
		case *ast.FuncLit:
			p.add(n, n.Body.Lbrace, n.Body.Rbrace, items(p, n.Body.List))
		case *ast.FuncDecl:
			if n.Body != nil {
				p.add(n, n.Body.Lbrace, n.Body.Rbrace, items(p, n.Body.List))
			}
		}
		return true
	})
	return p, nil
}

// paired keeps each name with its value in a log: log.Info("request", "path", path, …).
func (p *page) paired(call *ast.CallExpr, args []item) []item {
	f, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return args
	}
	first := 1 // the message, after the context if there is one
	level, withContext := strings.CutSuffix(f.Sel.Name, "Context")
	if withContext {
		first = 2
	}
	if !slices.Contains([]string{"Debug", "Info", "Warn", "Error"}, level) ||
		len(args) < first || (len(args)-first)%2 != 0 {
		return args
	}
	out := args[:first:first]
	for i := first; i < len(args); i += 2 {
		name, value := args[i], args[i+1]
		if text, ok := name.node.(*ast.BasicLit); !ok || text.Kind != token.STRING || p.comment(name.to, value.from) {
			return args
		}
		if p.spans(name.to, value.from) {
			p.apart = append(p.apart, edit{name.to, value.from, ", "})
		}
		out = append(out, item{name.from, value.to, value.node})
	}
	return out
}

func items[N ast.Node](p *page, nodes []N) []item {
	out := make([]item, len(nodes))
	for i, n := range nodes {
		out[i] = p.item(n)
	}
	return out
}

func (p *page) item(n ast.Node) item {
	return item{p.file.Offset(n.Pos()), p.file.Offset(n.End()), n}
}

func (p *page) add(n ast.Node, open, end token.Pos, of []item) {
	if len(of) > 0 && open.IsValid() && end.IsValid() {
		p.lists = append(p.lists, list{p.file.Offset(open), p.file.Offset(end), of, n})
	}
}

var joiners = []token.Token{token.LAND, token.LOR, token.ADD}

// joinedBy is what && or || or + stands between: a, b and c of a && b && c.
func joinedBy(n ast.Expr, op token.Token) []ast.Expr {
	if b, ok := n.(*ast.BinaryExpr); ok && b.Op == op && slices.Contains(joiners, op) {
		return append(joinedBy(b.X, op), joinedBy(b.Y, op)...)
	}
	return []ast.Expr{n}
}

// addRow adds what stands side by side with no brackets: the values of
// a, b := one, two, or the parts of a condition.
func (p *page) addRow(n ast.Node, of []item) {
	if len(of) > 1 {
		p.lists = append(p.lists, list{of[0].from - 1, of[len(of)-1].to, of, n})
	}
}

func (p *page) line(at int) int { return p.file.Line(p.file.Pos(at)) }

func (p *page) spans(from, to int) bool { return p.line(from) != p.line(to) }

// width is how many columns the text takes.
func width(text []byte) int {
	return len([]rune(string(text))) + (tab-1)*bytes.Count(text, []byte("\t"))
}

// most is how many columns the line that starts at a place may take.
func (p *page) most(from int) int {
	if p.tests[from] {
		return widestTest
	}
	return widest
}

// lineOf is where the line holding a place starts and ends, without the
// comment that may follow the code.
func (p *page) lineOf(at int) (from, to int) {
	from = bytes.LastIndexByte(p.src[:at], '\n') + 1
	to = len(p.src)
	if i := bytes.IndexByte(p.src[at:], '\n'); i >= 0 {
		to = at + i
	}
	for _, c := range p.comments {
		if c.from > from && c.from <= to {
			to = c.from
			break
		}
	}
	return from, from + len(bytes.TrimRight(p.src[from:to], " \t"))
}

// edits is what to change next: first the lists that are neither on one line
// nor one item to a line, then the lines that are too long.
func (p *page) edits() (out []edit) {
	if len(p.apart) > 0 {
		return p.apart
	}
	for _, l := range p.lists {
		if p.spans(l.open, l.end) && !p.tidy(l) {
			out = append(out, p.tidied(l)...)
		}
	}
	if len(out) > 0 {
		return out
	}
	long := map[int][]list{}
	for _, l := range p.lists {
		if p.spans(l.open, l.end) && (l.row() || !p.trailing(l) || p.oneEach(l)) {
			continue
		}
		if from, to := p.lineOf(l.open); width(p.src[from:to]) > p.most(from) {
			long[from] = append(long[from], l)
		}
	}
	for from, lists := range long {
		out = append(out, p.broken(p.best(from, lists))...)
	}
	return out
}

// body says whether the list is a function's statements.
func (l list) body() bool {
	switch l.node.(type) {
	case *ast.FuncLit, *ast.FuncDecl:
		return true
	}
	return false
}

// row says whether the list has no brackets.
func (l list) row() bool {
	switch l.node.(type) {
	case *ast.AssignStmt, *ast.ValueSpec, *ast.BinaryExpr:
		return true
	}
	return false
}

// tidy says whether a list on several lines is laid out as it should be.
func (p *page) tidy(l list) bool {
	return l.body() || l.row() || p.oneEach(l) || p.trailing(l) || p.filled(l) || p.raw(l)
}

// oneEach says whether each item starts a line, and so does the closing bracket.
func (p *page) oneEach(l list) bool {
	before := l.open
	for _, i := range l.items {
		if !p.spans(before, i.from) {
			return false
		}
		before = i.to
	}
	return p.spans(before, l.end)
}

// trailing says whether only the last argument of a call is on several lines,
// and is a function or a literal: db.InTx(ctx, actor, func(q …) error {
func (p *page) trailing(l list) bool {
	last := l.items[len(l.items)-1]
	return p.mayTrail(l) && !p.spans(l.open, last.from) && !p.spans(last.to, l.end)
}

// mayTrail says whether a call may be laid out that way.
func (p *page) mayTrail(l list) bool {
	if _, call := l.node.(*ast.CallExpr); !call {
		return false
	}
	before, last := l.items[:len(l.items)-1], l.items[len(l.items)-1]
	return opens(last.node) &&
		!slices.ContainsFunc(before, func(i item) bool { return p.spans(i.from, i.to) })
}

// opens says whether an argument ends in a brace of its own.
func opens(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncLit:
		return true
	case *ast.CompositeLit:
		return len(n.Elts) > 0
	case *ast.UnaryExpr:
		return n.Op == token.AND && opens(n.X)
	}
	return false
}

// filled says whether the list is of plain words or numbers, which may share
// lines, between brackets on lines of their own.
func (p *page) filled(l list) bool {
	return plain(l) &&
		p.spans(l.open, l.items[0].from) &&
		p.spans(l.items[len(l.items)-1].to, l.end)
}

func plain(l list) bool {
	if _, ok := l.node.(*ast.CompositeLit); !ok || len(l.items) < 8 {
		return false
	}
	return !slices.ContainsFunc(l.items, func(i item) bool {
		_, literal := i.node.(*ast.BasicLit)
		_, name := i.node.(*ast.Ident)
		return !literal && !name
	})
}

// raw says whether only a `text` on several lines spreads the list.
func (p *page) raw(l list) bool {
	before, spread := l.open, false
	for _, i := range l.items {
		if p.spans(before, i.from) {
			return false
		}
		if p.spans(i.from, i.to) {
			text, ok := i.node.(*ast.BasicLit)
			if !ok || text.Kind != token.STRING {
				return false
			}
			spread = true
		}
		before = i.to
	}
	return spread && !p.spans(before, l.end)
}

// tidied puts a list that is partly on one line all on one, if it fits;
// otherwise one item to a line.
func (p *page) tidied(l list) []edit {
	if p.mayTrail(l) &&
		!p.comment(l.open, l.items[len(l.items)-1].from) &&
		!p.comment(l.items[len(l.items)-1].to, l.end) {
		return p.joined(l)
	}
	from, _ := p.lineOf(l.open)
	_, to := p.lineOf(l.end)
	one := slices.Concat(p.src[from:l.open+1], p.inOne(l), p.src[l.end:to])
	spread := slices.ContainsFunc(l.items, func(i item) bool { return p.spans(i.from, i.to) })
	if !spread && !p.comment(l.open, l.end) && width(one) <= p.most(from) {
		return p.joined(l)
	}
	return p.broken(l)
}

func (p *page) comment(from, to int) bool {
	return slices.ContainsFunc(p.comments, func(c item) bool {
		return c.from >= from && c.to <= to
	})
}

func (p *page) inOne(l list) []byte {
	parts := make([][]byte, len(l.items))
	for n, i := range l.items {
		parts[n] = p.src[i.from:i.to]
	}
	return bytes.Join(parts, []byte(", "))
}

// joined takes out the breaks between the items.
func (p *page) joined(l list) (out []edit) {
	before, gap := l.open+1, ""
	for _, i := range l.items {
		if p.spans(before-1, i.from) {
			out = append(out, edit{before, i.from, gap})
		}
		before, gap = i.to, ", "
	}
	if p.spans(before, l.end) {
		out = append(out, edit{before, l.end, ""})
	}
	return out
}

// broken puts each item, and the closing bracket, on a line of its own.
func (p *page) broken(l list) (out []edit) {
	if plain(l) {
		return p.fill(l)
	}
	if l.row() {
		return p.stacked(l)
	}
	before := l.open + 1
	for _, i := range l.items {
		if !p.spans(before-1, i.from) {
			out = append(out, edit{i.from, i.from, "\n"})
		}
		before = i.to
	}
	if !p.spans(before, l.end) {
		end := ",\n"
		if l.body() {
			end = "\n"
		}
		out = append(out, edit{before, l.end, end})
	}
	return out
}

// stacked puts each value, or each part of a condition, on a line of its own.
// Text joined with + is broken only where it has to be.
func (p *page) stacked(l list) (out []edit) {
	b, ok := l.node.(*ast.BinaryExpr)
	text := ok && b.Op == token.ADD
	start, _ := p.lineOf(l.open)
	at := width(p.src[start:l.items[0].to])
	for n, i := range l.items[1:] {
		wide := width(p.src[l.items[n].to:i.to])
		if !text || at+wide+len(" +") > widest {
			out = append(out, edit{i.from, i.from, "\n"})
			at = 0
		}
		at += wide
	}
	return out
}

// fill puts as many plain items on each line as fit.
func (p *page) fill(l list) (out []edit) {
	start, _ := p.lineOf(l.open)
	indent := width(p.src[start:l.open]) - width(bytes.TrimLeft(p.src[start:l.open], "\t")) + tab
	at := widest
	before, gap := l.open+1, ""
	for _, i := range l.items {
		wide := width(p.src[i.from:i.to]) + len(", ")
		if at+wide > widest {
			gap, at = strings.TrimSpace(gap)+"\n", indent
		}
		if !p.comment(before, i.from) {
			out = append(out, edit{before, i.from, gap})
		}
		at, before, gap = at+wide, i.to, ", "
	}
	return append(out, edit{before, l.end, ",\n"})
}

// best is the list to break on a line that is too long: the outermost, and the
// widest of those beside each other. A call that ends in a function or a
// literal keeps its other arguments where they are, if they fit, and the
// function or the literal is broken.
func (p *page) best(from int, lists []list) list {
	outer := slices.DeleteFunc(slices.Clone(lists), func(l list) bool {
		return slices.ContainsFunc(lists, func(o list) bool {
			return o.open < l.open && l.end < o.end
		})
	})
	out := slices.MaxFunc(outer, func(a, b list) int { return (a.end - a.open) - (b.end - b.open) })
	for p.mayTrail(out) {
		last := out.items[len(out.items)-1]
		i := slices.IndexFunc(lists, func(l list) bool {
			return l.open >= last.from && l.end == last.to-1
		})
		if i < 0 || width(p.src[from:lists[i].open+1]) > p.most(from) {
			break
		}
		out = lists[i]
	}
	return out
}
