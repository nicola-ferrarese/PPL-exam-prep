# Configuration

## Settings

The app reads environment variables. Invalid values stop it at startup, with a
list of all of them.

| Variable | Default | Meaning |
|---|---|---|
| `ADDR` | `:8080` | Address to listen on |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `SHUTDOWN_TIMEOUT` | `8s` | Time given to running requests on exit |
| `DB_PATH` | `data/pplexam.db` | SQLite file |
| `CONTENT_DIR` | `content` | Folder with the questions |
| `COOKIE_SECURE` | `true` | Send cookies over HTTPS only. Must be `false` without HTTPS |
| `SIGNUP_ENABLED` | `false` | Let visitors create an account |
| `TZ` | system | Time zone, e.g. `Europe/Rome`. Decides when a day starts in the statistics |
| `TRUSTED_PROXIES` | none | Networks whose `X-Forwarded-For` is believed, e.g. `172.18.0.0/16` |

The Docker image sets `DB_PATH` to `/data/pplexam.db` and `CONTENT_DIR` to `/content`.

The file `.env` of the standalone setup also has `BIND_ADDRESS`, `PORT` and
`DOCS_PORT`. They belong to Compose, not to the app.
Its `CONTENT_DIR` is the folder on your computer that the container sees as `/content`.

## Commands

```text
Usage: pplexam <command>

Commands:
  serve               start the web server
  import [--dry-run]  load the questions from the content folder;
                      with --dry-run, only check them
  user create --username NAME [--admin]
                      create an account; asks for the password,
                      or reads it from standard input
  backup [--keep N]   copy the database to the folder "backups" next to it;
                      with --keep, delete all but the newest N copies
  healthcheck         exit with status 0 if the local server is healthy
```

`make help` lists the shortcuts.
