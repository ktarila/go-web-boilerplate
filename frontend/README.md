# frontend

_In Symfony: `assets/`._

The React app: the public website, the signed-in pages and the admin pages. It
talks to the Go server only through the JSON API, and is built into the binary.

| `src/`                          |                                             |
| ------------------------------- | ------------------------------------------- |
| [`features/`](src/features)     | the pages, one folder per subject           |
| [`components/`](src/components) | what pages are made of                      |
| [`api/`](src/api)               | the typed client, generated from the server |
| [`auth/`](src/auth)             | the session, and what the person may do     |
| [`live/`](src/live)             | keeping open pages up to date               |
| [`routes/`](src/routes)         | which address shows which page              |
| [`styles/`](src/styles)         | the colours, the font and the theme         |
| [`lib/`](src/lib)               | small shared functions                      |

`e2e/` holds the browser tests (`make e2e`), which run against the real binary and
check every page for accessibility, in light and dark, on desktop and phone.

`make dev` serves it at http://localhost:5190 and reloads as you save.
`make web-check` runs the type check, lint, tests and build.
