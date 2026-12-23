# features

The pages, one folder per subject, like `internal/` on the server.

|                                                     |                                                           |
| --------------------------------------------------- | --------------------------------------------------------- |
| `tickets/`                                          | **the example**: a list, a page and a form. Copy this one |
| `app/`                                              | the dashboard, and the design page                        |
| `admin/`                                            | users, settings, jobs, emails, the audit log              |
| `website/`                                          | editing the website                                       |
| `site/`                                             | the website as visitors see it                            |
| `account/`, `sign-in/`, `notifications/`, `search/` | what they say                                             |

A feature may use `components`, `api`, `auth` and `lib`. Avoid importing from
another feature: move what they share up instead.

**To add one:** make the folder, then add its address in `routes/index.tsx` and its
line in `components/layout/menu.ts`.
