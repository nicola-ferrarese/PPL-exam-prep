# Milestone 1: server skeleton

Read the code in this order: `cmd/pplexam/main.go`, `internal/config/config.go`,
`internal/web/server.go`, `internal/web/middleware.go`.

## Modules and packages

`go.mod` names the module and its Go version. Each folder is one package.
Names starting with a capital letter (`config.Load`) are visible to other
packages; the rest (`handleHealth`) are private. Go also refuses to let other
modules import anything under `internal/`.

## A small `main`

`main` cannot return an error and is awkward to test, so it only handles
signals and exit codes. The work happens in `run`, which receives its arguments,
environment and output as parameters. Tests can then call it like any function.

`config.Load` takes a `lookup` function for the same reason: tests pass a map
instead of changing the real environment.

## Errors are values

- `fmt.Errorf("serve: %w", err)` adds context and keeps the original error inside.
- `errors.Is(err, errUsage)` finds an error through those layers.
- `errors.Join` combines several, so one run reports every wrong setting.

## Interfaces and middleware

`http.Handler` is an interface with one method, `ServeHTTP`. Any type with that
method satisfies it, with no `implements` keyword. Middleware is a function that
takes a handler and returns another one wrapped around it:

    logRequests(logger, recoverPanics(logger, mux))

`statusRecorder` embeds `http.ResponseWriter`, so it gets all its methods and
overrides only the two it needs to observe the status code.

## Goroutines, channels, context

`Serve` runs the HTTP server in a goroutine and then waits in a `select` for
whichever comes first: a server failure or a cancelled context. Ctrl+C and
`docker stop` cancel that context, and `Shutdown` lets running requests finish.

The error channel has a buffer of one. Without it, the goroutine would block
forever on sending its result after we stop listening, which is a goroutine leak.

## Tests

- `TestLoad` is table-driven: a list of cases and one loop.
- `httptest` calls handlers without opening a network port.
- `-race` detects unsafe access to memory shared between goroutines.

## Try it

1. Set `LOG_LEVEL=loud ADDR=8080` and run `go run ./cmd/pplexam serve`. Why do you see two errors?
2. Add a `GET /version` route and a test case for it in `TestRoutes`.
3. Swap the two middlewares in `NewHandler`, add a route that panics, and compare the logs.
