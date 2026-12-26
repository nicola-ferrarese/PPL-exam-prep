# Development

You need Go, in the version given in `go.mod`. There is no frontend build and no C
compiler involved.

```sh
make import   # load the questions
make run      # start on http://localhost:8080
make check    # formatting, vet, tests and question files
make help     # everything else
```

Run `make check` before every commit.

## Find your way

| Path | Contents |
|---|---|
| `cmd/pplexam` | Entry point and commands |
| `internal/config` | Settings from environment variables |
| `internal/question` | Question types, Markdown parser, import rules |
| `internal/auth` | Accounts, passwords, login sessions |
| `internal/study` | Rules for study sessions |
| `internal/stats` | Statistics per user |
| `internal/i18n` | Interface translations |
| `internal/store` | SQLite database, migrations, backup |
| `internal/web` | Routes, middleware, handlers, pages |
| `content` | Questions in Markdown |
| `docs` | The pages of this documentation |
| `website` | The Docusaurus project that turns them into a site |

## Common changes

**A new page.** Add a template and its name in `web/templates.go`, a handler, and a
route in `web/app.go`. Choose `public`, `private` or `admin` for the route.

**A text in the interface.** Add the key to both `it.json` and `en.json`. A test
fails if one is missing.

**A change to the database.** Add a file with the next number to
`internal/store/migrations`. Never edit one that has been released: existing
databases do not run it again.

**A new rule.** It belongs in `study`, `auth`, `stats` or `question`, where a test
needs no database and no browser.

## Tests

| Layer | How it is tested |
|---|---|
| Rules | With an in-memory repository and a clock set by the test |
| Database | On a real SQLite file in a temporary folder |
| Pages | Through the complete handler, with a small browser that keeps cookies |
| Parser | With a table of cases, and with fuzzing |

## Documentation

```sh
make docs   # build the site and serve it on http://localhost:8090
```

This runs in Docker. The build fails if a link is broken. Diagrams are
[Mermaid](https://mermaid.js.org) code blocks, which GitHub shows too.

With Node.js installed, `npm install && npm start` in `website` updates the pages while
you write.
