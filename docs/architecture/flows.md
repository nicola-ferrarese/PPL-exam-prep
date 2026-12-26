---
hide_table_of_contents: true # leaves more room for the diagrams
---

# Request flows

## Logging in

```mermaid
sequenceDiagram
    actor User
    participant web as web (handler)
    participant auth as auth.Service
    participant store as store.Store

    User->>web: POST /login (username, password)
    web->>web: count the attempt for this address
    break more than 10 attempts in 10 minutes
        web-->>User: 429, try again later
    end
    web->>auth: Login
    auth->>store: AccountByUsername
    store-->>auth: account, or ErrNotFound
    auth->>auth: compare the password with the hash
    Note right of auth: Unknown users are compared<br/>with a decoy hash, so that<br/>both cases take equally long
    alt wrong username or password
        auth-->>web: ErrInvalidCredentials
        web-->>User: 422, the form with a message
    else correct
        auth->>store: CreateLoginSession (hash of the token)
        auth-->>web: token
        web-->>User: 303 to the start page, with a cookie
    end
```

## Answering a question

```mermaid
sequenceDiagram
    actor User
    participant htmx as Browser (HTMX)
    participant web as web (handler)
    participant study as study.Service
    participant store as store.Store

    User->>htmx: select an option, then "Check answer"
    htmx->>web: POST /sessions/7/questions/3
    web->>study: Answer(user, 7, 3, option)
    study->>store: Session(user, 7)
    store-->>study: the session, only if it belongs to the user
    study->>study: still open? may question 3 be answered?
    study->>store: Question
    study->>study: correct? how long did it take?
    study->>store: SaveAnswer
    study-->>web: nil
    web-->>htmx: 303 to GET /sessions/7/questions/3
    htmx->>web: GET /sessions/7/questions/3
    web->>study: Session, Question
    web-->>htmx: only the changed part of the page
    htmx-->>User: result and explanation
```

- The redirect after `POST` means that reloading the page does not answer twice.
- Without JavaScript the same requests happen, and the browser loads complete pages.
- In an exam, `ChangeAnswer` takes the place of `SaveAnswer`, and the page does not show a
  result.

## Importing questions

```mermaid
sequenceDiagram
    actor Admin
    participant importer as question.Importer
    participant files as content folder
    participant store as store.Store

    Admin->>importer: button or command
    break another import is running
        importer-->>Admin: ErrImportRunning
    end
    importer->>files: read and check every file
    alt some files have mistakes
        importer->>store: SaveImportRun (with all mistakes)
        importer-->>Admin: list of file:line: message
    else everything is valid
        importer->>store: ReplaceBank
        Note over store: One transaction:<br/>add, update, restore, archive
        importer->>store: SaveImportRun (with the counts)
        importer-->>Admin: counts of changes
    end
```

`ReplaceBank` recognizes unchanged questions by a hash of their content. Questions that are
no longer in the files are archived, because old sessions still refer to them.
