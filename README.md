# PPL exam preparation

A web app to study for the PPL theory exam, written in Go. Questions are written
in Markdown and stored in SQLite. The interface is in Italian and English.

Study modes:

- **Practice** by subject, with the result and explanation after each question.
- **Exam simulation** with a time limit, and results only at the end.
- **Review** of the questions you got wrong.

Every user has their own statistics: study time, average session, correct
answers per subject and day, and exam results.

Admins can refresh the questions and manage users in the browser.

## Run it with Docker

Needs only Docker and `make`.

```sh
make up               # build and start
make import-docker    # load the questions
make admin NAME=nico  # create your account; asks for a password
```

Later, you can load the questions with the button on the admin page as well.

Open http://localhost:8080. Your data stays in `./data`, also after `make down`.

To use another port, open the app to your local network or enable sign-up, copy
`.env.example` to `.env`, edit it, and run `make up` again.

This setup has no HTTPS. Do not expose it to the internet without a reverse
proxy such as Caddy in front of it.

## Develop

Needs Go (version in `go.mod`).

```sh
make import   # load the questions
make run      # start on http://localhost:8080
make check    # formatting, vet, tests and question files
make help     # everything else
```

To write questions, see [content/README.md](content/README.md).

## Settings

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

## Layout

| Path | Contents |
|---|---|
| `cmd/pplexam` | Entry point and commands |
| `internal/config` | Settings from environment variables |
| `internal/question` | Question types, Markdown parser, import rules |
| `internal/auth` | Accounts, passwords, login sessions |
| `internal/study` | Rules for study sessions |
| `internal/stats` | Statistics per user |
| `internal/i18n` | Interface translations |
| `internal/store` | SQLite database and migrations |
| `internal/web` | Routes, middleware, handlers, pages. `static` includes [HTMX](https://htmx.org) 2.0.11 (0BSD licence) |
| `content` | Questions in Markdown |
| `docs/learning` | Notes on the Go concepts used in each milestone |
