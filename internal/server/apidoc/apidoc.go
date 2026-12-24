// Package apidoc builds the OpenAPI 3.1 document from the route table.
//
// Nothing here is written by hand: paths, operations, who may call them
// (security + the x-access extension), and every request/response schema
// come from the route.Endpoint declarations and the Go types they name, so
// the document is a description of the server rather than a promise about
// it. The frontend generates its typed client and its permission table from
// this document, so a route's access rule reaches the UI
// without being restated there.
//
// Schema rules, read off the Go types by reflection:
//   - a field is required unless its json tag says omitempty;
//   - a pointer is nullable (T | null), so optional values are explicit;
//   - `enum:"a,b,c"` on a string field becomes an enum;
//   - `count:"1,4"` on a list becomes minItems and maxItems;
//   - decimal.Decimal is a string in format "decimal" — money never travels
//     as a float.
package apidoc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/shopspring/decimal"

	"github.com/ktarila/go-web-boilerplate/internal/server/route"
	"github.com/ktarila/go-web-boilerplate/internal/validate"
)

// Info is the document's title and version.
type Info struct {
	Title   string
	Version string
}

// Build renders the document as indented JSON. problem is a zero value of
// the error body every non-2xx response carries.
func Build(table route.Table, info Info, problem any) ([]byte, error) {
	g := &gen{
		components: map[string]any{},
		names:      map[reflect.Type]string{},
		owners:     map[string]reflect.Type{},
	}
	problemRef, err := g.schema(reflect.TypeOf(problem))
	if err != nil {
		return nil, err
	}

	paths := map[string]map[string]any{}
	for _, e := range table {
		op, err := g.operation(e, problemRef)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Key(), err)
		}
		p := openAPIPath(e.Path)
		if paths[p] == nil {
			paths[p] = map[string]any{}
		}
		paths[p][strings.ToLower(e.Method)] = op
	}

	doc := map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": info.Title, "version": info.Version},
		"paths":   paths,
		"components": map[string]any{
			"schemas": g.components,
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
				},
			},
		},
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func (g *gen) operation(e route.Endpoint, problemRef map[string]any) (map[string]any, error) {
	d := e.Doc
	op := map[string]any{
		"operationId": d.OperationID,
		"summary":     d.Summary,
		"tags":        []string{tag(e.Path)},
	}

	var params []any
	for _, name := range pathParams(e.Path) {
		params = append(params, map[string]any{
			"name":     name,
			"in":       "path",
			"required": true,
			"schema":   map[string]any{"type": "string", "format": "uuid"},
		})
	}
	for _, q := range d.Query {
		s := map[string]any{"type": q.Type}
		if len(q.Enum) > 0 {
			s["enum"] = q.Enum
		}
		p := map[string]any{"name": q.Name, "in": "query", "required": false, "schema": s}
		if q.Description != "" {
			p["description"] = q.Description
		}
		params = append(params, p)
	}
	if len(params) > 0 {
		op["parameters"] = params
	}

	switch {
	case d.Upload:
		op["requestBody"] = map[string]any{
			"required": true,
			"content": map[string]any{
				"multipart/form-data": map[string]any{
					"schema": map[string]any{
						"type":     "object",
						"required": []string{"file"},
						"properties": map[string]any{
							"file": map[string]any{"type": "string", "format": "binary"},
						},
					},
				},
			},
		}
	case d.Request != nil:
		s, err := g.schema(reflect.TypeOf(d.Request))
		if err != nil {
			return nil, err
		}
		op["requestBody"] = map[string]any{
			"required": true,
			"content":  map[string]any{"application/json": map[string]any{"schema": s}},
		}
	}

	status := d.Status
	if status == 0 {
		status = http.StatusOK
	}
	success := map[string]any{"description": http.StatusText(status)}
	if len(d.Produces) > 0 {
		content := map[string]any{}
		for _, ct := range d.Produces {
			content[ct] = map[string]any{
				"schema": map[string]any{"type": "string", "format": "binary"},
			}
		}
		success["content"] = content
	}
	if d.Response != nil {
		s, err := g.schema(reflect.TypeOf(d.Response))
		if err != nil {
			return nil, err
		}
		success["content"] = map[string]any{"application/json": map[string]any{"schema": s}}
	}
	op["responses"] = map[string]any{
		strconv.Itoa(status): success,
		"default": map[string]any{
			"description": "An error, as an RFC 9457 problem document.",
			"content":     map[string]any{"application/json": map[string]any{"schema": problemRef}},
		},
	}

	switch e.Auth {
	case route.AuthRequired:
		op["security"] = []any{map[string]any{"bearerAuth": []string{}}}
		roles := []string{}
		for _, r := range e.Access {
			roles = append(roles, string(r))
		}
		// x-access is what the frontend's permission table is generated
		// from: an empty list means any signed-in account.
		op["x-access"] = map[string]any{"auth": "required", "roles": roles}
	default:
		op["security"] = []any{}
		op["x-access"] = map[string]any{"auth": "public"}
	}
	return op, nil
}

type gen struct {
	components map[string]any
	names      map[reflect.Type]string
	owners     map[string]reflect.Type
}

var (
	decimalType    = reflect.TypeOf(decimal.Decimal{})
	timeType       = reflect.TypeOf(time.Time{})
	rawMessageType = reflect.TypeOf(json.RawMessage{})
)

