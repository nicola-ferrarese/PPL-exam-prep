# Milestone 5: exam simulation and mistakes

Two new study modes on top of milestone 4. Most of the work was finding the
right place for each rule.

## One session, three modes

Practice, mistakes and exams are all a `study.Session` with a different `Mode`.
They share the same pages under `/sessions/...`. Three methods in
`study/session.go` hold the differences:

| Question | Practice and mistakes | Exam |
|---|---|---|
| `CanAnswer` | Only the current question | Any, until the end |
| `Reveals` | After answering | Only after the end |
| `automaticEnd` | Everything answered | The deadline |

Handlers and views ask these methods and never compare modes to decide what is
allowed. A new page can then not forget a rule.

Mistakes needed almost no new code: they are practice with another list of
questions.

## Trust only the server

The countdown in the browser is a display. Anyone can stop it with the developer
tools, and nothing would change: `Session` closes an exam that is past its
deadline before anything else happens to it. There is no background job that
watches the clock. It is enough to check when somebody looks.

`StartExam` continues an open exam. Otherwise leaving and starting again would
give extra time.

## Leaks in unexpected places

Hiding the result on the exam page is not enough. What else would tell you that
an answer is wrong?

- The list of mistakes. It leaves out open exams, see
  `TestOpenExamDoesNotCreateMistakes`.
- A "correct so far" counter. `examStatus` has no field for it.
- Small differences in the HTML. `TestOpenExamGivesNoClues` checks the pages.

## Embedding and ambiguity

`examQuestionView` embeds `questionView`, so templates can write `.Data.Prompt`.
The first version embedded the exam state too. Both types had a `Total` field,
and `.Data.Total` became ambiguous. Go reports that only when the field is used,
and in a template that means at run time. Hence the named field `Exam`.

Embed one type at most, and name the rest.

## A window function

"Questions whose *latest* answer was wrong" is hard with plain `GROUP BY`. In
`MistakeQuestions`, `row_number() OVER (PARTITION BY question ORDER BY time
DESC)` numbers the answers to each question, newest first. The query then keeps
number 1 if it is wrong.

## Changing the database

`00004_exam_deadline.sql` adds a column. Databases from milestone 4 are upgraded
at the next start, and `NULL` means "no time limit" for the old sessions.

## A custom element

`static/exam-timer.js` defines the HTML element `<exam-timer>`. The browser calls
`connectedCallback` whenever one appears, also when HTMX inserts it, so no other
code has to start the timer.

It compares with the clock instead of counting ticks, because browsers slow
timers down in background tabs.

## Try it

1. Make `Reveals` return `true` for exams and run all tests. How many fail, and
   in which packages?
2. Delete the condition `AND NOT (ss.mode = 'exam' ...)` from the view in
   `00005_counted_answers.sql` (it came with milestone 6), but keep the
   semicolon. See which tests notice.
3. Let the user mark an exam question "to check later". Think first: where does
   the mark live, which layer changes it, and which test would you write? Then
   compare with [Continue and mark](09-continue-and-mark.md).
