// Package route declares an endpoint: its URL, who may call it, what it does
// and how it is described. The server mounts these declarations and apidoc
// describes them, so the published document cannot drift from what the
// server enforces.
package route

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// AuthMode says whether a route needs a signed-in user. Its zero value is
// an error, so "public on purpose" and "forgot to decide" never look alike.
type AuthMode int

const (
	AuthUnset AuthMode = iota
	AuthRequired
	AuthPublic
)

// AnyUser says out loud that any signed-in user may call a route.
var AnyUser = []domain.Role{}

// Endpoint is one route.
type Endpoint struct {
	Method string
	Path   string // a net/http ServeMux pattern, e.g. /api/v1/admin/users/{id}
	Auth   AuthMode
	// Access is the roles let in; required when Auth is AuthRequired. Rules
	// about one record ("their own notice") are the voters', not the route's.
	Access  []domain.Role
	Handler http.HandlerFunc
	Doc     Doc
}

// Doc describes an endpoint for the OpenAPI document.
type Doc struct {
	OperationID string // names the generated client function; unique
	Summary     string
	Request     any      // zero value of the JSON body, or nil
	Upload      bool     // a multipart body with one "file" field
	Response    any      // zero value of the success body, or nil
	Produces    []string // content types of a success body that is not JSON
	Status      int      // success status; 200 when zero
	Query       []Param
}

// Param is one query parameter.
type Param struct {
	Name        string
	Type        string // string, integer or boolean
	Description string
	Enum        []string
}

// Key identifies an endpoint as the mux does.
func (e Endpoint) Key() string { return e.Method + " " + e.Path }

// Allows reports whether the actor's roles let them in.
func (e Endpoint) Allows(a domain.Actor) bool { return len(e.Access) == 0 || a.HasAny(e.Access) }

// Table is every endpoint.
type Table []Endpoint

// Validate reports everything wrong with the table. The app does not start
// with an invalid one: a route left open by mistake is invisible in testing.
func (t Table) Validate() error {
	var problems []string
	bad := func(e Endpoint, format string, args ...any) {
		problems = append(problems, e.Key()+": "+fmt.Sprintf(format, args...))
	}
	seen, ops := map[string]bool{}, map[string]string{}
	for _, e := range t {
		switch e.Auth {
		case AuthUnset:
			bad(e, "Auth is not set; say AuthRequired or AuthPublic")
		case AuthPublic:
			if e.Access != nil {
				bad(e, "a public route cannot have Access; an anonymous caller holds no role")
			}
		case AuthRequired:
			if e.Access == nil {
				bad(e, "Access is not set; use route.AnyUser for any signed-in user")
			}
			for _, r := range e.Access {
				if !slices.Contains(domain.Roles, r) {
					bad(e, "unknown role %q", r)
				}
			}
		}
		if e.Handler == nil {
			bad(e, "Handler is nil")
		}
		if !strings.HasPrefix(e.Path, "/") {
			bad(e, "Path must start with /")
		}
		if seen[e.Key()] {
			bad(e, "declared more than once")
		}
		seen[e.Key()] = true
		if e.Doc.Summary == "" {
			bad(e, "Doc.Summary is empty")
		}
		if op := e.Doc.OperationID; op == "" {
			bad(e, "Doc.OperationID is empty")
		} else if other, dup := ops[op]; dup {
			bad(e, "operation id %q is already used by %s", op, other)
		} else {
			ops[op] = e.Key()
		}
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("invalid route table:\n  %s", strings.Join(problems, "\n  "))
}
