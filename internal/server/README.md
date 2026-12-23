# server

*In Symfony: the HttpKernel.*

The web server: the routes, what every request passes through, and the React app.

| | |
|---|---|
| `server.go` | puts it together, and enforces what each route declares |
| `api/` | the routes and handlers (controllers) |
| `route/` | how a route is declared |
| `middleware/` | what every request passes through (kernel events) |
| `core/` | reading and writing JSON, and errors into responses |
| `apidoc/` | the OpenAPI document (NelmioApiDocBundle) |
| `docs.go`, `swagger/` | Swagger UI, at http://localhost:8090/api/docs/ |

A request goes through them in this order:

```
RequestID → placed → RequestLog → Recover → SecureHeaders → sameOrigin
  → the router → authenticate → gate → your handler
```

`authenticate` finds out who is calling. `gate` checks the route's `Access`. A
handler never has to remember either.

The app does not start with a route that does not say who may call it.
