# Writing questions

- `subjects.yaml` lists the subjects in display order.
- Every other `.md` file holds questions. You can split a subject over as many
  files as you like. `README.md` files are ignored.

All current questions and exam numbers are placeholders.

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
```

| Part | Rules |
|---|---|
| `subject` | A `slug` from `subjects.yaml` |
| `## met-001` | Permanent, unique ID: lowercase letters, digits, hyphens |
| Image | Optional, at most one, alone in its paragraph. The path is relative to the file. PNG, JPEG, WebP or GIF |
| Options | 2 to 6, exactly one marked `[x]` |
| Explanation | Optional, after the options |

HTML is not supported.

**Never change or reuse an ID.** Statistics are attached to it. You can freely
edit a question's text or move it to another file.

## Check and import

```sh
go run ./cmd/pplexam import --dry-run   # only check
make import                             # into the local database
make import-docker                      # into the running container
```

If any file has a mistake, all mistakes are listed and nothing is imported.
Removed questions are archived, and return if you add them back.
