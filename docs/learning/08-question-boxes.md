# After milestone 7: question boxes

Practice got numbered boxes to jump between questions, and an option for all questions of
a subject. This is a good example of changing existing code.

Read `study/session.go` first, then `newQuestionBoxes` in `web/session_views.go`.

## Start with the rule

The boxes are the visible part, but the real change is a rule: practice questions can be answered
in any order. That is one line in `Session.CanAnswer`. Handlers and templates asked
that method before and still do, so they did not have to change for it.

`Current()` became `NextOpen(number)`. With a free order, "the current question" is simply the
one in the address, and the useful question is where to go next. The remainder operator
`%` makes the search start over at the end.

## A flag that was no longer true

`SaveAnswer` had a parameter `finished`, set when the last question was answered. In
a fixed order, that was easy to know. In any order, two browser tabs can answer the last two
questions at the same moment, and each believes that one is still missing.

Now nobody has to know. `automaticEnd` already closed sessions that should have ended, and
"everything is answered" is one more reason. The parameter, a transaction and a helper interface
could go. When a change makes code disappear, it is often in the right place.

## One view for three pages

Practice, exam and result page each had their own list of links. `questionBoxes` replaces them.
Whether a box shows a result depends only on `Session.Reveals`, so an open exam cannot leak
through it. `wantBoxes` in the tests describes a whole row as text, such as
`[1] 2wrong 3correct`.

## Open or hidden

The panel is an ordinary `<details>` element, which opens and closes without JavaScript.
`static/question-panel.js` only decides how it starts: open on a wide screen, unless you hid it
before, and closed on a phone, where it would cover the question.

`localStorage` keeps that choice in the browser. It belongs to the device and not to the account,
so it does not go into the database.

## Sizes for fingers

CSS can ask how somebody points at things: `(pointer: fine)` is a mouse. Everybody else gets
boxes of 44 pixels, which a finger can hit. `repeat(auto-fill, minmax(...))` fits as many into a
row as there is room for, so no screen size is mentioned.

## Try it

1. Remove `&& item.Number != number` from `NextOpen` and run the tests. What would "Skip" do
   at the last open question?
2. Remove `completed ||` from `automaticEnd`. Which tests fail, and where does the session page
   lead after the last answer?
3. Add a "review later" mark to a box. Think first: is it part of the session or of the
   question, and which layer needs which change?
