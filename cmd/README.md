# cmd

*In Symfony: `bin/console` and `public/index.php`.*

This folder contains the entry point of the program. `app/main.go` calls
[`internal/cli`](../internal/cli), which defines every command. The web server, the
worker, and the commands are parts of one binary, so they always run the same version
of the code.

```sh
go run ./cmd/app            # list the commands
go run ./cmd/app serve      # the web server, and the worker with it
```

A second program can be added in its own folder, such as `cmd/importer/main.go`.
