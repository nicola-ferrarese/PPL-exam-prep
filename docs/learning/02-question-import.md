# Milestone 2: question import

Markdown files go in, database rows come out. Follow one import through the code:

```
cmd/pplexam/import.go        reads the flags, connects the pieces
  question.Import            importer.go: the whole use case in a few lines
    question.Load            loader.go: finds files, checks the bank as a whole
      parseFile              parser.go: one file -> questions + problems
    Repository.ReplaceBank   an interface...
      store.ReplaceBank      ...implemented in store/question_bank.go
```

Read `question.go` first (the types), then follow the arrows.

## Which package knows what

`store` imports `question`, never the other way round. `question` declares the
`Repository` interface it needs, and `store.Store` satisfies it. So:

- the rules about questions contain no SQL;
- `importer_test.go` can use a tiny fake instead of a database;
- in Go, an interface usually belongs to the code that *uses* it.

`Pinger` in `internal/web/server.go` follows the same idea with one method.

## Values, pointers and nil

`Question.Image` is a `*Image` because "no image" is a real case, shown by `nil`.
`Options` is a slice of plain values, as an option always exists as part of a
question.

Methods that change their receiver need a pointer: `(ps *Problems) add` appends
to the caller's slice. `(ps Problems) Error` only reads, so it takes a value.

## Errors that carry data

`Problems` is a slice with an `Error() string` method, so it *is* an `error`.
The parser collects problems instead of stopping at the first. A caller that
wants the individual entries gets them back with `errors.AsType[Problems](err)`.
The admin page will use that.

A trap to know: `Load` returns `problems` only inside `if len(problems) > 0`.
Returning an empty `Problems` as an `error` would give a **non-nil** error,
because the interface value would still hold a type.

## Walking the Markdown tree

goldmark turns the text into a tree, and `addBlock` decides where each block
belongs. `children` and `descendants` in `markdown.go` are iterators
(`iter.Seq`): functions you can use in a `for ... range` loop.

## `fs.FS`: files without a disk

`Load` takes an `fs.FS`. The program passes `os.DirFS("content")`; tests pass
`fstest.MapFS`, a map in memory. `fs.FS` also refuses paths that leave its root,
so an image link like `../../secret.png` is rejected.

## Transactions

`ReplaceBank` begins a transaction and immediately defers `tx.Rollback()`.
Any early return undoes everything; after a successful `Commit` the rollback
does nothing. `TestReplaceBankChangesNothingOnFailure` proves it.

Two design choices to notice in `question_bank.go`:

- A **content hash** tells whether a question changed, without comparing fields.
- Questions are **archived, not deleted**, and keep their database ID, because
  statistics will point to it.

SQL values always go through `?` placeholders, never string concatenation. That
is what prevents SQL injection.

## Embedded migrations

`//go:embed` puts the `.sql` files in the binary. `store.Open` applies the ones
the database has not seen. Never edit a migration that has already run anywhere
that matters: add a new file, `00002_...sql`.

## Fuzzing

`FuzzParseFile` lets Go invent inputs and checks that the parser never panics or
accepts an incomplete question:

    go test ./internal/question -run '^$' -fuzz FuzzParseFile -fuzztime 30s

## Try it

1. Break a question in two ways, run `import --dry-run`, and find the code that
   produces each message.
2. Remove `defer tx.Rollback()` and run the store tests. Which one fails, why does
   it take five seconds, and where does that number come from?
3. Add a rule: two options of one question cannot have the same text. Write the
   test case in `TestParseFileProblems` first, then the code in `checkComplete`.
