# server

*In Symfony: the HttpKernel.*

This package contains the web server, including the routes, the middleware, and the React app.

| | |
|---|---|
| `server.go` | creates the server and enforces the access declared by each route |
| `api/` | the routes and handlers (controllers) |
| `route/` | the type that describes a route |
| `middleware/` | the code that runs for every request (kernel events) |
| `core/` | reading and writing JSON, and converting errors into responses |
| `apidoc/` | the OpenAPI document (NelmioApiDocBundle) |
| `toolbar.go`, `exchange.go` | what the [Dev toolbar](../tracing/README.md#the-dev-toolbar) asks for, in development only |
| `docs.go`, `swagger/` | Swagger UI, at http://localhost:8090/api/docs/ |

A request passes through the following steps:

```
RequestID → placed → RequestLog → Measure → Recover → SecureHeaders → sameOrigin
  → the router → authenticate → gate → your handler
```

`authenticate` determines who is calling, and `gate` compares the caller's roles with the `Access` of the route.

The application does not start if a route does not declare who may call it.
