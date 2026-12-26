# Security

The app is meant to be reachable from the internet, behind a proxy that adds HTTPS.

| Risk | Protection | Where |
|---|---|---|
| Stolen database or backup | Passwords are hashed with bcrypt. Login tokens are stored as a hash. Both files are only readable by their owner | `auth`, `store` |
| Guessing passwords | 10 attempts per address in 10 minutes. At least 10 characters | `auth/ratelimit.go` |
| Finding out who has an account by logging in | Same message and same duration for unknown users | `auth.Service.Login` |
| Stealing the login cookie | `HttpOnly`, `Secure`, `SameSite=Lax` | `web/cookies.go` |
| Forms sent from other sites | `http.CrossOriginProtection` | `web/app.go` |
| Injected scripts | Templates escape texts. HTML in questions is refused. The Content-Security-Policy only allows files of the app itself | `web`, `question` |
| Reading other users' sessions | Every query includes the user ID. The answer is "not found", as for a session that does not exist | `store/study.go` |
| Becoming an admin | Routes are registered with `requireAdmin`. Hidden links are not a protection | `web/app.go` |
| Cheating in an exam | The server enforces the deadline. Results are not in the page | `study.Session` |
| Forged client addresses | `X-Forwarded-For` only counts if it comes from `TRUSTED_PROXIES` | `web/clientip.go` |
| Unwanted accounts | Sign-up is off by default, and its pages do not exist then | `web/app.go` |
| A break-in through the app | The container has no shell and no root rights, and sees two folders | `Dockerfile` |

## Known limits

- The counter for login attempts is in memory. A restart resets it.
- Users cannot change their own password yet. An admin has to do it.
- There is no second factor.
