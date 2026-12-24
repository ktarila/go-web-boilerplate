package route_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
	"github.com/ktarila/go-web-boilerplate/internal/server/route"
)

func good() route.Endpoint {
	return route.Endpoint{
		Method:  "GET",
		Path:    "/x",
		Auth:    route.AuthRequired,
		Access:  route.AnyUser,
		Handler: func(http.ResponseWriter, *http.Request) {},
		Doc:     route.Doc{OperationID: "x", Summary: "X."},
	}
}

func TestATableThatLeavesSomethingUndecidedIsRefused(t *testing.T) {
	if err := (route.Table{good()}).Validate(); err != nil {
		t.Fatalf("a good table was refused: %v", err)
	}
	for want, spoil := range map[string]func(*route.Endpoint){
		"Auth is not set":     func(e *route.Endpoint) { e.Auth = route.AuthUnset },
		"Access is not set":   func(e *route.Endpoint) { e.Access = nil },
		"unknown role":        func(e *route.Endpoint) { e.Access = []domain.Role{"king"} },
		"public route cannot": func(e *route.Endpoint) { e.Auth = route.AuthPublic },
		"Handler is nil":      func(e *route.Endpoint) { e.Handler = nil },
		"must start with /":   func(e *route.Endpoint) { e.Path = "x" },
		"Summary is empty":    func(e *route.Endpoint) { e.Doc.Summary = "" },
		"OperationID is empty": func(e *route.Endpoint) {
			e.Doc.OperationID = ""
		},
	} {
		e := good()
		spoil(&e)
		if err := (route.Table{e}).Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
	err := (route.Table{good(), good()}).Validate()
	if err == nil ||
		!strings.Contains(err.Error(), "declared more than once") ||
		!strings.Contains(err.Error(), "already used by") {
		t.Errorf("a repeated route: %v", err)
	}
}
