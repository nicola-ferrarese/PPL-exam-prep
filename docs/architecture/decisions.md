# Design decisions

Each decision has a price. These are the main ones.

## HTML from the server, with HTMX

The pages are forms and texts, with little interaction. Go templates and HTMX need no
build step, no second language for the logic and no JSON interface.

**Price:** a mobile app would need an interface of its own. The rules are already separate
from the pages, so that would be another adapter next to `web`.

## SQLite

A few users on one server do not need a database server. A backup is one file, and tests use
the real database.

**Price:** only one instance of the app can run at a time.

## Handwritten SQL

The queries for statistics and mistakes are the interesting part, and an ORM would hide them.
`database/sql` is also the best way to learn what happens.

**Price:** some repetitive code to read rows.

## Questions in Markdown

Text files can be edited anywhere, reviewed and kept in Git. The database is only a copy of
them, plus the results of the users.

**Price:** no editor in the browser, and the author has to follow a format. The import
therefore reports every mistake with file and line.

## All or nothing

An import with a single mistake changes nothing. The question bank is always in a state that
somebody intended.

**Price:** one bad file blocks the good ones.

## Archive, never delete

Questions keep their row in the database after they disappear from the files. Old sessions
can still show them.

**Price:** queries must exclude archived questions where they do not belong.

## No background jobs

Sessions end when somebody looks at them, see
[Study sessions](study-sessions.md#who-watches-the-clock). A restart cannot interrupt a
job that does not exist.

**Price:** every way of reading sessions must respect this rule. It is therefore in very few
places.
