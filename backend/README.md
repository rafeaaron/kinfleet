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

## Supabase

The backend is the only part of Kinfleet that talks to Supabase. The web and
mobile apps call this API, never Supabase directly, so they never hold a
Supabase key.

Set `SUPABASE_URL`, `SUPABASE_PUBLISHABLE_KEY`, `SUPABASE_SECRET_KEY` and
`SUPABASE_JWKS_URL` in `.env` (see `.env.example`). The secret key bypasses
row-level security, so keep it server-side only.

`GET /health/supabase` checks Supabase Auth, the secret key and the published
signing keys. It returns 200 when all three pass and 503 otherwise, without
revealing details to the caller.

## Test

```bash
go test ./...
```

## Render

- Root directory: `backend`
- Build command: `go build -o server ./cmd/server`
- Start command: `./server`
- Health check path: `/health`
