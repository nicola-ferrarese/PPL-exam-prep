# PPL exam preparation

A web app to study for the PPL theory exam, written in Go. Work in progress:
the server skeleton exists, and the study features come next.

## Run it

Needs Docker, or Go (version in `go.mod`).

```sh
make up      # in Docker, on http://localhost:8080
make run     # directly with Go
make check   # formatting, vet and tests
```

Check that it is alive: `curl localhost:8080/healthz`

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `ADDR` | `:8080` | Address to listen on |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `SHUTDOWN_TIMEOUT` | `8s` | Time given to running requests on exit |

## Layout

| Path | Contents |
|---|---|
| `cmd/pplexam` | Entry point and commands |
| `internal/config` | Settings from environment variables |
| `internal/web` | Routes, middleware, server |
| `docs/learning` | Notes on the Go concepts used in each milestone |
