# Database

MySQL with GORM connection pooling in `internal/db/gorm.go`. Domain queries live in:

- `internal/accounts/repo.go`
- `internal/transactions/repo.go`

Schema changes use [golang-migrate](https://github.com/golang-migrate/migrate).

## Migrations layout

```
internal/db/migrations/
  000001_init.up.sql
  000001_init.down.sql
```

Tables created:

- `operation_types` — reference data (IDs 1–4)
- `accounts` — cardholder accounts
- `transactions` — financial transactions

See also `internal/db/migrations/README.md` for a quick start.

## Prerequisites

1. **MySQL 8+** running locally or reachable from your machine.
2. **migrate CLI** with MySQL driver (installed via `make deps`):

   ```bash
   make deps
   # installs: go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   ```

3. **Database created** before the first `up`:

   ```bash
   mysql -uroot -e "CREATE DATABASE IF NOT EXISTS visa;"
   ```

## Run migrations

```bash
make migrate
```

Runs `scripts/migrate.sh up` with `APP_ENV=dev` by default (`Makefile`).

```bash
./scripts/migrate.sh up
./scripts/migrate.sh down
./scripts/migrate.sh version
```

## Configuration

The migrate script reads `dsn` from:

1. `configs/default.toml` — when env overlay has no `dsn` (e.g. `dev.toml`)
2. `configs/<APP_ENV>.toml` — when it defines `dsn` (e.g. `prod.toml`)

Override with:

```bash
export DATABASE_URL='mysql://root:secret@tcp(localhost:3306)/visa?multiStatements=true'
make migrate
```

Go-only DSN query params (`parseTime`, etc.) are stripped when building the migrate URL.

| Variable | Effect |
|----------|--------|
| `APP_ENV` / `GO_ENV` | Selects overlay config |
| `DATABASE_URL` | Full migrate URL (highest priority) |
| `CONFIG_FILE` | Legacy override (prefer `APP_ENV` + default.toml) |

## Pool settings (runtime)

From `[database]` in config:

- `max_open_conns`
- `max_idle_conns`
- `conn_max_lifetime`

## Health

`GET /health` pings MySQL via `db.Ping` and returns `database: ok` or `database: unavailable` (HTTP `503` when DB is down).

## Shared helpers

`internal/db/errors.go` exports `MapError` for duplicate key → `internal/errors.ErrConflict`.
