---
hide_table_of_contents: true # leaves more room for the diagrams
---

# Domain model

These are the main types and their methods. Fields that only matter for display are
left out.

## Question bank

The package `question` describes the Markdown files.

```mermaid
classDiagram
    direction LR
    class Bank
    class Subject {
        +Slug string
        +NameIT string
        +NameEN string
    }
    class ExamRules {
        +Questions int
        +Minutes int
    }
    class Question {
        +ID string
        +PromptHTML string
        +ExplanationHTML string
    }
    class Image {
        +Path string
        +Alt string
    }
    class Option {
        +HTML string
        +Correct bool
    }
    class Importer {
        +Run(userID) Changes
        +History() ImportRun[]
    }
    class ImportRun {
        +At Time
        +Username string
        +Error string
    }
    class Changes {
        +Added int
        +Updated int
        +Restored int
        +Archived int
        +Unchanged int
    }

    Bank "1" *-- "*" Subject
    Bank "1" *-- "*" Question
    Subject *-- ExamRules
    Question --> Subject : SubjectSlug
    Question *-- "0..2" Image : of prompt and explanation
    Question *-- "2..6" Option
    Importer ..> Bank : loads
    Importer ..> ImportRun : records
    ImportRun *-- Changes
```

`Load` only returns a `Bank` when every file is valid. Code that receives one does not
have to check again that a question has exactly one correct option.

## Study sessions

The package `study` holds the rules for answering.

```mermaid
classDiagram
    direction LR
    class Service {
        +StartPractice(userID, subject, count)
        +StartMistakes(userID, subject)
        +StartExam(userID, subject)
        +Session(userID, sessionID) Session
        +Answer(userID, sessionID, number, optionID)
        +Finish(userID, sessionID)
    }
    class Session {
        +UserID int64
        +Mode Mode
        +StartedAt Time
        +Deadline Time
        +FinishedAt Time
        +CanAnswer(number) bool
        +Reveals(number) bool
        +NextOpen(number) Item
        +Resume() Item
        +Score() Score
    }
    class Mode {
        <<enumeration>>
        practice
        mistakes
        exam
    }
    class Item {
        +Number int
        +QuestionID int64
        +ShuffleSeed int64
        +Marked bool
    }
    class Answer {
        +OptionID int64
        +Correct bool
        +At Time
        +Duration Duration
    }
    class Score {
        +Correct int
        +Answered int
        +Total int
        +Percent() int
        +PassesExam() bool
    }

    Service ..> Session : creates, loads
    Session --> Mode
    Session "1" *-- "1..*" Item
    Item *-- "0..1" Answer
    Session ..> Score : calculates
```

- `Reveals` is the only place that decides whether a result may be shown.
- `ShuffleSeed` gives the options the same order each time the page is loaded.
- `Answer.Correct` is stored. Editing a question later does not change old results.

[Study sessions](study-sessions.md) shows how a session changes over time.

## Accounts and statistics

```mermaid
classDiagram
    direction LR
    class User {
        +ID int64
        +Username string
        +Role Role
        +Language Language
        +IsAdmin() bool
    }
    class Account {
        +PasswordHash bytes
    }
    class UserDetails {
        +CreatedAt Time
        +Disabled bool
    }
    class LoginSession {
        +TokenHash string
        +ExpiresAt Time
    }
    class Report
    class Figures {
        +Answered int
        +Correct int
        +Seen int
        +Sessions int
        +StudyTime Duration
        +ExamsPassed int
        +CorrectPercent() int
        +AverageSession() Duration
    }
    class Day {
        +Date Time
        +Correct int
        +Wrong int
    }

    Account *-- User : embeds
    UserDetails *-- User : embeds
    User "1" <-- "*" LoginSession
    Report *-- "1" Figures : Total
    Report *-- "*" Figures : per subject
    Report *-- "14" Day
```

`User` has no password hash. Only `Account`, which never leaves the login code, has
one.
