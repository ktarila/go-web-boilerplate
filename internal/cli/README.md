# cli

*In Symfony: Console commands.*

This package contains the command line, which is built with [cobra](https://cobra.dev) in place of
Symfony Console. Each command has its own file, which is named after the command. For example,
`db:migrate` is in `db_migrate.go`.

| | |
|---|---|
| `app.go` | the list of commands, and the functions they share |
| `style.go` | `Success`, `Ask`, and `Table`, which are similar to `SymfonyStyle` |
| `serve.go`, `worker.go` | the commands that run until they are stopped |
| `project_init.go` | `make init`, which renames a new clone. It can be deleted afterwards |

Commands call the same modules as the API. Thus, the same rules apply, and the audit log records
the name of the user who ran the command.

**To add a command:** write a function that returns a `*cobra.Command`, and add it to `commands` in
`app.go`:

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

`a.with` opens the modules and closes them when the command ends. Options are added with
`c.Flags().StringVar`, as shown in `user_create.go`.