func (g *gen) schema(t reflect.Type) (map[string]any, error) {
	switch {
	case t == decimalType:
		return map[string]any{"type": "string", "format": "decimal"}, nil
	case t == timeType:
		return map[string]any{"type": "string", "format": "date-time"}, nil
	case t == rawMessageType:
		// json.RawMessage is a []byte whose (Un)MarshalJSON pass the bytes
		// through verbatim as embedded JSON, not the base64 string every
		// other []byte becomes on the wire (the reflect.Slice/Uint8 case
		// below) — described as "any value" since its shape depends on the
		// field.
		return map[string]any{}, nil
	}
	switch t.Kind() {
	case reflect.Pointer:
		inner, err := g.schema(t.Elem())
		if err != nil {
			return nil, err
		}
		return nullable(inner), nil
	case reflect.String:
		return map[string]any{"type": "string"}, nil
	case reflect.Bool:
		return map[string]any{"type": "boolean"}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}, nil
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}, nil
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			return map[string]any{"type": "string", "format": "byte"}, nil
		}
		items, err := g.schema(t.Elem())
		if err != nil {
			return nil, err
		}
		return map[string]any{"type": "array", "items": items}, nil
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return nil, fmt.Errorf("map key %s is not a string", t.Key())
		}
		values, err := g.schema(t.Elem())
		if err != nil {
			return nil, err
		}
		return map[string]any{"type": "object", "additionalProperties": values}, nil
	case reflect.Interface:
		return map[string]any{}, nil
	case reflect.Struct:
		return g.object(t)
	}
	return nil, fmt.Errorf("no schema for %s", t)
}

// object registers a named struct as a component and returns a $ref to it.
func (g *gen) object(t reflect.Type) (map[string]any, error) {
	if name, ok := g.names[t]; ok {
		return ref(name), nil
	}
	name := componentName(t)
	if other, taken := g.owners[name]; taken && other != t {
		return nil, fmt.Errorf("component name %q is used by both %s and %s", name, other, t)
	}
	g.names[t] = name
	g.owners[name] = t

	props := map[string]any{}
	required := []string{}
	if err := g.fields(t, props, &required); err != nil {
		return nil, err
	}
	sort.Strings(required)
	obj := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		obj["required"] = required
	}
	g.components[name] = obj
	return ref(name), nil
}

func (g *gen) fields(t reflect.Type, props map[string]any, required *[]string) error {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			if err := g.fields(f.Type, props, required); err != nil {
				return err
			}
			continue
		}
		if !f.IsExported() {
			continue
		}
		tagv := f.Tag.Get("json")
		if tagv == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tagv, ",")
		if name == "" {
			name = f.Name
		}
		s, err := g.schema(f.Type)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", t.Name(), f.Name, err)
		}
		if enum := f.Tag.Get("enum"); enum != "" {
			s = withEnum(s, strings.Split(enum, ","))
		}
		if tag, ok := f.Tag.Lookup("count"); ok {
			least, most, err := validate.Limits(tag)
			if err != nil {
				return fmt.Errorf("%s.%s: %w", t.Name(), f.Name, err)
			}
			s["minItems"], s["maxItems"] = least, most
		}
		props[name] = s
		if !strings.Contains(opts, "omitempty") {
			*required = append(*required, name)
		}
	}
	return nil
}

func withEnum(s map[string]any, values []string) map[string]any {
	if s["type"] == "string" {
		s["enum"] = values
		return s
	}
	// A nullable string: put the enum on the string branch.
	if anyOf, ok := s["anyOf"].([]any); ok {
		for _, branch := range anyOf {
			if b, ok := branch.(map[string]any); ok && b["type"] == "string" {
				b["enum"] = values
			}
		}
	}
	if types, ok := s["type"].([]string); ok && len(types) == 2 {
		s["enum"] = append(append([]any{}, toAny(values)...), nil)
	}
	return s
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

func nullable(s map[string]any) map[string]any {
	if t, ok := s["type"].(string); ok && len(s) <= 2 {
		out := map[string]any{"type": []string{t, "null"}}
		if f, ok := s["format"]; ok {
			out["format"] = f
		}
		return out
	}
	return map[string]any{"anyOf": []any{s, map[string]any{"type": "null"}}}
}

func ref(name string) map[string]any {
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

var genericArgs = regexp.MustCompile(`^([^\[]+)\[(.*)\]$`)

// componentName turns a Go type name into a schema name: personJSON →
// Person, createPersonRequest → CreatePersonRequest, pageJSON[personJSON] →
// PersonPage.
func componentName(t reflect.Type) string {
	return cleanName(t.Name())
}

func cleanName(n string) string {
	if m := genericArgs.FindStringSubmatch(n); m != nil {
		var args []string
		for _, a := range strings.Split(m[2], ",") {
			if i := strings.LastIndex(a, "."); i >= 0 {
				a = a[i+1:]
			}
			args = append(args, cleanName(a))
		}
		return strings.Join(args, "") + cleanName(m[1])
	}
	n = strings.TrimSuffix(n, "JSON")
	if n == "" {
		return n
	}
	r := []rune(n)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

var pathParam = regexp.MustCompile(`\{([a-zA-Z_]+)\}`)

func pathParams(p string) []string {
	var out []string
	for _, m := range pathParam.FindAllStringSubmatch(p, -1) {
		out = append(out, m[1])
	}
	return out
}

// openAPIPath strips a ServeMux trailing wildcard ("{rest...}") if any;
// plain {id} segments are already OpenAPI's syntax.
func openAPIPath(p string) string { return strings.ReplaceAll(p, "...}", "}") }

// tag groups operations by the first segment after /api/v1/.
func tag(p string) string {
	rest := strings.TrimPrefix(p, "/api/v1/")
	seg, _, _ := strings.Cut(rest, "/")
	return seg
}
