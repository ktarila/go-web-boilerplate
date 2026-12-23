# components

This folder contains the shared components. They should be used where possible, so that the pages have the same appearance and behaviour.

|           |                                                                |
| --------- | -------------------------------------------------------------- |
| `ui/`     | buttons, fields, tables, cards, dialogs, and messages          |
| `layout/` | the sidebar, the top bar, and the header of the public website |
| `editor/` | the text editor, which is downloaded when it is needed         |

The components are shown together at http://localhost:5190/app/design, which requires signing in.

- **A list page** consists of a `PageHeader` and a `Table`. `useFilters` stores the search, the filters, and the page number in the address.
- **A page that loads data** uses `Loaded`, which displays the loading and error states.
- **A status** is shown with a `StatusPill` and one of the defined tones.

**To add a page to the menu:** add a line to `layout/menu.ts`.
