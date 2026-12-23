# API reference

Base URL for local development: `http://localhost:8080`.

All request and response bodies use JSON. Error responses use:

```json
{"error":{"code":"invalid_input","message":"..."}}
```

Except for health, register, and login, send `Authorization: Bearer <token>`. Registration and login return an HS256 token that expires after 24 hours. The API does not issue refresh tokens.

## Authentication

### Register

`POST /api/v1/auth/register`

```json
{"name":"Amina","email":"amina@example.com","password":"change-this-password"}
```

- Name: 1–80 characters after trimming.
- Email: valid address, normalized to lowercase.
- Password: 8–72 bytes (bcrypt's supported maximum).

Success: `201 Created` with `{"user":{"id":1,"name":"Amina","email":"amina@example.com","created_at":"..."},"token":"..."}`. Reusing an email returns `409 email_taken`.

### Login

`POST /api/v1/auth/login`

```json
{"email":"amina@example.com","password":"change-this-password"}
```

Success: `200 OK` with the same session shape. Unknown email and wrong password both return `401 invalid_credentials`.

## Categories

### Suggestions

`GET /api/v1/categories`

Returns common suggestions. Categories are free text, so custom values are accepted when creating transactions.

## Transactions

A transaction has `type` (`income` or `expense`), a positive integer `amount_paisa`, a `category`, optional `note`, and `occurred_at`. Currency is always `BDT`. The server returns timestamps in UTC RFC3339 format.

### Create

`POST /api/v1/transactions`

```json
{
  "type":"expense",
  "amount_paisa":12550,
  "category":"Food",
  "note":"Lunch",
  "occurred_at":"2026-11-13T09:30:00+06:00"
}
```

`occurred_at` may be omitted; the server's current time is used. Success: `201 Created` with the transaction object.

### List and filter

`GET /api/v1/transactions?from=2026-11-01&to=2026-11-30&limit=20&offset=0`

- `from` and `to` are optional `YYYY-MM-DD` calendar dates in `APP_TIMEZONE`. Each bound is inclusive.
- `limit` defaults to 20 and can be 1–100. `offset` defaults to 0 and cannot be negative.
- Results are newest first. Only the authenticated user's records are returned.

Success: `200 OK` with `{"transactions":[...],"limit":20,"offset":0}`.

### Read one

`GET /api/v1/transactions/{id}`

Returns `200 OK` with the transaction. A missing record and a record owned by another user both return `404 not_found`.

### Update

`PUT /api/v1/transactions/{id}`

Send `type`, `amount_paisa`, and `category` as for create. `note` may be omitted (it becomes empty); `occurred_at` may be omitted (the existing value is kept).

Success: `200 OK` with the updated transaction.

### Delete

`DELETE /api/v1/transactions/{id}`

Success: `204 No Content`. A missing/other user's record returns `404 not_found`.

## Summaries

`GET /api/v1/summary?period=weekly&date=2026-11-13`

- `period` is `daily`, `weekly`, or `monthly`; it defaults to `daily`.
- `date` is optional `YYYY-MM-DD` in `APP_TIMEZONE`; it defaults to today there.
- Weeks begin Monday and end Sunday, in the configured timezone.
- `balance_paisa = total_income_paisa - total_expense_paisa`.

Example response:

```json
{
  "period":"weekly",
  "start_date":"2026-11-09",
  "end_date":"2026-11-15",
  "currency":"BDT",
  "total_income_paisa":500000,
  "total_expense_paisa":12550,
  "balance_paisa":487450
}
```

## Status and errors

- `400 invalid_input` / `400 invalid_json`: malformed JSON, unsupported fields, or invalid values.
- `401 invalid_credentials` / `401 unauthorized`: login failure or missing/invalid bearer token.
- `404 not_found`: transaction does not exist for the authenticated user.
- `409 email_taken`: account email is already registered.
- `500 internal_error`: unexpected server/database error; response deliberately avoids internal details.

The application sets basic security headers and limits JSON request bodies to 1 MiB. It does not implement rate limiting or CORS configuration.
