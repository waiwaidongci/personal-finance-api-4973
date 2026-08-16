# Personal Finance API

A small Gin + SQLite API for personal income and expense records. Amounts are stored as integer minor currency units to avoid floating point errors.

## Project layout

```text
cmd/server/main.go
internal/config
internal/model
internal/repository
internal/service
internal/handler
internal/router
internal/middleware
migrations
```

## Run

```bash
go mod tidy
go run ./cmd/server
```

The server listens on port `18001` by default.

Configuration is read from environment variables:

- `PORT` (default `18001`)
- `DB_PATH` (default `./data/personal_finance.db`)
- `MIGRATIONS_PATH` (default `./migrations`)
- `GIN_MODE` (default `release`)

## API

All endpoints return:

```json
{"code":0,"message":"success","data":{}}
```

### Create a transaction

```bash
curl -X POST http://localhost:18001/api/v1/transactions \
  -H 'Content-Type: application/json' \
  -d '{"type":"income","amount":500000,"category":"salary","description":"August salary","date":"2026-08-01"}'
```

### List transactions

```bash
curl 'http://localhost:18001/api/v1/transactions?page=1&page_size=20&type=income&month=2026-08'
```

### Monthly summary

```bash
curl 'http://localhost:18001/api/v1/summary/monthly?month=2026-08'
```

### Update a transaction

```bash
curl -X PUT http://localhost:18001/api/v1/transactions/1 \
  -H 'Content-Type: application/json' \
  -d '{"amount":520000}'
```

### Delete a transaction

```bash
curl -X DELETE http://localhost:18001/api/v1/transactions/1
```
