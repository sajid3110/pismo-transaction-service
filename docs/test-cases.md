# API test cases

Manual verification run against `http://localhost:8080` on 2026-05-17.

## Manual change verification

| Change | Status | Notes |
|--------|--------|-------|
| `event_date` optional on `POST /v1/transactions` | **Pass** | Omitted field defaults to server UTC `now` via `NormalizeEventDate` |
| `created_at` removed from `GET /v1/accounts/{id}` | **Pass** | Response uses `GetAccountResponse` (no `created_at`) |
| `created_at` kept on `POST /v1/accounts` | **Pass** | Create still returns `AccountResponse` with `created_at` |

## Test matrix

| # | Method | Path | Input | Expected | Actual | Pass |
|---|--------|------|-------|----------|--------|-----|
| 1 | GET | `/health` | — | 200, `status: ok`, `database: ok` | 200, DB ok | Yes |
| 2 | GET | `/metrics` | — | 200, Prometheus text | 200, metrics body | Yes |
| 3 | POST | `/v1/accounts` | valid `document_number` | 201 + `account_id`, `created_at` | 201 | Yes |
| 4 | POST | `/v1/accounts` | duplicate `document_number` | 409 conflict | **409** `document_number already exists` | Yes |
| 5 | POST | `/v1/accounts` | empty `document_number` | 400 validation | 400 | Yes |
| 6 | GET | `/v1/accounts/{id}` | valid UUID | 200, no `created_at` | 200, 2 fields only | Yes |
| 7 | GET | `/v1/accounts/{id}` | unknown UUID | 404 | 404 | Yes |
| 8 | GET | `/v1/accounts/{id}` | invalid UUID | 400 | 400 | Yes |
| 9 | POST | `/v1/transactions` | purchase + positive amount | 201, negative `amount` | 201, `-100.5` | Yes |
| 10 | POST | `/v1/transactions` | credit voucher + negative amount | 201, positive `amount` | 201, `75` | Yes |
| 11 | POST | `/v1/transactions` | no `event_date` | 201, `event_date` ≈ now | 201, auto timestamp | Yes |
| 12 | POST | `/v1/transactions` | with `event_date` | 201, provided date | 201, `2026-05-17T10:00:00Z` | Yes |
| 13 | POST | `/v1/transactions` | unknown `account_id` | 404 | 404 | Yes |
| 14 | POST | `/v1/transactions` | `operation_type_id: 9` | 400 | 400 | Yes |
| 15 | POST | `/v1/transactions` | `amount: 0` | 400 | 400 | Yes |
| 16 | POST | `/v1/transactions` | invalid JSON | 400 | 400 | Yes |