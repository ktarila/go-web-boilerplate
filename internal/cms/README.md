# cms

*In Symfony: Sonata or EasyAdmin pages. There is no equivalent component.*

This package manages the public website. A page consists of blocks, which are edited in the
application and published when they are ready.

Each page has two copies of its content, a draft and a published copy. Saving a page changes the
draft, and publishing replaces the published copy with the draft. Visitors see the published copy.

| | |
|---|---|
| `blocks.go` | the types of block and their validation |
| `actions.go` | saving, publishing, unpublishing, discarding, and uploading a picture |
| `cms.go` | the types, and the functions shared by the actions |
| `site.go` | the menu and footer |
| `voter.go` | the permissions of editors and administrators |
| `seed.go` | the first pages, which are added by `make db-seed` |

The content is stored as JSON in one column. Each block is a Go struct that is validated before it is
saved, and the React types are generated from these structs.

**To add a type of block:**

1. In `blocks.go`, add a struct with a `check` method, a field on `Block`, and its name in the `enum` tag.
   The number of items that a list may have is written in its `count` tag.
2. Run `make openapi`, which generates the React types and limits.
3. In React, `make web-check` now reports the three places that need the new type: its appearance
   (`VIEWS` in `features/site/Blocks.tsx`), its form (`FORMS` in `features/website/BlockForm.tsx`), and its name
   and an empty block to start from (`KINDS` in `features/website/kinds.ts`).
