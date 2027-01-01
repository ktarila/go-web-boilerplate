# frontend

_In Symfony: `assets/`._

This folder contains the React app: the public website, the pages for signed-in users, and the administration pages. It communicates
with the Go server through the JSON API, and is embedded in the binary when the application is built.

| `src/`                          |                                              |
| ------------------------------- | -------------------------------------------- |
| [`features/`](src/features)     | the pages, with one folder per subject       |
| [`components/`](src/components) | the components shared by the pages           |
| [`api/`](src/api)               | the typed client, generated from the server  |
| [`auth/`](src/auth)             | the session, and the permissions of the user |
| [`live/`](src/live)             | live updates                                 |
| [`routes/`](src/routes)         | the address of each page                     |
| [`styles/`](src/styles)         | the colours, font, and theme                 |
| [`lib/`](src/lib)               | small shared functions                       |
| [`dev/`](src/dev)               | the Dev toolbar, which only `make dev` has   |

`e2e/` contains the browser tests, which are run with `make e2e`. They use the compiled application, and check the accessibility of the
main pages in light and dark themes at desktop and phone sizes.

`make dev` serves the app at http://localhost:5190 and reloads it when a file is saved. `make web-check` runs the type check, lint, tests,
and build.
