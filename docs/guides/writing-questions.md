# Writing questions

- `subjects.yaml` lists the subjects in display order.
- Every other `.md` file holds questions. You can split a subject over as many
  files as you like. `README.md` files are ignored.

The questions and exam numbers in the repository are placeholders.

Everything is in the folder `content`:

```text
content/
├── subjects.yaml
├── meteorologia/
│   ├── nubi.md
│   └── images/
└── navigazione/
    └── ...
```

## Format

```markdown
---
subject: meteorologia
---

## met-001

Text of the question, with **formatting** if needed.

![Description of the image](images/cloud.png)

- [ ] Wrong answer
- [x] Correct answer
- [ ] Wrong answer

> Explanation of the correct answer.
>
> ![Description of the drawing](images/drawing.png)
```

| Part | Rules |
|---|---|
| `subject` | A `slug` from `subjects.yaml` |
| `## met-001` | Permanent, unique ID: lowercase letters, digits, hyphens |
| Images | Optional, at most one before the options and one in the explanation, each alone in its paragraph. The path is relative to the file. PNG, JPEG, WebP or GIF |
| Options | 2 to 6, exactly one marked `[x]` |
| Explanation | Optional, after the options |

HTML is not supported.

The image of an explanation is shown below its text, wherever you put it. To update an image,
replace the file; that needs no import.

**Never change or reuse an ID.** Statistics are attached to it. You can freely
edit a question's text or move it to another file.

## Subjects

`subjects.yaml` holds the names and the rules of the real exam:

```yaml
subjects:
  - slug: meteorologia
    name_it: Meteorologia
    name_en: Meteorology
    exam: {questions: 16, minutes: 20}
```

A `slug` is as permanent as a question ID.

## Keep your questions private

Your questions do not have to be in this repository. Copy the folder `content` to
another place, for example `~/ppl-questions`, and write there. Then set its path in
`.env`:

```sh
CONTENT_DIR=/home/you/ppl-questions
```

Run `make up` and `make import-docker`. The placeholders disappear from the app, because
they are not in your folder.

Put the folder in a private Git repository, or copy it regularly:
`make backup` saves the database, which has the texts but not the Markdown files
or the images.

Without Docker, use `CONTENT_DIR=~/ppl-questions make import run`.

## Check and import

```sh
make import-docker                              # into the running container
make import                                     # into the local database, with Go
go run ./cmd/pplexam import --dry-run           # only check, with Go
```

Admins can also use the button on the admin page.

If any file has a mistake, all mistakes are listed and nothing is imported:

```text
import failed, nothing was changed:
meteorologia/nubi.md:12: question "met-003" has 2 correct options, want 1
```

Removed questions are archived, and return if you add them back.
[Request flows](../architecture/flows.md#importing-questions) shows the steps.
