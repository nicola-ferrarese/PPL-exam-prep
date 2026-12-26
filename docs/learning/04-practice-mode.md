# Milestone 4: practice mode

You choose a subject, answer questions one by one and see each result at once.
Follow one click on an option:

```
web/practice.go      answerQuestion: reads the form, picks the response
study/service.go     Answer: may this question be answered? correct? how long?
store/study.go       SaveAnswer: one UPDATE, first answer wins
                     ... then a redirect to the same question, now with a result
web/practice.go      showQuestion -> newQuestionView
web/templates/question.html
```

Read `study/session.go` first. It has the types and no dependencies.

## Rules in one place

`internal/study` decides everything that matters: one answer per question,
sessions that end with the last answer. The handlers only translate between
HTTP and these rules, and the store only saves. That is why
`study/service_test.go` can test the rules without a database or a browser.

## Making time testable

`Service.now` is a field holding a function. In production it is `time.Now`; in
tests it returns a time the test controls. Checking what happens a week later
then takes microseconds.

## Absent values

| Case | Type | Absent when |
|---|---|---|
| Item without an answer | `*Answer` | `nil` |
| Open session | `time.Time` | `IsZero()` |
| Database column | `sql.Null[int64]` | `Valid` is false |

`sql.Null` stays inside `store`. The rest of the program sees ordinary Go types.

## Post, redirect, get

A `POST` never answers with a page. It changes something and redirects to a
`GET`. Reloading the page then never sends an answer twice.

Double clicks and old tabs still happen. The condition `answered_at IS NULL` in
`SaveAnswer` lets only the first answer through, even if two arrive at the same
moment.

## A view cannot leak what it does not have

`newQuestionView` fills in `Result`, `Marked` and `Chosen` only when there is an
answer. The template has nothing to give away, whatever mistake it contains.
Clean templates make this easy to check: see
`TestOpenQuestionDoesNotRevealTheAnswer`.

`template.HTML` switches off escaping. It is only safe because these texts come
from our own Markdown, rendered without raw HTML. Never use it for user input.

## HTMX in three attributes

`question.html` has `hx-boost="true" hx-target="#main"`. Links and forms inside
are then loaded in the background and only `<main>` is replaced. On the server,
`render` sends the `fragment` template when the `HX-Request` header is present.

Without JavaScript the same links and forms work as full pages. The Go tests
use that: they need no browser.

One detail: `hx-swap-oob` also updates the address stored in the language
switch, which is outside `<main>`.

## Try it

1. Change `maxAnswerDuration` to ten seconds and run the study tests. Which
   tests fail, and why does `TestLongBreakIsNotStudyTime` still pass?
2. Remove `AND answered_at IS NULL` from `SaveAnswer`. Which test fails, and
   which one still passes thanks to the check in `Service.Answer`?
3. Show the time spent on each answer in the summary. You need `Answer.Duration`,
   a new field in `questionLink` and a change in `partials.html`.
