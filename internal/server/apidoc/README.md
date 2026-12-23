# server/apidoc

*In Symfony: NelmioApiDocBundle.*

Writes the OpenAPI document from the route table and the Go types it names. There
are no annotations to keep up to date.

`make openapi` saves it as `api/openapi.json` and generates the React app's types
from that. Rename a field in Go, and TypeScript shows every place that used it.
CI fails if either file is out of date.

A field is required unless its tag says `omitempty`. An `enum:"low,normal,high"`
tag lists the values allowed.
