# PPL exam preparation

A web app to study for the theory exam of the Private Pilot Licence. It is written in Go,
with server-rendered pages, HTMX and SQLite, and runs as a single small container.

I built it to prepare for my own exam and to learn Go. The
[walkthroughs](docs/learning) explain the Go concepts behind each step.

| Practice | Exam simulation |
|---|---|
| ![A practice question with its result](docs/images/practice.png) | ![An exam question with the time left](docs/images/exam.png) |

## Features

- **Practice** by subject, with the result and explanation after each question.
- **Exam simulation** with a time limit that the server enforces, and results only at the end.
- **Review** of the questions you got wrong.
- **Statistics** per user: study time, correct answers per subject and day, exam results.
- **Questions in Markdown**, checked and imported with one command or click.
- **Accounts** with an admin page. Sign-up can be switched on.
- **Italian and English** interface, light and dark mode, usable on a phone.

![The statistics page](docs/images/statistics.png)

## Run it

You need Docker and `make`.

```sh
make up               # build and start
make import-docker    # load the questions
make admin NAME=nico  # create your account; asks for a password
```

Open http://localhost:8080. The questions in this repository are placeholders;
[Writing questions](docs/guides/writing-questions.md) shows how to add your own.

This setup has no HTTPS. Read [Deployment](docs/guides/deployment.md) before you make it
reachable from the internet.

## How it is built

```mermaid
flowchart LR
    browser[Browser<br/>HTML, HTMX] --> web[web<br/>routes, pages]
    web --> domain[auth, study, stats, question<br/>rules, no SQL or HTTP]
    store[store<br/>SQLite] -->|implements their interfaces| domain
    files[Markdown files] --> domain
```

- The rules do not depend on the database or the web, so most tests run in
  milliseconds, with a clock they control.
- The database layer is tested on real SQLite files, the pages through the complete handler,
  and the Markdown parser with fuzzing.
- Few dependencies: routing, templates, logging and tests use the standard library.

[Architecture](docs/architecture/overview.md) has the diagrams, and
[Design decisions](docs/architecture/decisions.md) the reasons.

## Documentation


[Online Docs found here](https://ppl-exam-prep-docs.c152.duckdns.org)
---
`make docs` builds the documentation site and serves it on http://localhost:8090. You can also
read the pages on GitHub:

| To use it | To understand it |
|---|---|
| [Getting started](docs/guides/getting-started.md) | [Architecture overview](docs/architecture/overview.md) |
| [Writing questions](docs/guides/writing-questions.md) | [Domain model](docs/architecture/domain-model.md) |
| [Administration, backup and restore](docs/guides/administration.md) | [Study sessions](docs/architecture/study-sessions.md) |
| [Deployment](docs/guides/deployment.md) | [Request flows](docs/architecture/flows.md) |
| [Configuration](docs/guides/configuration.md) | [Database](docs/architecture/database.md) |
| [Development](docs/guides/development.md) | [Security](docs/architecture/security.md) |

## Licence

[MIT](LICENSE): free to use, change and share, as long as the copyright notice stays.

`internal/web/static` includes [HTMX](https://htmx.org) 2.0.11 (0BSD licence).
