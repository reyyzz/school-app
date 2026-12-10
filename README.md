# school-app — Secure JSON API with Go

Practical module **Session 13**: a JSON API, CSRF protection, rate limiting, session expiry and security
headers, built on top of the Session 12 student-management app (relational CRUD, login, admin/staff roles).

Stack: Go (`net/http`, `encoding/json`, `database/sql`, `html/template`), `golang.org/x/crypto/bcrypt`,
MySQL/MariaDB (XAMPP), Bootstrap 5, vanilla JavaScript (`fetch`).

## Run it

1. Start **MySQL** in XAMPP and import `database.sql` (phpMyAdmin → Import, or `mysql -u root < database.sql`).
   It is safe to re-run: nothing is dropped.
2. Create the first admin: `go run ./cmd/seedadmin` (username `admin`, password `admin123`).
3. `go run .` then open <http://localhost:8080>.

Go 1.22+ is required (method-and-path routes such as `PUT /api/students/{id}`).
DB settings: `DB_DSN` environment variable, default `root:@tcp(127.0.0.1:3306)/db_school`.
Set `SECURE_COOKIES=1` when serving over HTTPS.

## JSON API

| Request | Who | Success | Errors |
|---|---|---|---|
| `POST /api/login` | public | 200 (returns `csrf_token`) | 400, 401, 429 |
| `POST /api/logout` | logged in | 204 | 401, 403 |
| `GET /api/me` | logged in | 200 | 401 |
| `GET /api/majors` | logged in | 200 | 401 |
| `GET /api/students` | logged in | 200 | 401 |
| `GET /api/students/{id}` | logged in | 200 | 400, 401, 404 |
| `POST /api/students` | logged in | 201 + `Location` | 400, 401, 403, 413, 422 |
| `PUT /api/students/{id}` | logged in | 200 | 400, 401, 403, 404, 413, 422 |
| `DELETE /api/students/{id}` | **admin** | 204 | 400, 401, 403, 404 |

Every error has the same shape: `{"error": "..."}`. 401 = "who are you?", 403 = "you may not",
422 = "valid JSON, wrong data".

```bash
# log in, keep the cookie, read the CSRF token from the response
curl -i -c cookies.txt -d '{"username":"admin","password":"admin123"}' http://localhost:8080/api/login
# every write must send the token back in a header
curl -i -b cookies.txt -H "X-CSRF-Token: <csrf_token>" \
     -d '{"nim":"2301009","name":"Rina","major_id":2}' http://localhost:8080/api/students
```

A demo page that uses the API with `fetch` is at `/api-demo` (logged in).

## Hardening (Part 2)

| Threat | Defence | Where |
|---|---|---|
| CSRF (image / `fetch` / form on another site) | `POST /delete` only; per-session token in a hidden field (`csrf`) or `X-CSRF-Token` header, compared in constant time | `auth.go` (`csrfOK`), `api.go` |
| Password guessing | 5 failed logins per minute per IP → `429` + `Retry-After`; checked *before* the password | `security.go`, both login handlers |
| Forgotten logins | 30-minute idle timeout, extended by activity; background cleanup | `auth.go` |
| Clickjacking, sniffing, leaked referrers, foreign scripts | `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `Content-Security-Policy` | `security.go` |
| Huge request bodies | 1 MB limit → `413` | `security.go`, `readJSON` |
| Slowloris | `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` | `main.go` |
| Cookie theft over HTTP | `HttpOnly`, `SameSite=Lax`, `Secure` when `SECURE_COOKIES=1` | `auth.go` |

Known limits (module homework): the CSP still allows `'unsafe-inline'`; the login form has no CSRF token;
`GET /logout` logs out on a plain link; sessions and rate-limit counters live in memory (a restart clears them).

## Tests

`go test ./...` covers session idle expiry, unique CSRF tokens, the CSRF check and the rate limiter.
The git history follows the module: baseline (Session 12) → Part 1 (JSON API) → Part 2 (hardening) → pretend attack site removed.

## Files

```
main.go                 routes, middleware chain, server timeouts
db.go                   connection, majors, MySQL error helpers
auth.go                 sessions, idle expiry, CSRF token, guards
security.go             rate limiter, security headers, body limit
api.go                  the JSON API
handlers_*.go           HTML pages (students, auth, users)
cmd/seedadmin           creates admin / admin123
templates/              Bootstrap pages (CSRF hidden field in every form)
database.sql            db_school schema + sample data
```
