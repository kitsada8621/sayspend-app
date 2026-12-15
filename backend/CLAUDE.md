# Backend (Go, Fiber v3)

## Commands

```bash
go test -run <Name> ./internal/<pkg>/...
golangci-lint run
goose -dir migrations create <name> sql
goose -dir migrations postgres "$DATABASE_URL" up
```

- Integration tests MUST use build tag `integration`.

## Stack

Go 1.26.8. MUST add modules at these versions; MUST ask before adding any other direct dependency.

| Module | Version | Use |
|---|---|---|
| `github.com/gofiber/fiber/v3` | v3.7.0 | HTTP |
| `github.com/jackc/pgx/v5` | v5.13.0 | PostgreSQL driver |
| `github.com/pressly/goose/v3` | v3.30.2 | Migrations |
| `github.com/golang-jwt/jwt/v5` | v5.4.0 | JWT |
| `golang.org/x/crypto` | v0.61.0 | Argon2id |
| `github.com/shopspring/decimal` | v1.6.0 | Money |
| `github.com/joho/godotenv` | v1.5.1 | Load env file in local dev |

## Structure (Hexagonal, minimal)

```
backend/
├── cmd/api/main.go          # Composition root: DI, wiring, migrations, seeder, server start
├── internal/
│   ├── domain/              # Business entities and rules
│   │   ├── entity/
│   │   ├── valueobject/
│   │   └── errors.go        # Domain errors
│   ├── usecase/             # Application business logic, one package per feature
│   │   ├── user/            # service.go, repository.go (interface)
│   │   └── llm/             # service.go
│   ├── handler/http/        # Fiber: routes.go, handler.go, middleware/, request/, response/ (DTOs, envelope)
│   ├── infrastructure/      # External system implementations
│   │   ├── postgres/        # <name>_repository.go
│   │   ├── llm/             # client.go (LLM provider)
│   │   ├── mail/            # smtp.go (optional at runtime)
│   │   └── config/          # config.go: โหลด config จาก env จุดเดียว แล้วส่งให้ code อื่น
│   └── platform/            # Shared technical utilities (optional)
└── migrations/              # goose SQL migrations
```

| Layer | Responsibility | MAY depend on |
|---|---|---|
| `domain` | Entities, business rules | nothing (stdlib only) |
| `usecase` | Application business logic | `domain` |
| `handler` | HTTP, Fiber, DTOs | `usecase`, `domain` |
| `infrastructure` | Database, LLM, SMTP, config | `domain`, `usecase` interfaces |
| `cmd` | Wiring, dependency injection | all layers |

- `handler` reaches the database only through `usecase`; it MAY import `domain` to map entities and errors to responses.
- Interfaces MUST be declared in the package that consumes them.
- MUST NOT create an interface without a concrete need.
- Handlers MUST be thin: bind + validate → call `usecase` service → write envelope. No business logic, no SQL.
- Routes MUST be `/api/v{version}/{resource}` (kebab-case, plural nouns).
- MUST NOT add ORMs, DI containers, generic repositories or CQRS frameworks unless an ADR requires it.

## Code Style

Code MUST read like an ordinary Go engineer wrote it: a new maintainer can follow and review it without learning project-specific patterns.

- Style is [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments); `gofmt`, `go vet` and `golangci-lint` MUST pass.
- MUST write the direct solution: plain functions and structs, early returns, explicit code over clever code.
- Add an interface, generic, layer, pattern or goroutine only when the current requirement needs it.
- MUST ask before introducing a pattern or style that the codebase or this file does not already use.
- Package names MUST be short and specific (`user.Service`); no `util` / `common` packages.
- `ctx context.Context` MUST be the first parameter down to I/O.
- Errors MUST be returned and wrapped with `%w`; no `panic` for expected failures.

## Data and Tests

- Domain entities MUST NOT be serialized directly; handlers MUST map to DTOs.
- Money MUST be a decimal type (never `float64`) / `numeric(18,2)`; time MUST be UTC `time.Time` / `timestamptz`; month boundaries use the app timezone from env.
- DB naming MUST be snake_case (plural tables); JSON MUST be camelCase.
- Config MUST be loaded once from env vars into a typed struct by `infrastructure/config` and validated at startup (fail fast).
- Logging MUST use `log/slog` (structured JSON).
- Tests MUST be colocated (`foo.go` + `foo_test.go`), table-driven where cases repeat.

## Localization (Thai / English)

- Backend MUST localize every user-facing `message` (top-level and per-field `errors[].message`) by the request's `Accept-Language` (`th` | `en`, default `th`).
- Messages MUST live in JSON locale files keyed by error `code` (and field rule); MUST NOT hardcode user-facing text in Go code.
- `th` and `en` locale files MUST have identical key sets; a test MUST fail on missing keys.
- `code` stays stable English UPPER_SNAKE_CASE; logs MUST stay in English.

## Error Handling

- MUST use one Fiber `ErrorHandler` that writes the envelope.
- Expected failures MUST be typed domain/usecase errors carrying a `Code` from the root catalog; they MUST NOT carry HTTP status codes.
- `handler` MUST match them via `errors.As` and map `Code` to the HTTP status in one place.
- MUST NOT swallow errors; recover only from known recoverable cases. A recover middleware MUST catch panics.
- Unknown errors MUST return `INTERNAL_ERROR` with a generic message; MUST NOT leak stack traces, SQL or internals.
- MUST log errors with `traceId`; 5xx at `Error`, 4xx at `Warn` or lower.

## Auth (JWT)

- Access token ≤ 15 min; refresh token MUST be rotated on use, stored hashed, revocable, sent as `HttpOnly; Secure; SameSite=Strict` cookie.
- MUST validate issuer, audience, expiry, signing method and key; clock skew ≤ 30 s.
- Routes MUST require auth by default; public routes MUST be registered explicitly.
- Passwords MUST use Argon2id; auth endpoints MUST be rate-limited with lockout.
- Admin routes MUST check the admin role server-side; admins MUST NOT read other users' financial data.
- Invitation and reset links MUST be single-use, expiring, and stored hashed.
- Every query on user data MUST filter by the authenticated user's id.

## Agent (LLM)

- Agent MUST access data only through predefined tools that call `usecase` services; MUST NOT execute LLM-generated SQL.
- Tools MUST take the user id from the authenticated context, never from LLM arguments.
- Writes MUST return a proposal for the confirmation card; MUST NOT persist until the user confirms. Deletes MUST require the second confirmation.
- LLM API keys MUST be encrypted at rest (AES-GCM) with the master key from env; MUST NOT be logged or returned in full.

## Security

- MUST use parameterized queries; MUST NOT concatenate SQL.
- MUST set strict CORS allowlist and security headers; detailed errors only in development.
- MUST log auth events and access denials.

## Performance

- MUST NOT cause N+1; select only needed columns.
- Columns in `WHERE` / `ORDER BY` / joins MUST be indexed.
- Aggregation MUST run in the database; MUST NOT load unbounded sets.
