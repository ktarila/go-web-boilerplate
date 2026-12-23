# richtext

*In Symfony: HtmlSanitizer.*

Cleans HTML from the editor before it is saved. It keeps what the editor can make
and drops the rest: scripts, event handlers, styles, and links to anything but
web pages and email addresses.

```go
in.HTML = richtext.Clean(in.HTML)
```

Clean on the way in, always. **To allow more**, change the policy here and the
editor in `frontend/src/components/editor/extensions.ts` together.
