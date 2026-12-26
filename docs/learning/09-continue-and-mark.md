# Continue and mark

Two small features that go through every layer: continuing a practice later, and marking a
question for review.

Read them from the inside out: `study/session.go`, `study/service.go`, `store/study.go`,
`web/session.go`, `web/templates/partials.html`.

## Removing a rule

A practice used to end after 30 idle minutes. "Continue" needs the opposite, so the limit is gone.
But the limit had a second job: it cleaned up forgotten sessions. That job needs a new owner.

Now `CreateSession` ends the open session of the same user, subject and mode, in the same
transaction that creates the new one. A **partial unique index** makes sure of it:

```sql
CREATE UNIQUE INDEX one_open_study_session ON study_sessions (user_id, subject_id, mode)
WHERE finished_at IS NULL;
```

Finished sessions are not in the index, so there can be any number of them. `OpenSession` needs
no `ORDER BY` and no `LIMIT`, because there is only one row to find.

## A migration for real data

The index cannot be created while the database breaks its rule, and an existing database may.
So migration 7 first closes all but the newest open session.

An empty test database would never show this problem. `migration_test.go` therefore builds a
database with the old schema, fills it with forgotten sessions, and opens it with the new code.

## Say what you want, not "switch"

The button sends `marked=true` or `marked=false`, never "the other way round". Sending the same
request twice then gives the same result, which is called **idempotent**. A double click on a
slow phone does no harm.

## Replacing two pieces of a page

Everywhere else, HTMX replaces the whole content of the page. For the mark, that would
scroll a phone back to the top. The form picks two pieces from the response instead:

- `hx-select="#mark"` replaces the button.
- `hx-select-oob="#boxes"` replaces the boxes, which are somewhere else ("out of band").

The server does not know about this. It sends the same page as always, and without JavaScript the
browser simply loads it.

## Try it

1. Delete the `UPDATE` from migration 7 and run the store tests. What does SQLite say?
2. Remove `finishOpen` from `CreateSession`. Which error does a second practice cause, and in which
   packages do tests fail?
3. Add a button "Practise the marked questions" to the result page. Which existing method can create
   that session?
