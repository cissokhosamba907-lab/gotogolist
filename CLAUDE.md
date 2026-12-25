# CLAUDE.md

Go 1.26+ REST Todo API (`module example.com`) using stdlib `net/http` (Go 1.22+ method routing), pgx/v5 pgxpool, bcrypt, JWT HS256, godotenv.

## Commands (run from repo root)

- Migrate: `go run ./cmd/migrate` — must run before the API on a fresh DB; applies `internal/database/migrations/*.sql` in sorted order inside transactions, tracked in `schema_migrations`.
- Run API: `go run ./cmd/api` (also works from `cmd/api` as `go run .`).
- Promote admin: `go run ./cmd/promote -email=user@example.com` (user must already exist; requires migration 0002).
- Verify: `go vet ./...` then `go build ./...` then `go test ./...` (unit tests cover config loading, JWT/auth middleware, refresh helpers/cookies, JSON responses, UUIDs and rendered pages/static assets; API handlers need a DB and are checked via e2e).
- E2E requires PostgreSQL running and reachable via `DATABASE_URL` in `.env`.

## Layout / wiring

- `cmd/api/main.go`: loads config, calls `database.Connect`, passes pool to `server.New(pool, cfg.JWTSecret)`, builds `http.Server`.
- `cmd/migrate/main.go`: same config/Connect, then `database.Migrate`.
- `internal/config`: `config.Load()` requires `DATABASE_URL` and `JWT_SECRET`; `PORT` defaults to `8080`. It searches cwd and up to 4 parent dirs for `.env`, and existing env vars take precedence over `.env` (godotenv doesn't override).
- `internal/database`: `Connect` only creates/pings the pool (no auto-migration); schema lives only in `migrations/` (embedded via `//go:embed`). Add new migrations as `000N_name.sql`; never edit applied ones.
- `internal/server`: all handlers/middleware in package `server`; `Server.Handler()` is the only exported router. `auth.go` sets user ID in request context; every todo query must include `WHERE user_id = $n` for isolation.
- Roles: `users.role` is `user` (default) or `admin` (migration `0002`). `signup` always inserts `user` and ignores client role. `requireAdmin` re-reads the role from the DB on every request, so JWT tokens need no role claim and role changes apply immediately.
- `internal/server/admin.go`: admin API (`/admin/users`, `/admin/users/{id}/role`, `/admin/users/{id}`, `/admin/todos`, `/admin/todos/{id}`). Guards: no self-demotion, no self-deletion; user deletion cascades todos.
- `internal/server/refresh.go`: access JWT TTL = 15 min (`createToken`), refresh tokens are opaque 32-byte random strings stored SHA-256-hashed in `refresh_tokens` (migration `0003`, cascade on user delete) and delivered as `HttpOnly` cookie `refresh_token` with `Path=/auth`. `POST /auth/refresh` rotates (consumes old row, issues new) and returns a new access token; `POST /auth/logout` revokes the cookie's token. Never expose the raw refresh token in JSON.
- `internal/server/web.go` embeds `templates/*.html` (html/template) and `static/*` (served at `/static/`); `GET /{$}` is the user UI, `GET /admin` the admin UI. Both call the JSON API via `fetch` (with `credentials: "same-origin"`), store only the access token/role in `localStorage`, and retry once via `/auth/refresh` on 401. `/admin` is only a shell, access is enforced by the admin API.
- `internal/model`: `User`, `Todo` JSON structs.

## Gotchas

- Server startup does NOT apply migrations; forgetting `go run ./cmd/migrate` causes relation/table errors on first request.
- `.env` contains real local credentials (Postgres `postgres:123456789`, db `golang`) — do not commit or log secrets; keep `.env.example` in sync for new vars.
- `example.com.exe` is a prebuilt stale artifact, not the entrypoint.
