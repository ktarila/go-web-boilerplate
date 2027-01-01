package tracing

import (
	"path"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"go.opentelemetry.io/otel/attribute"
)

// Place is a function or method of ours, and where it is.
type Place struct {
	function string // with its package, such as github.com/…/internal/users.(*Users).List
	file     string // from the project's folder; "" when Go does not say
	line     int
	name     string // for people: users.Users.List
}

// module is the start of every package's path in this project.
var module = strings.TrimSuffix(reflect.TypeFor[Place]().PkgPath(), "internal/tracing")

// inside is what the compiler adds to the name of a function within another, and to that of
// a method that is passed as a value.
var inside = regexp.MustCompile(`(\.func\d|\.gowrap\d|-range\d|-fm$).*$`)

// PlaceOf is where a function is. For a method passed as a value, Go knows only its name.
func PlaceOf(fn any) Place {
	pc := reflect.ValueOf(fn).Pointer()
	f := runtime.FuncForPC(pc)
	if f == nil {
		return Place{function: "unknown", name: "unknown"}
	}
	file, line := f.FileLine(pc)
	return placeOf(f.Name(), file, line)
}

func placeOf(function, file string, line int) Place {
	p := Place{function: inside.ReplaceAllString(function, "")}
	p.name = nameOf(p.function)
	if folder, ours := strings.CutPrefix(packageOf(function), module); ours &&
		strings.HasSuffix(file, ".go") {
		folder = strings.TrimSuffix(folder, "_test") // tests may have a package of their own
		p.file, p.line = path.Join(folder, path.Base(file)), line
	}
	return p
}

// packageOf is the path of a function's package.
func packageOf(function string) string {
	slash := strings.LastIndex(function, "/") + 1
	name, _, _ := strings.Cut(function[slash:], ".")
	return function[:slash] + name
}

// short is the name for people.
func (p Place) short() string { return p.name }

func nameOf(function string) string {
	name := function[strings.LastIndex(function, "/")+1:]
	return strings.NewReplacer("(*", "", ")", "", "[...]", "").Replace(name)
}

// attributes are OpenTelemetry's own names, which services know.
func (p Place) attributes() []attribute.KeyValue {
	out := []attribute.KeyValue{attribute.String("code.function.name", p.short())}
	if p.file != "" {
		out = append(
			out,
			attribute.String("code.file.path", p.file),
			attribute.Int("code.line.number", p.line),
		)
	}
	return out
}

// below are the packages between an action and its queries, and around a handler, which say
// nothing about a request that every other does not.
var below = map[string]bool{
	"internal/tracing":           true,
	"internal/postgres":          true,
	"internal/server":            true,
	"internal/server/middleware": true,
}

// deepest is how many functions of a stack are looked at.
const deepest = 64

// frame is one of our functions in a stack.
type frame struct {
	folder string
	at     Place
}

// frames has the functions of ours at each place in the program that has been looked up. It
// has no more than the program has calls, and looking one up takes far longer than finding it.
var frames sync.Map // from uintptr to []frame: more than one where Go has inlined a call

func framesAt(pc uintptr) []frame {
	if known, ok := frames.Load(pc); ok {
		return known.([]frame)
	}
	var out []frame
	all := runtime.CallersFrames([]uintptr{pc})
	for {
		f, more := all.Next()
		if folder, ours := strings.CutPrefix(packageOf(f.Function), module); ours {
			out = append(out, frame{folder, placeOf(f.Function, f.File, f.Line)})
		}
		if !more {
			break
		}
	}
	frames.Store(pc, out)
	return out
}

func eachCaller(fn func(folder string, at Place) (more bool)) {
	var pcs [deepest]uintptr
	for _, pc := range pcs[:runtime.Callers(3, pcs[:])] {
		for _, f := range framesAt(pc) {
			if !fn(f.folder, f.at) {
				return
			}
		}
	}
}

// callers is our functions that led here, the nearest first, up to the handler if there is
// one. The line of each is where it calls the next.
func callers(handler string) (out []Place) {
	eachCaller(func(folder string, at Place) bool {
		if below[folder] || len(out) > 0 && out[len(out)-1].function == at.function {
			return true
		}
		out = append(out, at)
		return at.function != handler
	})
	return out
}

// entry is where the work came into the module that asked for the transaction: its action,
// and not a helper that the action called.
func entry(path []Place, handler string) Place {
	at := path[0]
	for _, p := range path[1:] {
		if p.function == handler || packageOf(p.function) != packageOf(at.function) {
			break
		}
		at = p
	}
	return at
}

func callerIn(folder string) (found Place, ok bool) {
	eachCaller(func(in string, at Place) bool {
		if in == folder {
			found, ok = at, true
		}
		return !ok
	})
	return found, ok
}

func stack(path []Place) string {
	var b strings.Builder
	for _, p := range path {
		b.WriteString(p.short() + "\n\t" + p.file + ":" + strconv.Itoa(p.line) + "\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}
