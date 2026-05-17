# Logging

Logging uses Uber [zap](https://github.com/uber-go/zap).

## Package

`pkg/logging` builds the zap logger used by `cmd/service`.

## Configuration

```toml
[log]
level = "info"
development = false
```

- `development = true` — console-friendly output
- `development = false` — JSON production logs

Levels: `debug`, `info`, `warn`, `error`.

## HTTP

`internal/http/middleware.go` logs each request (method, path, status, duration, request ID).

Panic recovery in the same package logs stack traces and returns HTTP 500.
