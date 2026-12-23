# cli

*In Symfony: Console commands.*

The command line, built with [cobra](https://cobra.dev), which takes the place
of Symfony Console. There is one file per command, named after it: `db:migrate`
is `db_migrate.go`.

| | |
|---|---|
| `app.go` | the list of commands, and what they share |
| `style.go` | `Success`, `Ask`, `Table`: `SymfonyStyle`, in short |
| `serve.go`, `worker.go` | the two that run until stopped |
| `project_init.go` | `make init`: renames a fresh clone. Delete it once you have |

A command calls the same modules as the API, so the same rules apply and the
audit log names whoever ran it.

**To add a command:** write a function that returns a `*cobra.Command`, and add
it to `commands` in `app.go`:

```go
func ticketCountCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "ticket:count",
		Short: "Count the open tickets",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				n, err := p.Tickets.Counts(cmd.Context(), a.Actor())
				if err != nil {
					return err
				}
				a.Success("%d open", n["open"])
				return nil
			})
		},
	}
}
```

`a.with` opens the modules and closes them again. A command that needs an option
adds it with `c.Flags().StringVar`, as in `user_create.go`.
