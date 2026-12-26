# Milestone 3: accounts and pages

The first pages in the browser: login, language switch and the subject list.
Follow a request for `/` through the code:

```
web/app.go           withMiddleware: log -> recover -> headers -> CSRF -> size limit
                     routes: picks the handler
web/visitor.go       identifyVisitor: who is this, and in which language?
                     requireLogin: not logged in? go to /login
web/home.go          showHome: asks for the subjects
store/subjects.go    runs the SQL query
web/templates.go     render: fills in templates/home.html inside layout.html
```

Then follow a login: `web/account.go` (form) -> `auth/service.go` (rules) ->
`store/users.go` (SQL).

## Handlers as methods

Handlers need the database, the logger, the templates. They are methods of
`app`, which holds these dependencies, so there are no global variables. `app`
embeds `Options`, which is why a handler can write `a.Auth` directly.

## Middleware, continued

A middleware takes a handler and returns another. `routes` uses two helper
functions, `public` and `private`, so each route shows at a glance who may open
it. Forgetting the visitor would be a bug, so `visitorFrom` panics in that case
instead of quietly treating everybody as logged out.

## Context values

`identifyVisitor` runs before the handler and passes its result along in the
request's `context.Context`. The key has the private type `visitorKey`, so no
other package can read or overwrite the value. Use context values only for data
that belongs to one request, never for dependencies.

## Templates

`html/template` knows whether a value lands in text, an attribute or a URL, and
escapes it accordingly. A username like `<script>` is shown, not executed.

- `layout.html` has `{{block}}` placeholders that each page fills with `{{define}}`.
- Inside `{{range}}` and `{{with}}`, `.` changes meaning. `$` is always the
  whole view, hence `$.T`.
- `render` writes to a buffer first. If a template fails halfway, the user gets
  a clean error and not half a page.

## Passwords and sessions

| Secret | Stored as | Why |
|---|---|---|
| Password | bcrypt hash | People choose guessable passwords, so checking one must be slow |
| Session token | SHA-256 hash | 130 random bits cannot be guessed, so a fast hash is enough |

- Login gives the same answer for an unknown user and a wrong password, and
  takes the same time (`decoyHash`). Otherwise it would reveal who has an account.
- `RateLimiter` slows down guessing. Many requests use its map at once, so a
  `sync.Mutex` protects it. Its test runs 100 goroutines under `-race`.
- `RoleUser` is fixed in the sign-up code. Reading it from the form would let
  anyone become an admin.

## Security in the browser

- **CSRF:** another site could submit a form to ours using your cookie.
  `http.CrossOriginProtection` and `SameSite=Lax` stop that. It is also why
  logging out is a `POST` and not a link.
- **Open redirect:** `/login?next=https://evil.example` must not send you there.
  See `localURL` and the surprising cases in its test.
- **X-Forwarded-For:** anybody can send this header, so `clientIP` believes it
  only from a trusted proxy.

## Generics

`read[T any]` in `config.go` handles every setting: the type of the fallback and
of the parser decides `T`. Compare it with the repeated `if` blocks in the
previous commit.

## Testing the whole app

`app_test.go` starts the real app with a real database and drives it with a
small `browser` helper that keeps cookies. The tests read like a list of
features. Only the bcrypt cost is lowered, or they would take minutes.

## Try it

1. Add the line `<p>{{.T "home.intro"}}</p>` to `home.html` without a
   translation. Which test fails? Fix it properly.
2. In `login`, replace `form.Next` with `r.PostFormValue("next")` and run the
   tests. Which addresses get through?
3. Remove the two mutex lines from `RateLimiter.Allow` and run
   `go test -race ./internal/auth`. Read the report.
