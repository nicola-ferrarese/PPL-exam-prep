---
hide_table_of_contents: true # leaves more room for the diagrams
---

# Database

One SQLite file holds everything except the images, which stay in the content folder.

```mermaid
erDiagram
    subjects ||--o{ questions : contains
    questions ||--|{ options : offers
    users ||--o{ login_sessions : "is logged in with"
    users ||--o{ study_sessions : takes
    users |o--o{ import_runs : starts
    subjects ||--o{ study_sessions : "is studied in"
    study_sessions ||--|{ study_items : asks
    questions ||--o{ study_items : "is asked in"
    options |o--o{ study_items : "is chosen in"

    subjects {
        integer id PK
        text slug UK
        integer position
        text name_it
        text name_en
        integer exam_questions
        integer exam_minutes
        integer archived_at
    }
    questions {
        integer id PK
        text external_id UK "the ID in Markdown"
        integer subject_id FK
        text prompt_html
        text image_path
        text image_alt
        text explanation_html
        text explanation_image_path
        text explanation_image_alt
        text content_hash
        integer archived_at
    }
    options {
        integer id PK
        integer question_id FK
        integer position
        text html
        integer is_correct
    }
    users {
        integer id PK
        text username UK
        blob password_hash
        text role "user or admin"
        text language "it or en"
        integer created_at
        integer disabled_at
    }
    login_sessions {
        text token_hash PK
        integer user_id FK
        integer expires_at
    }
    study_sessions {
        integer id PK
        integer user_id FK
        integer subject_id FK
        text mode "practice, mistakes, exam"
        integer started_at
        integer deadline_at "only for exams"
        integer finished_at
    }
    study_items {
        integer session_id PK, FK
        integer number PK
        integer question_id FK
        integer shuffle_seed
        integer marked "for review"
        integer answered_at
        integer is_correct
        integer seconds_spent
        integer chosen_option_id FK
    }
    import_runs {
        integer id PK
        integer ran_at
        integer user_id FK "empty for the command line"
        integer added
        integer updated
        integer restored
        integer archived
        integer unchanged
        text error
    }
```

All times are Unix seconds. An empty `archived_at`, `disabled_at` or `finished_at` means "not
yet".

## Rules in the database

The Go code checks everything before it writes. The database checks the most important
rules again, so a bug cannot store nonsense:

- Tables are `STRICT`: a text does not fit into an integer column.
- Foreign keys are enforced on every connection.
- A unique index allows only one correct option per question.
- `CHECK` limits columns such as `role` and `mode` to their valid values.

## The view `counted_answers`

It lists all answers except those of open exams. Mistakes and statistics read from it, so
neither can reveal a result too early.

## Changes to the structure

The files in `internal/store/migrations` are numbered, and every start runs the ones that are
new. The binary contains them, so a new version always brings its own.

## Several users at once

SQLite runs in WAL mode: reading continues while something is being written. There is one
writer at a time, and others wait up to 5 seconds. Writing takes milliseconds here.
