package domain

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Filters are what narrows a list, by name, as a request says them: in the
// address of a page of it, or in the body that asks for its spreadsheet.
type Filters map[string]string

// Filter is one filter a list understands.
type Filter struct {
	Name string
	Type string // string, integer or boolean
	Enum []string
	Doc  string
}

// A list says what narrows it once, in its Search struct:
//
//	type Search struct {
//		Place string `query:"place" enum:"open,closed"`
//		Mine  bool   `query:"mine" doc:"Only those assigned to you."`
//		domain.Paging
//	}
//
// The route describes these fields, and the list's page and its spreadsheet
// are both read with ReadFilters, so the two cannot disagree. A field is a
// string, bool, int, a *bool for "either", or a *time.Time for a day; "to,end"
// is the end of that day. Any other type panics, as soon as a route names it.

// ReadFilters is f as a list's Search. What is blank, unknown or cannot be
// read narrows nothing.
func ReadFilters[T any](f Filters) (out T) {
	eachFilter(
		reflect.ValueOf(&out).Elem(),
		func(name string, end bool, v reflect.Value, _ reflect.StructTag) {
			text := f[name]
			if text == "" {
				return
			}
			switch v.Interface().(type) {
			case string:
				v.SetString(text)
			case int:
				n, _ := strconv.Atoi(text)
				v.SetInt(int64(n))
			case bool:
				v.SetBool(text == "true")
			case *bool:
				if b, err := strconv.ParseBool(text); err == nil {
					v.Set(reflect.ValueOf(&b))
				}
			case *time.Time:
				if day, err := ParseDay(text, end); err == nil {
					v.Set(reflect.ValueOf(&day))
				}
			}
		},
	)
	return out
}

// FiltersOf is what a list's Search understands, its paging left out.
func FiltersOf[T any]() []Filter {
	var out []Filter
	var zero T
	eachFilter(
		reflect.ValueOf(&zero).Elem(),
		func(name string, _ bool, v reflect.Value, tag reflect.StructTag) {
			f := Filter{Name: name, Type: "string", Doc: tag.Get("doc")}
			switch v.Interface().(type) {
			case int:
				f.Type = "integer"
			case bool, *bool:
				f.Type = "boolean"
			}
			if enum := tag.Get("enum"); enum != "" {
				f.Enum = strings.Split(enum, ",")
			}
			if name != "page" && name != "size" && name != "sort" {
				out = append(out, f)
			}
		},
	)
	return out
}

// ParseDay is when a day such as 2026-12-31 starts in Zone, or when it is over.
func ParseDay(text string, end bool) (time.Time, error) {
	t, err := time.ParseInLocation(time.DateOnly, text, Zone)
	if err == nil && end {
		t = t.AddDate(0, 0, 1)
	}
	return t, err
}

// eachFilter visits the fields of a Search that have a query tag, and those of
// the structs within it.
func eachFilter(
	s reflect.Value,
	visit func(name string, end bool, v reflect.Value, tag reflect.StructTag),
) {
	for i := range s.NumField() {
		field, v := s.Type().Field(i), s.Field(i)
		if field.Anonymous {
			eachFilter(v, visit)
			continue
		}
		name, option, _ := strings.Cut(field.Tag.Get("query"), ",")
		if name == "" {
			continue
		}
		switch v.Interface().(type) {
		case string, int, bool, *bool, *time.Time:
			visit(name, option == "end", v, field.Tag)
		default:
			panic(fmt.Sprintf("%s.%s: a filter cannot be a %s", s.Type(), field.Name, v.Type()))
		}
	}
}
