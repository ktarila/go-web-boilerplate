# config

*In Symfony: `.env` and `parameters:`.*

This package reads the configuration from the environment when the application starts. If a value is
missing or invalid, the application stops and reports the name of the variable.

| | |
|---|---|
| `config.go` | `Config`, and the validation of each value |
| `dotenv.go` | reads `.env`. Variables that are already set are not replaced |

The configuration is suitable for values that belong to a server, such as addresses, passwords, and
keys. Values that an administrator may change while the application is running are
[settings](../settings).

**To add a value:** add a field to `Config`, a line in `Load`, and a line in `.env.example`.
