# server/route

*In Symfony: `#[Route]` and `access_control`.*

This package defines the type that describes a route: its address, who may call it, its handler, and its documentation.

```go
{
	Method:  get,
	Path:    "/api/v1/admin/users/{id}",
	Auth:    route.AuthRequired,
	Access:  []domain.Role{domain.RoleAdmin},
	Handler: h.getUser,
	Doc: route.Doc{
		OperationID: "getUser",
		Summary:     "One user.",
		…
	},
},
```

`Table.Validate` runs when the application starts, and reports an error for a route that does not declare who may call it.

The `OperationID` is also used in React. For example, `<Can op="getUser">` shows its contents to users whose roles
allow the operation.
