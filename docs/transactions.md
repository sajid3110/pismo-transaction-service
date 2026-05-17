# Transactions domain

Business logic lives in `internal/transactions/transactions.go`. Persistence is in `internal/transactions/repo.go`.

## Sign rules

`NormalizeAmount` enforces:

- Operation types **1, 2, 3** → stored as **negative** (absolute value, then negated)
- Operation type **4** (Credit Voucher) → stored as **positive**

Input may be positive or negative; the service normalizes to the correct sign.

## Event date

`event_date` is **optional** on create. When omitted, `NormalizeEventDate` sets it to the current UTC time before persistence.

## Validation

Request validation uses struct tags on `internal/domain/transaction/dto.go` (`validate` + custom `nonzero_decimal`), applied in handlers via `httppkg.DecodeAndValidate`.

Service-level checks:

- `account_id` must exist (`accounts.Repository.Exists`)
- `operation_type_id` must exist in `operation_types` (1–4)
- `amount` must be non-zero (DTO + `NormalizeAmount`)

## Persistence

`internal/transactions/repo.go` writes to the `transactions` table. The transaction service also uses `accounts.Repository` to verify the account exists.
