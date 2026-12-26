---
title: Introduction
slug: /
---

# PPL exam preparation

A web app to study for the theory exam of the Private Pilot Licence. Questions
are written in Markdown, each user has their own account and statistics, and the
interface is in Italian and English.

```mermaid
flowchart LR
    student([Student])
    admin([Admin])
    author([Question author])

    subgraph app [PPL exam preparation]
        practice(Practice a subject)
        exam(Simulate an exam)
        mistakes(Review mistakes)
        stats(See own statistics)
        users(Manage users)
        import(Refresh the questions)
        write(Write questions in Markdown)
    end

    student --- practice & exam & mistakes & stats
    admin --- users & import
    author --- write
    write -.->|then| import
```

An admin is also a student: the admin page comes on top of everything else.

## Where to go

**To use it**

- [Getting started](guides/getting-started.md): run it on your computer.
- [Writing questions](guides/writing-questions.md): the Markdown format.
- [Administration](guides/administration.md): users, imports, backup and restore.
- [Deployment](guides/deployment.md): put it behind a reverse proxy.
- [Configuration](guides/configuration.md): all settings and commands.

**To understand it**

- [Architecture overview](architecture/overview.md): the parts and how they depend
  on each other.
- [Domain model](architecture/domain-model.md) and [database](architecture/database.md).
- [Study sessions](architecture/study-sessions.md): the rules of each mode.
- [Request flows](architecture/flows.md): what happens on login, an answer or an
  import.
- [Security](architecture/security.md) and [design decisions](architecture/decisions.md).

**To learn from it**

- [Development](guides/development.md): work on the code.
- [Learning Go](learning/01-server-skeleton.md): one walkthrough per milestone, with
  exercises.
