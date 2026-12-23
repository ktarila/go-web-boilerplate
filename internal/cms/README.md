# cms

*In Symfony: EasyAdmin or Sonata pages; there is no component for it.*

The public website: pages made of blocks, edited in the app and published when
ready.

A page keeps two copies of its content, a draft and what is live. Saving changes
the draft. Publishing copies it across. Visitors only ever get the live copy.

| | |
|---|---|
| `blocks.go` | the kinds of block, and what each may hold |
| `actions.go` | save, publish, unpublish, discard, upload a picture |
| `cms.go` | the types, and reading a page |
| `site.go` | the menu and footer |
| `voter.go` | who may edit: editors and admins |
| `seed.go` | the first pages, added by `make db-seed` |

The content is JSON in one column, but its shape is not loose: a block is a Go
struct, checked before it is saved, and the React types are generated from it.

**To add a kind of block:**

1. In `blocks.go`: a struct with a `check` method, a field on `Block`, its name in
   the `enum` tag, and a line in `contents`.
2. `make openapi`, which gives React the type.
3. In React: how it looks (`features/site/Blocks.tsx`), and its form and an empty
   one to start from (`features/website/BlockForm.tsx` and `kinds.ts`).
