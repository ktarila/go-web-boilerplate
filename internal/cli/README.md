# cli

*In Symfony: Console commands.*

This package contains the command line, which is built with [cobra](https://cobra.dev) in place of
Symfony Console. Each command has its own file, which is named after the command. For example,
`db:migrate` is in `db_migrate.go`.

| | |
|---|---|
| `app.go` | the list of commands, and the functions they share |
| `style.go` | `Success`, `Next`, `Ask`, and `Table`, which are similar to `SymfonyStyle`. Colour comes from [`style`](../style/README.md) |
| `progress.go` | the spinner shown while code is generated and checked |
| `serve.go`, `worker.go` | the commands that run until they are stopped |
| `logs.go` | sends the logs of those two commands to a [monitoring service](../metrics/README.md#logs) |
| `project_init.go` | `make init`, which renames a new clone. It can be deleted afterwards, with its line in `app.go` |
| `project_init_git.go` | the history of its own that `make init` gives the clone |
| `import_new.go` | `make import`, which writes an [import](../filereader/README.md) into a feature |
| `gotenberg_add.go` | `make add-gotenberg`, which adds PDFs |
| `social_add.go` | `make social-logins`, which adds signing in with Google and Microsoft |
| `feature_new.go` | `make feature`, which writes a new feature with [`scaffold`](../scaffold/README.md) |

Commands call the same modules as the API. Thus, the same rules apply, and the audit log records
the name of the user who ran the command.

**To add a command:** write a function that returns a `*cobra.Command`, and add it to `commands` in
`app.go`:

```go
func userCountCmd(a *App) *cobra.Command {
	return &cobra.Command{
		Use:   "user:count",
		Short: "Count the users",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.with(cmd.Context(), func(p *app.App) error {
				page, err := p.Users.List(cmd.Context(), a.Actor(), users.Search{})
				if err != nil {
					return err
				}
				a.Success("%d users", page.Total)
				return nil
			})
		},
	}
}
```

Colour and the spinner appear only on a terminal, and `NO_COLOR` turns colour off. Thus, what a script or a pipe
reads is plain text.

`a.with` opens the modules and closes them when the command ends. Options are added with
`c.Flags().StringVar`, as shown in `user_create.go`.
