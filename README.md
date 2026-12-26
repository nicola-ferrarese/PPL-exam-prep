# PPL exam preparation

A web app to study for the PPL theory exam, written in Go. Work in progress:
questions are imported from Markdown into SQLite, and the study features come next.

## Run it

Needs Docker, or Go (version in `go.mod`).

```sh
make up             # in Docker, on http://localhost:8080
make import-docker  # load the questions into the running container

make run            # or directly with Go
make import
make check          # formatting, vet, tests and question files
```

Check that it is alive: `curl localhost:8080/healthz`

To write questions, see [content/README.md](content/README.md).

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `ADDR` | `:8080` | Address to listen on |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `SHUTDOWN_TIMEOUT` | `8s` | Time given to running requests on exit |
| `DB_PATH` | `data/pplexam.db` | SQLite file |
| `CONTENT_DIR` | `content` | Folder with the questions |

## Layout

| Path | Contents |
|---|---|
| `cmd/pplexam` | Entry point and commands |
| `internal/config` | Settings from environment variables |
| `internal/question` | Question types, Markdown parser, import rules |
| `internal/store` | SQLite database and migrations |
| `internal/web` | Routes, middleware, server |
| `content` | Questions in Markdown |
| `docs/learning` | Notes on the Go concepts used in each milestone |
