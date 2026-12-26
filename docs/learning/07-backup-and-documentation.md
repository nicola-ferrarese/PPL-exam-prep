# Milestone 7: backup and documentation

A command that copies the database safely, and this documentation site.

Read `internal/store/backup.go`, then `cmd/pplexam/backup.go`.

## Why not simply copy the file?

In WAL mode, the newest changes are in a second file, `pplexam.db-wal`. Copying two files
while somebody writes can catch them at different moments, and the copy is damaged.

`VACUUM INTO` is a normal SQL statement. It reads one consistent state, like any other
query, and writes it to a new file. `TestBackupWhileInUse` proves it: a second connection
is in the middle of a transaction, and the backup has the state from before.

## A file is complete or missing

`Backup` writes to `....db.partial`, checks the copy, and only then calls `os.Rename`. On
one file system, a rename happens completely or not at all. Whoever sees a file ending in
`.db` can rely on it.

`f.Sync()` comes before the rename. Without it, the data may still be in memory when the
power fails, although the file has its final name.

## Layouts instead of regular expressions

Go describes a date format by writing down one particular moment: 2 January 2006, 15:04:05.
The same constant works in both directions:

```go
const backupName = "pplexam-20060102T150405Z.db"

now.UTC().Format(backupName)       // creates a file name
time.Parse(backupName, entry.Name()) // recognizes it
```

`PruneBackups` deletes files, so it must be sure that they are its own. If `time.Parse`
fails, the file is left alone.

## Deleting carefully

- The new backup must exist before old ones are deleted.
- By default nothing is deleted. You have to ask for it with `--keep`.

## Diagrams that can be reviewed

The diagrams are Mermaid text inside the Markdown files. They change in the same commit as
the code, and a diff shows what changed. An image would need its own program and
would soon be out of date.

The site is built in a container, with broken links as errors. The final image only has
the finished pages and a web server, just as the image of the app has no Go compiler.

## Try it

1. Make a backup, answer some questions, and restore it as described in
   [Administration](../guides/administration.md#restore). Are the answers gone?
2. In `copyDatabase`, replace `VACUUM INTO` with `os.ReadFile` and `os.WriteFile`. Which
   test fails, and what is missing from the copy?
3. Pick a method of `study.Service` and draw its sequence diagram before reading the
   code. Then compare.
