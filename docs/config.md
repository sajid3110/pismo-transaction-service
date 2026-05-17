# Configuration

Layered TOML in `configs/`:

| File | Role |
|------|------|
| `default.toml` | Base settings |
| `dev.toml` | Development overrides |
| `prod.toml` | Production overrides |

Load with `-env dev`, `APP_ENV=dev`, or `GO_ENV=dev`. See `internal/config/config.go`.

## Environment overrides

| Variable | Maps to |
|----------|---------|
| `CONFIG_PATH` | Directory containing `default.toml` (for tests/custom deploys) |
| `DATABASE_DSN` | `database.dsn` |
| `DATABASE_PASSWORD` | `database.password` |
| `HTTP_ADDR` | `server.http_addr` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `tracing.endpoint` |

## Sections

| Section | Purpose |
|---------|---------|
| `[server]` | `http_addr`, `read_timeout`, `write_timeout`, `idle_timeout`, `shutdown_timeout` |
| `[log]` | zap `level`, `development` |
| `[database]` | MySQL `dsn`, pool: `max_open_conns`, `max_idle_conns`, `conn_max_lifetime` |
| `[tracing]` | OpenTelemetry `enabled`, `endpoint`, `service_name` |

## Validation

Startup requires `database.dsn` (built from host/user/password/name if `dsn` is empty).

Duration fields in TOML use strings like `"10s"` (parsed via mapstructure hook).
