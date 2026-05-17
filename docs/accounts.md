# Accounts domain

Business logic in `internal/accounts/accounts.go`. Persistence in `internal/accounts/repo.go`.

## Create

- Request validated via `CreateAccountRequest` DTO tags (`document_number` required, max 32 chars)
- Generates UUID `account_id`
- Persists via repository
- Duplicate `document_number` → HTTP **409** (`document_number already exists`)

## Get

- Path `accountId` validated as UUID
- Returns `GetAccountResponse` (`account_id`, `document_number` only — no `created_at`)
- Missing account → HTTP **404**

## Create vs get responses

| Endpoint | DTO | Includes `created_at` |
|----------|-----|------------------------|
| `POST /v1/accounts` | `AccountResponse` | Yes |
| `GET /v1/accounts/{id}` | `GetAccountResponse` | No |

Mappers: `ToAccountResponse`, `ToGetAccountResponse` in `internal/domain/account/mapper.go`.
