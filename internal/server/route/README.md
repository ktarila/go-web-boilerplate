# server/route

*In Symfony: `#[Route]` and `access_control`.*

This package defines the type that describes a route: its address, who may call it, its handler, and its documentation.

```go
{
	Method:  put,
	Path:    "/api/v1/cms/pages/{id}",
	Auth:    route.AuthRequired,
	Access:  []domain.Role{domain.RoleEditor},
	Handler: h.savePage,
	Doc: route.Doc{
		OperationID: "savePage",
		Summary:     "Replace a page's draft.",
		…
	},
},
```

`Table.Validate` runs when the application starts, and reports an error for a route that does not declare who may call it.

The `OperationID` is also used in React. For example, `<Can op="savePage">` shows its contents to users whose roles
allow the operation.
