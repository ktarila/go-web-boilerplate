# cmd

*In Symfony: `bin/console` and `public/index.php`.*

The program starts here, and does almost nothing here: `app/main.go` hands over
to [`internal/cli`](../internal/cli), which holds every command. There is one
binary, so the web server, the worker and the commands always run the same code.

```sh
go run ./cmd/app            # list the commands
go run ./cmd/app serve      # the web server, and the worker with it
```

A second program would be a second folder, such as `cmd/importer/main.go`.
