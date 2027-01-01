# lib

This folder contains small shared functions for dates, roles, class names, the light and dark themes, and downloading a file.

Dates are formatted with `date.ts` and numbers with `number.ts`, so that they have the same format on every page. ESLint refuses
`toLocaleString` and `Intl` anywhere else. `roles.ts` contains the name of each role, and has to
match `internal/domain/roles.go`.
