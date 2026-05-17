# Observability

## Logging

Uber zap via `pkg/logging`, configured in TOML `[log]`.

HTTP requests are logged in `internal/http/middleware.go` with method, path, status, duration, and Chi request ID.

## Metrics

Prometheus endpoint: `GET /metrics`

Custom metrics (from `pkg/observability/metrics.go`):

- `http_requests_total{method,path,status}`
- `http_request_duration_seconds{method,path}`

Prometheus middleware is registered in `internal/routes/router.go`.

## Tracing

OpenTelemetry OTLP/gRPC exporter, configured in `[tracing]`:

```toml
[tracing]
enabled = true
endpoint = "otel-collector:4317"
service_name = "transactions-service"
```

The HTTP router is wrapped with `otelhttp` in `internal/routes/router.go` (`NewRouter`).

Disable tracing locally with `enabled = false` in `default.toml`.
