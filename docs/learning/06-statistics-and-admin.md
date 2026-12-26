# Milestone 6: statistics and admin page

The statistics page sums up what the study sessions already store. The admin
page adds buttons for what so far needed the command line.

## Who calculates what

The database is good at counting many rows, Go is good at rules. So the work is
split:

| Step | Where |
|---|---|
| Count answers, seconds and sessions per subject | SQL, `store/stats.go` |
| Decide if an exam is passed | Go, `study.Score.PassesExam` |
| Averages and percentages | Go, methods on `stats.Figures` |
| Group answers by day | Go, `stats.addAnswers` |

The pass mark could be written in SQL too, but then the rule would exist twice.

## Reading the big query

`SubjectFigures` has one row per subject because of `GROUP BY s.id`. Three
details matter:

- `LEFT JOIN` keeps subjects without any answers. The condition on the user is
  in the `ON` part. In `WHERE`, it would remove those subjects again.
- `count(DISTINCT session_id)` counts sessions. Without `DISTINCT` it would
  count answers, as every answer is its own row.
- `CASE WHEN ... THEN q.id END` gives `NULL` for archived questions, and `count`
  ignores `NULL`.

## A view for a shared rule

Mistakes and statistics both have to leave out open exams. The SQL view
`counted_answers` states that rule once, and both read from it.

Leaving out open exams has a side effect: an exam that you never open again
would stay open forever. `CloseExpiredExams` therefore runs before the
statistics and the mistakes are read.

## What is a day?

An answer at 00:30 in Rome was given on the previous day in UTC. SQLite stores
plain seconds, so Go assigns the days, in the time zone of the `TZ` variable.

`lastDays` uses `time.Date` with `Day()-daysAgo` and does not subtract 24 hours:
when the clocks change, a day has 23 or 25 hours.
`TestReportGroupsAnswersByLocalDay` uses such a day.

## A chart without JavaScript

The chart is SVG inside the page. `web/chart.go` calculates rectangles, which
makes it easy to test, and the template prints them. The Content-Security-Policy
forbids `style="height: 40%"`, but `<rect height="64">` is an attribute and not
a style.

The numbers are also available as a table, for screen readers and for phones,
where nothing can hover over a bar.

## A mutex that does not wait

Two clicks on the import button would run two imports. HTTP handlers run at the
same time, each in its own goroutine, so `question.Importer` holds a
`sync.Mutex` during an import.

`Lock` would make the second request wait and then import again for nothing.
`TryLock` returns `false` at once, and the page says that an import is running.

The mutex only protects one process. If you import from the command line at the
same time, SQLite's own lock keeps the two transactions apart.

## Recording failures

A failed import rolls back its transaction. The record of the failure must
survive, so it is saved afterwards and separately.

It uses `context.WithoutCancel`: when the browser disconnects, the context is
canceled and the import stops, but that is worth recording too.

## Protecting the admin page

- Every admin route is registered with the `admin` helper in `web/app.go`, which
  adds `requireAdmin`. Hiding the link in the menu protects nothing.
- Disabling an account or changing its password deletes its login sessions in
  the same transaction, so it takes effect at once.
- Admins cannot disable themselves, so there is always one left. The rule is in
  `auth.Service`, not only in the page.
- The message after an action comes from the URL (`?notice=imported`). It is a
  name looked up in `adminNotices`, so a link cannot show a text of its own.

## Try it

1. Remove `DISTINCT` from `count(DISTINCT a.session_id)` in `SubjectFigures` and
   run `go test ./internal/store`. Which number on the page would be wrong?
2. In `Importer.Run`, replace the `TryLock` block with `i.running.Lock()`. Run
   `go test -timeout 5s ./internal/question` and explain what you see.
3. Let users change their own password. Think first: why should the form ask for
   the old one, and which sessions should end?
