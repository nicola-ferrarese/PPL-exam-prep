# Images in explanations

A question could have one image, above the options. Now its explanation can have one too. The feature
is small; the interesting part is what it could have broken.

Read `addExplanation` in `question/parser.go`, then `store/question_bank.go`.

## A field that changes nothing

An import compares a hash of each question with the stored one. The hash is made from the JSON of
`question.Question`, so a new field changes the hash of **every** question. The next import would
have updated all of them for no reason.

The tag `json:",omitempty"` leaves the field out while it is `nil`. The JSON of all other questions
stays the same, and so do the hashes. `TestContentHashIsStable` was written before the field
was added, and has to pass before and after.

## Do not replace what did not change

Saving a question used to delete its options and insert them again. Past answers point to the
options, so after adding an image the app no longer knew which one you had chosen.
`replaceOptions` now compares first: `slices.Equal` works because `Option` has only
comparable fields.

## Asking is cheaper than guessing

Images were cached for an hour, so a new version of a file stayed invisible that long.
`Cache-Control: no-cache` does not forbid storing the image. It tells the browser to ask first, and
`http.ServeFileFS` answers "304 Not Modified" without sending the file again.

## Where a result can leak

A drawing in the explanation often shows the answer. It is part of `resultView`, which only exists
once `Session.Reveals` allows it. The test bank describes its drawing as "Perché sì, in figura", so
the existing test for clues also covers the new field.

## Try it

1. Remove `omitempty` and run the store tests. Then import twice with `make import`: what does the
   first run report?
2. Remove the comparison from `replaceOptions`. Which test fails?
3. Allow several images in an explanation. What has to change in the database, and why is a
   second pair of columns no longer the right answer?
