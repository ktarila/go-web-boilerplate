# features

This folder contains the pages, with one folder per subject, similar to `internal/` on the server.

|                                                     |                                                          |
| --------------------------------------------------- | -------------------------------------------------------- |
| `tickets/`                                          | **the example feature**, with a list, a page, and a form |
| `app/`                                              | the dashboard, and the page that shows the components    |
| `admin/`                                            | users, settings, jobs, emails, and the audit log         |
| `website/`                                          | editing the public website                               |
| `site/`                                             | the public website                                       |
| `account/`, `sign-in/`, `notifications/`, `search/` | the pages described by their names                       |

A feature may use `components`, `api`, `auth`, and `lib`. Code that is needed by two features should be moved to one of these folders.

**To add a feature:** create a folder, add its address to `routes/index.tsx`, and add a line to `components/layout/menu.ts`.
