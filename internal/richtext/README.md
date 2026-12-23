# richtext

*In Symfony: HtmlSanitizer.*

This package cleans HTML from the text editor before it is saved. It keeps the elements that the editor can create, and
removes scripts, event handlers, styles other than alignment, and links that do not lead to a web page or an email address.

```go
in.HTML = richtext.Clean(in.HTML)
```

**To allow another element:** change the policy in this package and the editor in
`frontend/src/components/editor/extensions.ts` together.
