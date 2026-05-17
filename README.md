# Transactions Service

HTTP microservice for cardholder **accounts** and **transactions**, backed by MySQL.

## Summary

- Create and retrieve accounts by `account_id` and `document_number`
- Create transactions linked to accounts with automatic amount sign rules by operation type
- Observability: zap logging, Prometheus metrics, OpenTelemetry tracing
- Kubernetes-friendly: health checks DB, Dockerfile, configurable via environment variables

## Data models

### Account

| Field | Type | Description |
|-------|------|-------------|
| `account_id` | UUID | Primary key |
| `document_number` | string | Unique cardholder document |
| `created_at` | timestamp | Set on create; returned on `POST` only, not on `GET` |

### Transaction

| Field | Type | Description |
|-------|------|-------------|
| `transaction_id` | UUID | Primary key |
| `account_id` | UUID | FK → accounts |
| `operation_type_id` | int | See operation types |
| `amount` | decimal | Signed per rules below |
| `event_date` | datetime | Business event time (optional on create; defaults to now UTC) |

### Operation types

| ID | Name | Amount sign |
|----|------|-------------|
| 1 | Normal Purchase | Negative |
| 2 | Purchase with installments | Negative |
| 3 | Withdrawal | Negative |
| 4 | Credit Voucher | Positive |

## API (v1)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/accounts` | Create account |
| GET | `/v1/accounts/{accountId}` | Get account |
| POST | `/v1/transactions` | Create transaction |
| GET | `/health` | Health + DB ping |
| GET | `/metrics` | Prometheus metrics |
| GET | `/swagger/index.html` | Swagger UI |

## Build & run

```bash
make deps
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS visa;"
make migrate      # applies internal/db/migrations (see docs/db.md)
make run          # uses APP_ENV=dev
./scripts/run.sh  # same as make run
```

### Environment

| Variable | Description |
|----------|-------------|
| `APP_ENV` / `GO_ENV` | Overlay config: `dev`, `prod` |
| `DATABASE_DSN` | Override MySQL DSN |
| `HTTP_ADDR` | Override listen address |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | OTLP collector endpoint |

## Makefile commands

| Command | Description |
|---------|-------------|
| `make build` | Generate Swagger + compile `bin/service` |
| `make test` | Unit tests (with race detector) |
| `make coverage` | Coverage report |
| `make lint` | golangci-lint |
| `make deps` | Install tooling |
| `make run` | Run locally via `scripts/run.sh` |
| `make migrate` | Apply SQL migrations |
| `make swagger` | Regenerate OpenAPI under `docs/swagger/` |

## Swagger

http://localhost:8080/swagger/index.html

Spec: `docs/swagger/swagger.json`

## Tests

```bash
make test
make coverage
```

## Project structure

```
cmd/service/              # Entrypoint
internal/
  handlers/               # HTTP handlers (Swagger annotations)
  routes/                 # Route registration only
  domain/
    account/              # GORM model, DTOs, mappers
    transaction/
    health/
  accounts/               # Account service + repo.go
  transactions/           # Transaction service + repo.go
  db/                     # GORM pool, migrations, shared DB helpers
  config/                 # Viper TOML loading
  errors/                 # Centralized domain errors
  http/                   # Middleware, JSON, DecodeAndValidate
pkg/
  validation/             # validator/v10 wrapper
  logging/                # zap setup
  observability/          # Prometheus + OpenTelemetry
util/constants/           # Operation types, health statuses
configs/
scripts/
docs/
.github/workflows/
Dockerfile
```

## Docker

```bash
docker build -t transactions-service .
docker run --rm -p 8080:8080 \
  -e DATABASE_DSN='root:pass@tcp(host.docker.internal:3306)/visa?parseTime=true&multiStatements=true' \
  transactions-service
```

## Documentation

- [docs/api.md](docs/api.md) — HTTP endpoints and payloads
- [docs/accounts.md](docs/accounts.md) — Account domain
- [docs/transactions.md](docs/transactions.md) — Transaction domain
- [docs/domain.md](docs/domain.md) — Models, DTOs, mappers, repos
- [docs/config.md](docs/config.md) — TOML and env vars
- [docs/db.md](docs/db.md) — Migrations and GORM
- [docs/logging.md](docs/logging.md) — zap setup
- [docs/observability.md](docs/observability.md) — Metrics and tracing
- [docs/test-cases.md](docs/test-cases.md) — Manual API test matrix
