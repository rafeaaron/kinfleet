# Backend

Go API for Kinfleet. Connects to Odoo and Supabase.

- Language: Go
- Deploy: Render

## Layout

```
cmd/server/       entrypoint
internal/config/  environment config
internal/httpapi/ routes and handlers
```

## Run

```bash
cp .env.example .env   # fill in values; never commit .env
go run ./cmd/server
curl localhost:8080/health
```

## Test

```bash
go test ./...
```

## Render

- Root directory: `backend`
- Build command: `go build -o server ./cmd/server`
- Start command: `./server`
- Health check path: `/health`
