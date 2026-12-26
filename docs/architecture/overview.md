---
hide_table_of_contents: true # leaves more room for the diagrams
---

# Architecture overview

The app is one Go program that renders HTML on the server and keeps its data in one
SQLite file. Templates, translations, styles and database migrations are embedded in
the binary.

## Packages

```mermaid
flowchart TB
    cmd["cmd/pplexam<br/>commands, wiring"]
    config["config<br/>settings"]
    web["web<br/>routes, handlers, templates"]
    store["store<br/>SQLite"]

    subgraph domain [Domain: rules only]
        auth["auth<br/>accounts"]
        stats["stats<br/>statistics"]
        study["study<br/>sessions"]
        question["question<br/>question bank, import"]
    end
    i18n["i18n<br/>translations"]

    cmd --> config
    cmd --> web
    cmd --> store
    web --> domain
    store -->|implements the repositories of| domain
    stats --> study --> question
    stats --> question
    auth --> i18n
    web --> i18n
```

An arrow means "imports". `cmd/pplexam` and `store` also use the domain and `i18n`
types directly.

Two rules keep this readable:

- **The domain knows nothing about SQL or HTTP.** Each domain package states what it
  needs from a database as a `Repository` interface.
- **`web` and `store` do not know each other.** Only `cmd/pplexam` sees both and
  connects them.

## Ports and adapters

This is the same idea as a class diagram. The arrows with a dashed line mean
"implements":

```mermaid
classDiagram
    direction LR
    class app {
        +Options
        -showQuestion(w, r)
        -answerQuestion(w, r)
        -showStats(w, r)
        -runImport(w, r)
    }
    namespace domain {
        class AuthService["auth.Service"]
        class StudyService["study.Service"]
        class StatsService["stats.Service"]
        class Importer["question.Importer"]
        class AuthRepository["auth.Repository"] {
            <<interface>>
        }
        class StudyRepository["study.Repository"] {
            <<interface>>
        }
        class StatsRepository["stats.Repository"] {
            <<interface>>
        }
        class QuestionRepository["question.Repository"] {
            <<interface>>
        }
    }
    class Store["store.Store"] {
        -db *sql.DB
    }

    app --> AuthService
    app --> StudyService
    app --> StatsService
    app --> Importer
    AuthService --> AuthRepository
    StudyService --> StudyRepository
    StatsService --> StatsRepository
    Importer --> QuestionRepository
    AuthRepository <|.. Store
    StudyRepository <|.. Store
    StatsRepository <|.. Store
    QuestionRepository <|.. Store
```

The tests of a service replace `Store` with a small in-memory type. They need no
database, and each test sets the clock.

## Path of a request

```mermaid
flowchart TB
    request([Request]) --> every
    subgraph every [Every request]
        direction LR
        log[Log] --> recover[Recover<br/>from panics] --> headers[Security<br/>headers] --> csrf[Refuse<br/>other sites] --> size[Limit<br/>size]
    end
    every --> router{Router}
    router --> route
    subgraph route [Depends on the route]
        direction LR
        visitor[Identify<br/>visitor] --> login[Require<br/>login] --> admin[Require<br/>admin]
    end
    route --> handler([Handler])
```

The admin page needs all three checks of the second group, the login page only the first.

## Libraries

| Library | Purpose |
|---|---|
| `modernc.org/sqlite` | SQLite, translated to Go |
| `pressly/goose` | Database migrations |
| `yuin/goldmark` | Markdown parser |
| `goccy/go-yaml` | `subjects.yaml` and file headers |
| `golang.org/x/crypto` | Password hashing |
| `golang.org/x/text`, `x/term` | Browser languages, password prompt |
| [HTMX](https://htmx.org) | Updates parts of a page without custom JavaScript |

Routing, templates, logging and tests come from the standard library.
[Design decisions](decisions.md) explains the choices.
