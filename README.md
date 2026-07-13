# calendario

A personal dashboard for tracking recurring payments — credit cards, car payments, student loans, subscriptions, and anything else that bills you on a schedule. Single-user login, SQLite persistence, and deploys to Fly.io so you can check it from any device.

## Stack

| Layer | Technology |
|---|---|
| Backend | Go, [chi](https://github.com/go-chi/chi) router |
| Database | SQLite via [modernc/sqlite](https://pkg.go.dev/modernc.org/sqlite) (CGO-free) |
| DB queries | [sqlc](https://sqlc.dev) — type-safe Go generated from SQL |
| Frontend | React 18 + TypeScript, Vite |
| Deploy | Docker + [Fly.io](https://fly.io) |

---

## Prerequisites

- **Go** 1.25+
- **Node.js** 18+ with npm
- **sqlc** (only needed when changing SQL queries): `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`

---

## Getting Started

```bash
# 1. Clone and enter the repo
git clone <repo-url>
cd calendario

# 2. Install frontend dependencies
cd web && npm install && cd ..

# 3. Run everything
make dev
```

`make dev` starts both servers concurrently:

| Server | URL |
|---|---|
| Go API | http://localhost:8080 |
| Vite (React) | http://localhost:5173 |

The Vite dev server proxies `/api/*` to the Go server, so the frontend just calls `/api/...` without any CORS configuration needed in development.

---

## Project Structure

```
calendario/
├── cmd/
│   ├── server/main.go          # Entry point — wires all dependencies
│   └── hashpw/main.go          # CLI to bcrypt-hash a password for AUTH_PASSWORD_HASH
│
├── internal/
│   ├── api/                    # HTTP handlers (auth_handler.go, auth_middleware.go, payment_handler.go)
│   ├── auth/                   # Single-user login + session service
│   ├── config/                 # Env-based config (PORT, DATABASE_PATH, ENV, AUTH_*)
│   ├── payment/                # Payment domain: types + frequency math + Service
│   ├── repository/
│   │   ├── db.go               # Open DB + run schema migrations
│   │   ├── payment_repository.go   # PaymentRepository interface
│   │   ├── session_repository.go   # SessionRepository interface
│   │   └── sqlite/
│   │       ├── schema.sql      # Source-of-truth DDL (edit this, then run sqlc)
│   │       ├── queries/        # SQL input for sqlc
│   │       ├── payment_repository.go   # SQLite implementation
│   │       ├── session_repository.go   # SQLite implementation
│   │       └── *.sql.go        # sqlc-generated (do not edit)
│   └── server/
│       ├── router.go           # chi router + all route definitions
│       └── server.go           # http.Server + graceful shutdown
│
├── web/                        # React + TypeScript frontend
│   └── src/
│       ├── api/                # Typed API wrappers (client.ts, auth.ts, payments.ts)
│       ├── types/               # Shared TypeScript types (payment.ts)
│       ├── context/              # AuthContext (session state)
│       ├── pages/               # LoginPage, PaymentsPage, PaymentDetailPage
│       ├── components/          # UI components (layout/, auth/, payments/)
│       └── hooks/                # usePayments, usePaymentHistory
│
├── sqlc.yaml                   # sqlc configuration
├── Makefile
├── Dockerfile
├── fly.toml
└── go.mod
```

---

## Make Targets

```bash
make dev             # Run backend + frontend concurrently
make dev-backend     # Go API server only (port 8080)
make dev-frontend    # Vite dev server only (port 5173)
make build           # Production build (frontend → binary with embed.FS)
make test            # go test ./...
make test-v          # go test -v ./...
make sqlc            # Regenerate DB query code from SQL
make clean           # Remove bin/ and web/dist/
make help            # List all targets
```

---

## Configuration

The server reads configuration from environment variables. All have sensible defaults for local development.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP listen port |
| `DATABASE_PATH` | `calendario.db` | SQLite file path |
| `ENV` | `development` | `development` or `production` |
| `AUTH_USERNAME` | `admin` | The single login username |
| `AUTH_PASSWORD_HASH` | *(none)* | bcrypt hash of the login password — required, login always fails if unset. Generate with `go run ./cmd/hashpw 'your-password'` |

There is no signup flow — this app has exactly one user, configured entirely through these two variables.

### Local setup with `.env`

For local development, copy `.env.example` to `.env`, generate a password hash, and paste it in:

```bash
cp .env.example .env
go run ./cmd/hashpw 'your-password'   # copy the printed hash into .env as AUTH_PASSWORD_HASH
```

Then edit `.env` to set `AUTH_USERNAME` and paste the hash. `.env` is gitignored and loaded automatically by `config.Load()` on startup — no shell exports needed. Real environment variables (shell exports, Fly secrets) always take precedence over `.env`, so this has no effect in production.

---

## API Reference

All endpoints are under `/api`. Every route except `POST /api/auth/login` and `GET /health` requires a valid session cookie.

### Auth

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/auth/login` | Log in `{ username, password }` — sets an httpOnly session cookie |
| `POST` | `/api/auth/logout` | Clear the current session |
| `GET` | `/api/auth/me` | Return the logged-in username, or `401` |

### Payments

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/payments` | List all payments with computed current/next period status |
| `POST` | `/api/payments` | Create a payment `{ name, amount_cents, category, frequency, anchor_date, notes }` |
| `GET` | `/api/payments/:id` | Get a single payment |
| `PUT` | `/api/payments/:id` | Update a payment |
| `DELETE` | `/api/payments/:id` | Delete a payment |
| `GET` | `/api/payments/:id/logs?periods=12` | Payment history (most recent first) |
| `POST` | `/api/payments/:id/logs/:periodKey/paid` | Mark a period paid `{ amount_paid_cents? }` |
| `POST` | `/api/payments/:id/logs/:periodKey/unpaid` | Mark a period unpaid |

`frequency` is one of `weekly`, `biweekly`, `monthly`, `quarterly`, `annual`. `periodKey` must be a real occurrence of that payment's frequency (e.g. `2026-07` for monthly, `2026-Q3` for quarterly, `2026-07-04` for weekly/biweekly) — arbitrary strings are rejected.

### Health

```
GET /health  →  200 "ok"
```

---

## Database

The schema is defined in `internal/repository/sqlite/schema.sql`. The application applies it automatically on startup — there is no separate migration step during development.

```sql
payments (id, name, amount_cents, category, frequency, anchor_date, notes, active, created_at, updated_at)
payment_logs (id, payment_id, period_key, due_date, status, amount_paid_cents, paid_at, created_at, updated_at)
sessions (id, created_at, expires_at)
```

`payments` holds the recurring definition; `payment_logs` holds per-period paid/unpaid status, keyed by `(payment_id, period_key)`. A missing log row means "unpaid" — rows are only created once you mark a period.

---

## Adding a New Resource

The `payment` resource demonstrates the pattern: `internal/{resource}/` (types + service) → `internal/api/{resource}_handler.go` → `internal/repository/{resource}_repository.go` (interface) → `internal/repository/sqlite/{resource}_repository.go` (implementation) → wired in `cmd/server/main.go` and `internal/server/router.go`.

To add a new resource:

1. Add `internal/<resource>/<resource>.go` (struct) and `service.go` (Repository interface + Service with validation) — mirror `internal/payment/`.
2. Add `internal/api/<resource>_handler.go` — mirror `internal/api/payment_handler.go`.
3. Add a table to `internal/repository/sqlite/schema.sql` and queries to `internal/repository/sqlite/queries/<resource>.sql`, then run `make sqlc`.
4. Add `internal/repository/<resource>_repository.go` (interface) and implement it in `internal/repository/sqlite/<resource>_repository.go` — mirror the `payment` equivalents.
5. Wire it up in `cmd/server/main.go` (repo → service → handler) and add routes in `internal/server/router.go` — inside the `RequireAuth` group if it should be login-protected.
6. On the frontend, add `web/src/types/<resource>.ts`, `web/src/api/<resource>.ts`, `web/src/hooks/use<Resource>.ts`, and a page under `web/src/pages/`, then add a route in `web/src/App.tsx`.

---

## Modifying Database Queries

Queries are generated by sqlc — **do not edit `*.sql.go` files directly**.

1. Edit SQL in `internal/repository/sqlite/queries/` (or `schema.sql` for schema changes)
2. Run `make sqlc` to regenerate
3. Update the corresponding `internal/repository/sqlite/<resource>_repository.go` if method signatures changed

---

## Deployment (Fly.io)

The app runs on Fly.io as a single shared-CPU VM (`shared-cpu-1x`, 256MB RAM) with a persistent 1GB volume for SQLite. Configuration lives in `fly.toml`, where the Fly app name is set to `calendario-gojo` (the plain `calendario` name was already taken on Fly). Commands that target the app by name — e.g. `make deploy` (`fly deploy --app calendario-gojo`) — use that name; commands run from the repo root pick it up automatically from `fly.toml`.

### Prerequisites

```bash
# Install flyctl
brew install flyctl

# Authenticate
fly auth login
```

### First-time setup

```bash
fly launch --no-deploy   # provisions the app + volume matching fly.toml (skip if already run)

# Set your login credentials (not in fly.toml — these are secrets)
fly secrets set AUTH_USERNAME=<your-username>
fly secrets set AUTH_PASSWORD_HASH="$(go run ./cmd/hashpw '<your-password>')"

fly deploy                # builds and deploys
```

Deploys after that happen automatically on every push to `main` via `.github/workflows/fly-deploy.yml`, once the `FLY_API_TOKEN` repo secret is set (see [TEMPLATE.md](./TEMPLATE.md)).

### Deploy a specific branch

Fly deploys whatever is in your **current working directory** — it does not care about git branches.

```bash
git checkout <branch-name>
fly deploy
```

There is only one live deployment at a time; each `fly deploy` replaces it.

### Rollback to a previous release

```bash
fly releases                      # list past releases with version numbers
fly deploy --image <image-ref>    # re-deploy a specific release image
```

### Check status and logs

```bash
fly status                  # machine health, current image
fly logs                    # tail live logs
```

### SSH into the running VM

```bash
fly ssh console
```

Useful for inspecting the SQLite file directly:

```bash
# Inside the VM
sqlite3 /data/calendario.db
.tables
SELECT * FROM payments;
```

### Volume and data notes

- The volume persists across deploys — your data survives redeployments.
- `min_machines_running = 0` means Fly scales the VM to zero when idle. The first request after sleep has a cold-start delay (~1–2s). Acceptable for personal/low-traffic use.
- If you ever delete the app, the volume is deleted too. Back up your data first:

```bash
fly ssh console -C "sqlite3 /data/calendario.db .dump" > backup.sql
```

### Environment variables

Non-sensitive config is managed in `fly.toml` under `[env]`:

| Variable | Value in production |
|---|---|
| `PORT` | `8080` |
| `DATABASE_PATH` | `/data/calendario.db` |
| `ENV` | `production` |

`AUTH_USERNAME` and `AUTH_PASSWORD_HASH` are login credentials, so they're set as Fly secrets instead (see First-time setup above), not in `fly.toml`:

```bash
fly secrets set AUTH_USERNAME=<your-username>
fly secrets set AUTH_PASSWORD_HASH="$(go run ./cmd/hashpw '<new-password>')"
```
