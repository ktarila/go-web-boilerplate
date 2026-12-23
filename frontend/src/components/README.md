# components

What pages are made of. Use these before making anything new, so that every page
looks and behaves alike.

|           |                                                    |
| --------- | -------------------------------------------------- |
| `ui/`     | buttons, fields, tables, cards, dialogs, messages  |
| `layout/` | the sidebar, the top bar, the public site's header |
| `editor/` | the text editor, downloaded only when needed       |

Sign in as an admin and open http://localhost:5190/app/design to see them all.

- **A list page** is `PageHeader`, then `Table`. `useFilters` keeps the search, the
  filters and the page number in the address.
- **A page that loads something** wraps it in `Loaded`, which handles waiting,
  failure and "nothing here".
- **A status** is a `StatusPill` with a tone, never a colour of your own.

**To add a page to the menu:** a line in `layout/menu.ts`.
