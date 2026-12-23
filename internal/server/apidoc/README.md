# server/apidoc

*In Symfony: NelmioApiDocBundle.*

This package generates the OpenAPI document from the route table and the Go types that it refers to, so separate
annotations are not needed.

`make openapi` saves the document as `api/openapi.json` and generates the TypeScript types of the React app from it. If a
field is renamed in Go, TypeScript reports the code that uses the old name. The checks in CI fail if either file is out of
date.

A field is required unless its tag contains `omitempty`. The permitted values can be listed in a tag, such as
`enum:"low,normal,high"`.
