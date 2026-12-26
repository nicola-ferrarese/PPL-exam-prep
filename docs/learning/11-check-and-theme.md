# Check the answer, light and dark mode

In a practice, a tap on an option used to be final. Now you select an option, can change your mind,
and then press "Check answer". A button at the top switches between light and dark colors.

Read `templates/question.html`, then `theme.go` and `static/theme-switch.js`.

## A form can wait

Each option was a button, and a button submits its form. Now the options are radio buttons: the
browser keeps the selection, allows only one, and sends nothing until the form is submitted.
`required` makes the browser refuse an empty answer. All this is plain HTML, without any
JavaScript.

The handler did not change at all. It receives `option=12` as before, and the first answer that
arrives still counts. An exam keeps its buttons, because there an answer can be changed anyway.

`:has()` lets the style sheet react to the form: `label.option:has(:checked)` is the option whose radio
button is selected.

## Whose setting is it?

The language belongs to the account, so it is a column in the database. The theme belongs to the
device: a phone in the evening and a desktop at noon may differ. A cookie is enough.

`theme` is a string type with three values. The empty one, `deviceTheme`, means "nothing chosen",
and is also what a missing or damaged cookie becomes. That is a useful **zero value**: the page then
follows the device, as it always did.

All colors already used `light-dark()`, which looks at `color-scheme`. Two lines of CSS switch them all.

## JavaScript as an improvement

The two buttons submit a form, and the page loads again in the new colors. That works, but it would
lose a selected option that is not sent yet. `<theme-switch>` therefore changes the page directly
and tells the server in the background.

The server does not know which theme a device prefers, so it cannot know which button to show. It
sends both, and the style sheet hides the useless one.

## Try it

1. Remove `required` and press "Check answer" without a selection. Which code handles it, and what
   do you see?
2. Turn JavaScript off, select an option and switch the theme. What gets lost, and what still works?
3. Add a third choice, "same as the device". What should `setTheme` do with the cookie?
