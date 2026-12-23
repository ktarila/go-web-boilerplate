# config

*In Symfony: `.env` and `parameters:`.*

Reads the configuration from the environment, once, when the app starts. A
missing or impossible value stops it there, naming the variable.

| | |
|---|---|
| `config.go` | `Config`, and the check on each value |
| `dotenv.go` | reads `.env`, which never overrides a real variable |

This is for what the *server* must be told: addresses, passwords, keys. What an
admin may change while the app runs is a [setting](../settings).

**To add a value:** a field on `Config`, a line in `Load`, and a line in
`.env.example`.
