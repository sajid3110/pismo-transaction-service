# Domain layer

Domain packages hold GORM models, API DTOs, and mappers. Repositories live in domain service packages, not here.

## Layout

```
internal/domain/
  account/
    model.go    # GORM entity (accounts table)
    dto.go      # Request/response DTOs with validate tags
    mapper.go   # ToAccountResponse, ToGetAccountResponse
  transaction/
    model.go    # Transaction + OperationType entities
    dto.go      # CreateTransactionRequest, TransactionResponse
    mapper.go   # ToTransactionResponse, ToModel
  health/
    dto.go      # Health Response + NewResponse
```

## Validation

DTOs use `validate` struct tags. Handlers call:

- `httppkg.DecodeAndValidate` for JSON bodies
- `validation.Validate` for path params (e.g. `GetAccountPathParams`)

Custom validators in `pkg/validation`:

- `nonzero_decimal` — for transaction `amount`

## Errors

Services and repositories return errors from `internal/errors` (`ErrNotFound`, `ErrValidation`, `ErrConflict`, etc.). HTTP mapping is in `internal/http/response.go`.

## Repositories (persistence)

| Package | File | Responsibility |
|---------|------|----------------|
| `internal/accounts` | `repo.go` | Account CRUD / exists |
| `internal/transactions` | `repo.go` | Transaction create, operation type lookup |

Services depend on `Repository` interfaces, not a shared `db.Store`.
