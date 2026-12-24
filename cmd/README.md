# cmd

*In Symfony: `bin/console` and `public/index.php`.*

This folder contains the entry point of the program, and one tool. `app/main.go` calls
[`internal/cli`](../internal/cli), which defines every command. The web server, the
worker, and the commands are parts of one binary, so they always run the same version
of the code.

```sh
go run ./cmd/app            # list the commands
go run ./cmd/app serve      # the web server, and the worker with it
```

`layout` is the tool. `make fmt` runs it over the Go code to break long lines, which
`gofmt` leaves alone, and `make lint` checks with it. It changes only line breaks and the
comma before a closing bracket, and refuses to write a file whose code would change. The
style is in [`AGENTS.md`](../AGENTS.md), "How code is laid out".

A second program can be added in its own folder, such as `cmd/importer/main.go`.
