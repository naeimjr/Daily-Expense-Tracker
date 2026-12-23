# Daily Expense Tracker API

A small, beginner-friendly REST API for recording personal or small-business income and expenses. It is intentionally built with Go's standard `net/http` package and straightforward SQL so the request flow is easy to follow.

> Learning project, not a hosted financial service. It has not had an independent security review. Do not use it for sensitive or production financial data without adding operational safeguards and a proper security review.

## What it can do

- Register and log in with an email and password (passwords are hashed with bcrypt).
- Issue short-lived, signed JWT bearer tokens (24-hour expiry).
- Create, read, update, and delete a user's income and expense transactions.
- Record an open-text category and note for each transaction; see suggested categories.
- Filter transaction lists by inclusive calendar-date bounds and paginate results.
- Summarize income, expenses, and balance for a day, Monday-to-Sunday week, or month.
- Validate input, scope data queries to the authenticated user, and store money as integer paisa.

## Tech stack

- Go 1.23+
- `net/http` with Go's method-aware `ServeMux` routes
- SQLite via the pure-Go `modernc.org/sqlite` driver
- SQL migrations embedded in the binary
- bcrypt (`golang.org/x/crypto`)
- HS256 JWT (`github.com/golang-jwt/jwt/v5`)
- `testing` and `net/http/httptest`

## Money and date rules

- Currency is fixed to **BDT** in this starter project.
- Amounts use integer **paisa** to avoid floating-point rounding. For example, ৳125.50 is `12550` paisa. The API does not accept decimal amounts.
- `occurred_at` is RFC3339 with a timezone offset, for example `2026-11-13T09:30:00+06:00`. If omitted when creating a transaction, the server uses the current time.
- `APP_TIMEZONE` controls daily, weekly, and monthly boundaries. It defaults to `Asia/Dhaka`; weeks begin Monday.
- List `from` and `to` use `YYYY-MM-DD` in the application timezone; both dates are inclusive.

## Run locally

Install Go 1.23 or newer, then from the project directory:

```sh
# Linux/macOS: make a local secret. Do not commit this value.
export JWT_SECRET="$(openssl rand -hex 32)"
export ADDR="127.0.0.1:8080"
export DB_PATH="./data/expenses.db"
export APP_TIMEZONE="Asia/Dhaka"

go mod tidy
go run ./cmd/api
```

The database directory is created automatically. The API listens on `http://127.0.0.1:8080` by default (local machine only). `GET /api/v1/health` is a simple liveness check. Do not change `ADDR` to a public interface unless you have added TLS termination, firewalling, and deployment safeguards.

On Windows PowerShell, set a local secret without putting it in a file committed to Git:

```powershell
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$bytes = New-Object byte[] 32
$rng.GetBytes($bytes)
$env:JWT_SECRET = [BitConverter]::ToString($bytes).Replace("-", "").ToLowerInvariant()
$rng.Dispose()
$env:ADDR = "127.0.0.1:8080"
$env:DB_PATH = ".\data\expenses.db"
$env:APP_TIMEZONE = "Asia/Dhaka"
go mod tidy
go run ./cmd/api
```

See [`.env.example`](.env.example) for the configuration names. The application reads environment variables directly; it does not automatically load a `.env` file.

## Quick start with curl

Register with your details and copy the returned token.

```sh
curl -sS -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Amina","email":"amina@example.com","password":"change-this-password"}'
```

Use the returned token as `TOKEN` in the following examples:

```sh
TOKEN='paste-token-here'

# Create an expense of ৳125.50 in Food.
curl -sS -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"type":"expense","amount_paisa":12550,"category":"Food","note":"Lunch","occurred_at":"2026-11-13T09:30:00+06:00"}'

# List November 13 transactions (date bounds are inclusive).
curl -sS 'http://localhost:8080/api/v1/transactions?from=2026-11-13&to=2026-11-13' \
  -H "Authorization: Bearer $TOKEN"

# Get the current daily summary, or specify a period/date.
curl -sS 'http://localhost:8080/api/v1/summary?period=monthly&date=2026-11-13' \
  -H "Authorization: Bearer $TOKEN"
```

## API overview

Every route except registration, login, and health requires `Authorization: Bearer <token>`.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/v1/health` | Liveness check |
| `POST` | `/api/v1/auth/register` | Create account and return a token |
| `POST` | `/api/v1/auth/login` | Log in and return a token |
| `GET` | `/api/v1/categories` | Suggested category names (custom names are also accepted) |
| `POST` | `/api/v1/transactions` | Create an income or expense |
| `GET` | `/api/v1/transactions` | List/filter transactions; `from`, `to`, `limit`, `offset` |
| `GET` | `/api/v1/transactions/{id}` | Read one transaction owned by the caller |
| `PUT` | `/api/v1/transactions/{id}` | Replace transaction fields; omitted `occurred_at` keeps the existing date |
| `DELETE` | `/api/v1/transactions/{id}` | Delete one transaction owned by the caller |
| `GET` | `/api/v1/summary` | `period=daily|weekly|monthly`, optional `date=YYYY-MM-DD` |

Request/response details and error codes are in [`docs/api.md`](docs/api.md).

## Project layout

```text
cmd/api/                 Application entry point
internal/config/         Environment-based configuration
internal/handler/        HTTP routing, JSON, request validation boundary
internal/middleware/     JWT authentication middleware
internal/model/          Small data structures
internal/repository/     SQL interfaces and SQLite implementation
internal/service/         Validation, auth, date and business rules
migrations/               Embedded SQLite schema
```

The intended learning path is: read `cmd/api/main.go`, follow a route in `internal/handler`, then inspect the matching service method and SQL in `internal/repository`. Interfaces keep business rules testable without hiding the SQL.

## Test and check

```sh
go mod tidy
go fmt ./...
go test ./...
go vet ./...
```

GitHub Actions resolves modules, then runs tests and `go vet` on pushes and pull requests. Run `go mod tidy` locally and commit the generated `go.sum` before publishing. A passing test suite does not replace an independent security review.

## Security notes

- Keep `JWT_SECRET` private and at least 32 bytes. Rotate it by changing the secret; existing tokens will stop working.
- Never commit `.env`, database files, real credentials, or real financial records. `.gitignore` excludes common local files.
- Passwords are hashed with bcrypt; the API never returns the password hash.
- SQL uses parameterized queries. Transaction lookups and writes include the authenticated user's ID to prevent cross-account access.
- This starter has no email verification, password reset, refresh tokens, rate limiting, backups, encryption-at-rest configuration, TLS termination, or audit trail. Add and review those before any real deployment.
- User registration is open. A public deployment needs abuse controls and operational monitoring.

## Contributing

Small, focused pull requests are welcome. Please include tests for behavior changes, run `go fmt ./...`, `go test ./...`, and `go vet ./...`, and never include secrets or real personal/financial information. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## License

MIT. See [`LICENSE`](LICENSE).
