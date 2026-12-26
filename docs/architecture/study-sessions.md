# Study sessions

Practice, mistakes and exams are the same type, `study.Session`, with a different mode.
This page shows how each one moves from start to end.

## Practice and mistakes

```mermaid
stateDiagram-v2
    direction LR
    state "Waiting for an answer" as waiting
    state "Showing the result" as result
    [*] --> waiting : start
    waiting --> waiting : skip, or jump to another question
    waiting --> result : answer
    result --> waiting : next question, or jump
    result --> Finished : last question answered
    waiting --> Finished : finish early
    waiting --> Finished : a new one is started
    Finished --> [*]
```

The boxes above the question lead to any other question, in any order. "Next" goes to the next
one without an answer and starts over at the end, so skipped questions come up again. An
answer is final, because the page has shown the correct one.

A practice has no time limit. It stays open until you complete it, finish it or start a new one
in the same subject, so you can continue it on another day. There is at most one open session per
user, subject and mode, and the database enforces that with a unique index.

A question can be marked for review in every mode. The mark belongs to the session and changes
neither answers nor statistics.

"Showing the result" is a page, not a stored state: the database only knows which
questions have an answer.

## Exam

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Open : start
    Open --> Open : answer, or change an answer
    Open --> Finished : hand in
    Open --> Finished : the time is up
    Finished --> Passed : at least 75% correct
    Finished --> Failed : less than 75%
    Passed --> [*]
    Failed --> [*]
```

- All questions are open at the same time, in any order.
- Questions without an answer count as wrong.
- Starting an exam while one is open in the same subject continues the open one.
- Nothing shows a result before the end: not the question pages, not the mistakes, not
  the statistics.

## Who watches the clock

Nobody does. No background job closes sessions. Instead, every access checks whether the
session should have ended already:

```mermaid
flowchart TD
    load[Load the session] --> finished{Finished?}
    finished -->|yes| done[Return it]
    finished -->|no| over{"Past the deadline,<br/>or everything answered?"}
    over -->|no| done
    over -->|yes| close[Store the end time] --> done
```

The end time is the deadline or the last answer, not the moment of the check. Statistics and mistakes close
the expired exams of a user in the same way before they count anything.

The countdown in the browser is only a display. Stopping it changes nothing.

## Time per answer

The time of an answer runs from the previous activity in the session, and is limited to 5
minutes. Without the limit, one coffee break would spoil the average.
