# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Quick Start Commands

```bash
make dev              # Run backend + frontend concurrently (port 8080 + 5173)
make dev-backend      # Go API server only (port 8080)
make dev-frontend     # Vite dev server only (port 5173)
make test             # Run all Go tests
make test-v            # Run tests with verbose output
make sqlc              # Regenerate sqlc query code after modifying SQL
make build              # Production build (frontend compiled into binary)
make clean              # Remove build artifacts (bin/, web/dist/)
go run ./cmd/hashpw 'password'   # Generate a bcrypt hash for AUTH_PASSWORD_HASH
```

## Architecture Overview

A personal, single-user recurring-payments tracker: Go REST API backend + React TypeScript frontend, behind a login. Two domains: `auth` (session-based login) and `payment` (recurring payment definitions + per-period paid/unpaid history).

### Technology Stack
- **Backend**: Go 1.25+ with chi HTTP router
- **Database**: SQLite (modernc/sqlite, CGO-free) with sqlc for type-safe queries
- **Frontend**: React 18 + TypeScript with Vite
- **Auth**: bcrypt password check + opaque server-side session tokens (httpOnly cookie), single user configured via env vars — no signup flow, no users table

### Key Design Decisions

**Handler Package Placement**
- HTTP handlers live in `internal/api/` (not in domain packages like `internal/payment/`)
- Keep handlers as thin wrappers around the service layer

**Code Generation**
- sqlc is the source of truth for database queries
- **Never edit** `internal/repository/sqlite/*.sql.go` files directly
- Modify SQL in `internal/repository/sqlite/queries/` or `schema.sql`, then run `make sqlc`

**Single-user auth, no users table**
- Credentials (`AUTH_USERNAME`, `AUTH_PASSWORD_HASH`) come from env vars / Fly secrets, not the database — there's exactly one user
- Sessions are server-side (`sessions` table, sha256 hash of the token as the key) with a 30-day TTL, not stateless JWTs — enables instant logout/revocation
- `internal/api.RequireAuth` middleware guards all `/api/*` routes except `POST /api/auth/login` and `GET /health`

**Payment status is separate from the payment definition**
- `payments` holds the recurring definition (name, amount, category, frequency, anchor date)
- `payment_logs` holds per-period paid/unpaid status, keyed by `(payment_id, period_key)` — a missing row means "unpaid"; rows are only created once a period is explicitly marked
- All due-date/period math lives in `internal/payment/frequency.go` as pure functions (`CurrentOccurrence`, `NextOccurrence`, `PeriodKey`, `Occurrences`, `LastOccurrences`) — reuse these rather than reimplementing date arithmetic elsewhere

### Dependency Injection Flow
```
cmd/server/main.go
  ├─ config.Load()
  ├─ repository.Open() → *sql.DB
  ├─ repository.Migrate()
  ├─ sqlitedb.NewSessionRepository(db) → auth.NewService(...) → api.NewAuthHandler(...)
  ├─ sqlitedb.NewPaymentRepository(db) → payment.NewService(...) → api.NewPaymentHandler(...)
  └─ server.NewRouter(authHandler, authSvc, paymentHandler) + server.Start()
```

## Project Structure

```
cmd/
  server/main.go                     # Entry point, wires all dependencies
  hashpw/main.go                     # CLI: bcrypt-hash a password for AUTH_PASSWORD_HASH

internal/
  api/                                # HTTP handlers (thin layer)
    auth_handler.go                  # Login/logout/me
    auth_middleware.go                # RequireAuth chi middleware
    payment_handler.go                # Payment CRUD + mark paid/unpaid + history
    response.go                       # writeJSON/writeError helpers

  auth/                               # Single-user login + session service
    service.go                       # Login, Logout, ValidateSession

  payment/                            # Payment domain
    payment.go                       # Payment, PaymentLog, Frequency types
    frequency.go                     # Pure due-date/period math
    service.go                       # PaymentService (validation, MarkPaid/Unpaid, History)

  config/                            # Environment-based config
    config.go                        # Loads PORT, DATABASE_PATH, ENV, AUTH_USERNAME, AUTH_PASSWORD_HASH

  repository/                        # Repository abstractions
    payment_repository.go            # PaymentRepository interface
    session_repository.go            # SessionRepository interface
    db.go                            # Open(path), Migrate(db)
    sqlite/
      schema.sql                     # Source of truth for DDL
      queries/                       # payments.sql, payment_logs.sql, sessions.sql
      payment_repository.go          # SQLite implementation
      session_repository.go          # SQLite implementation
      *.sql.go                       # sqlc-generated (DO NOT EDIT)

  server/                            # HTTP server wiring
    router.go                        # chi router, route definitions, RequireAuth grouping
    server.go                        # http.Server, graceful shutdown

web/
  src/
    api/
      client.ts                      # Base HTTP client (dispatches unauthorized event on 401)
      auth.ts                        # login/logout/me
      payments.ts                    # Payment API methods
    types/
      payment.ts                     # TypeScript Payment/PaymentLog types
    context/
      AuthContext.tsx                # Session state, useAuth() hook
    pages/
      LoginPage.tsx
      PaymentsPage.tsx                # List + create + mark paid/unpaid
      PaymentDetailPage.tsx           # Edit + delete + full history
    components/
      layout/                        # Nav, layout wrapper
      auth/ProtectedRoute.tsx         # Redirects to /login when unauthenticated
      payments/PaymentForm.tsx        # Shared create/edit form
    hooks/
      usePayments.ts                 # Fetch + manage payment list
      usePaymentHistory.ts           # Fetch a single payment's period history
```

