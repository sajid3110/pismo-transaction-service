# HTTP API

All business endpoints are versioned under `/v1/`. Handlers live in `internal/handlers/`; routes are registered in `internal/routes/`.

## Accounts

### POST /v1/accounts

```json
{ "document_number": "12345678900" }
```

Response `201`:

```json
{
  "account_id": "uuid",
  "document_number": "12345678900",
  "created_at": "2026-05-17T12:00:00Z"
}
```

Errors: `400` validation, `409` duplicate `document_number`.

### GET /v1/accounts/{accountId}

Response `200`:

```json
{
  "account_id": "uuid",
  "document_number": "12345678900"
}
```

No `created_at` on GET. Errors: `400` invalid UUID, `404` not found.

## Transactions

### POST /v1/transactions

```json
{
  "account_id": "uuid",
  "operation_type_id": 1,
  "amount": 100.50,
  "event_date": "2026-05-17T12:00:00Z"
}
```

`event_date` is optional; when omitted the server sets current UTC time.

Response `201`:

```json
{
  "transaction_id": "uuid",
  "account_id": "uuid",
  "operation_type_id": 1,
  "amount": "-100.5",
  "event_date": "2026-05-17T10:00:00Z",
  "created_at": "2026-05-17T12:00:00Z"
}
```

`amount` is serialized as a JSON string (shopspring/decimal). Sign rules apply automatically.

Errors: `400` validation, `404` unknown account.

## Operations

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Status + MySQL ping (`200` or `503` if DB down) |
| GET | `/metrics` | Prometheus text metrics |
| GET | `/swagger/index.html` | OpenAPI UI (`/swagger/doc.json`) |