## Database

**Schema** is defined in `internal/repository/sqlite/schema.sql`. Migrations run automatically on startup.

**Tables**:
- `payments(id, name, amount_cents, amount_type, category, frequency, anchor_date, notes, active, created_at, updated_at)` — `amount_type` is `recurring` (fixed amount), `statement` (a "last statement balance" the user updates over time), or `none` (scheduled only, no amount; `amount_cents` forced to 0)
- `payment_logs(id, payment_id, period_key, due_date, status, amount_paid_cents, paid_at, created_at, updated_at)` — unique on `(payment_id, period_key)`
- `sessions(id, created_at, expires_at)` — `id` is the sha256 hash of the session token, never the raw token

**Modifying Queries**:
1. Edit SQL in `internal/repository/sqlite/queries/` (`.sql` files)
2. Run `make sqlc` to regenerate `*.sql.go` files
3. Update the corresponding `internal/repository/sqlite/*_repository.go` if method signatures changed

## API Routes

All routes are under `/api`. Everything except `POST /auth/login` requires a valid `calendario_session` cookie.

**Auth**
- `POST /auth/login` — `{ username, password }`, sets session cookie
- `POST /auth/logout`
- `GET /auth/me` — current username or 401

**Payments**
- `GET /payments` — list with computed current/next period status
- `POST /payments` — create
- `GET /payments/:id` — get
- `PUT /payments/:id` — update
- `DELETE /payments/:id` — delete
- `GET /payments/:id/logs?periods=12` — history, most recent first
- `POST /payments/:id/logs/:periodKey/paid` — `{ amount_paid_cents? }`
- `POST /payments/:id/logs/:periodKey/unpaid`

**Health**
- `GET /health` → `200 "ok"` (outside `/api`, unauthenticated)

## Testing

Tests follow Go conventions with `*_test.go` files alongside source code.

**Test Patterns**:
- Service-layer tests use a fake in-memory `Repository` implementation (see `internal/payment/service_test.go`, `internal/auth/service_test.go`) — no real database needed for business-logic tests.
- `internal/payment/frequency_test.go` is table-driven, pure-function tests for due-date math (month-end clamping, leap years, year-boundary crossings).
- `internal/api/auth_middleware_test.go` uses `httptest` to check the `RequireAuth` middleware directly.
- Use standard library `testing` package (no external frameworks)

**Run Tests**:
```bash
make test           # All tests
make test-v         # Verbose
go test ./...       # Manual invocation
go test -run TestMarkPaid_ThenListReflectsPaid ./internal/payment
```

## Adding a New Resource

See "Adding a New Resource" in README.md for the full walkthrough — the short version: mirror `internal/payment/` (types + service), `internal/api/payment_handler.go`, `internal/repository/payment_repository.go` + `internal/repository/sqlite/payment_repository.go`, and the corresponding SQL/schema, then wire the new repo → service → handler into `cmd/server/main.go` and add routes in `internal/server/router.go` (inside the `RequireAuth` group if it should be login-protected).

## Frontend Patterns

**API Client**:
- Typed wrappers in `src/api/` (`auth.ts`, `payments.ts`)
- Base client in `src/api/client.ts` handles `Content-Type`, error handling, and dispatches a `calendario:unauthorized` window event on any 401 so `AuthContext` can clear the session
- All requests go to `/api/*` (Vite dev proxies to Go backend)

**Auth**:
- `AuthContext`/`useAuth()` hydrates session state from `GET /api/auth/me` on mount
- `ProtectedRoute` wraps authenticated pages, redirecting to `/login` when there's no session

**Hooks**:
- Data fetching: `usePayments` — list/create/delete/mark-paid/mark-unpaid against the API, holds loading/error state
- `usePaymentHistory` — fetches a single payment's period history

**Component Organization**:
- Page components in `src/pages/` correspond to route paths
- Reusable components in `src/components/` with CSS modules
- Props pass data down, events bubble up

## Configuration

Environment variables (defaults provided for development, except the password hash):
```
PORT=8080                       # HTTP listen port
DATABASE_PATH=calendario.db     # SQLite file
ENV=development                 # development or production
AUTH_USERNAME=admin              # Login username
AUTH_PASSWORD_HASH=              # bcrypt hash — required, no default. Generate via `go run ./cmd/hashpw 'password'`
```

`config.Load()` loads a `.env` file (KEY=VALUE per line, `internal/config/dotenv.go`) from the working directory before reading env vars, but never overrides a var that's already set — so `.env` is dev-only convenience and has no effect once real env vars/secrets are present (e.g. in production). See `.env.example` at the repo root.

## Development Tips

**Vite proxy issue**: The Vite dev server proxies `/api/*` to `http://localhost:8080`. Make sure the Go backend is running (`make dev-backend`).

**CORS**: Development CORS allows `localhost:5173` and `localhost:8080`, with `AllowCredentials: true` so the session cookie is sent. For other origins, update `internal/server/router.go`.

**Local login**: `cp .env.example .env`, set `AUTH_USERNAME`, and set `AUTH_PASSWORD_HASH` to the output of `go run ./cmd/hashpw 'devpassword'`, then run `make dev-backend` — no shell exports needed. Without a hash set, login always fails (the server logs a startup warning).

**sqlc installation**: Required only when modifying SQL queries. Install via:
```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

**IDE Setup**: The `.idea/` directory is gitignored. IntelliJ projects rebuild on open.

## Related Documentation

- README.md — Project overview, getting started, detailed API reference, deployment
