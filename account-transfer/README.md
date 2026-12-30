# account-transfer

> **Deployable Microservice (skeleton with partial interfaces)** · **Wave 4 — Transfers & External Asset Owners** · Default port: `:8080 (configurable via `ADDR`)`

Owns account-to-account transfers (`m_account_transfer_*`), standing instructions & execution history (`m_account_transfer_standing_instructions*`), and external asset owners / investor securitization (`fineract-investor`, excluding `investor/accounting` which lives in `accounting`).

## Status Snapshot

| Metric | Count |
| --- | ---: |
| Total Go files | 253 |
| Go packages | 45 |
| Packages that build | 22 of 45 |
| SQL files (migrations + sqlc queries) | 3 (2 migrations, 1 query file) |
| Test files | 3 |

## What Is Implemented

These areas build and contain working code:

- `cmd/server` — entrypoint. Loads config, opens the DB, runs migrations, starts the HTTP server with graceful shutdown.
- `internal/config` — env loading. Requires `DATABASE_URL`; `IDENTITY_ACCESS_JWT_SECRET` must be at least 32 bytes; `ADDR` defaults to `:8080`.
- `internal/httpapi` — HTTP routes for account transfers, standing instructions, and external asset owner / investor transfers. Auth comes from `fineract-common` security.
- `internal/store/postgres` — pgx pool, embedded migrations, manual migration runner, sqlc-generated query code.
- `internal/transfersvc` — transfer service (create, list, get, undo, idempotency), investor transfer service (list, get by external id, initiate sale, transition), standing instruction service (list, create, get, update status, delete, history), HTTP saga executor for cross-service legs.
- `internal/portfolio/account/...` — many subpackages build: constants, API resource files, commands, data, domain, exceptions, handlers, jobs, mapper, service, starter, validation.

These areas do not build yet (mostly stubs awaiting dependencies):

- `internal/investor/*` except `internal/investor/data/request` and `internal/investor/service/search/domain`.
- `internal/portfolio` (top level), `internal/portfolio/transfer/...` (except `internal/portfolio/transfer/api`).

## Known Issues

The module does not build as a whole. `go build ./...` and `go vet ./...` fail on most packages. The issues are:

- Imports use the workspace module paths under `github.com/jbkolaka/fineract-go/...`. Several ported packages are still incomplete stubs, and some cross-service imports target `internal` packages owned by other modules, which Go's internal-package rules reject.
- `db/migrations/` exists but is empty (only `.gitkeep`). The real migrations live in `internal/store/postgres/migrations/`.

## Database

- Migrations: `internal/store/postgres/migrations/001_init.sql` and `002_investor_external_asset_owner.sql`.
- The store embeds the migrations and applies them in order, tracking applied files in a `schema_migrations` table.
- sqlc queries: `db/queries/transfers_investor.sql`.
- sqlc config: `sqlc.yaml`.
- Generated code: `internal/store/postgres/transfers_investor.sql.go`, `db.go`, `models.go`.
- Regenerating the sqlc output with the current `sqlc.yaml` produces the same files as the checked-in ones.

## Configuration (Environment Variables)

| Variable | Required | Description |
| --- | --- | --- |
| `DATABASE_URL` | yes | PostgreSQL connection string. |
| `IDENTITY_ACCESS_JWT_SECRET` | yes (min 32 bytes) | Shared HS256 secret for bearer token verification. |
| `ADDR` | no | Listen address (default `:8080`). |
| `SAVINGS_SERVICE_URL` | no | Used to build the HTTP saga executor for cross-service legs. |
| `LOAN_SERVICE_URL` | no | Used to build the HTTP saga executor for cross-service legs. |

## Tests

- `internal/transfersvc` has unit tests. They pass.
- `internal/httpapi` has an integration test. It skips unless `TEST_DATABASE_URL` is set.
- No tests exist for `internal/config`, the store, or the stub logic.

## Build & Verification Commands

```sh
sqlc generate
go vet ./...
go build ./...
go test ./...
```

Note: today these commands only work for the packages that build. The rest fail on the issues listed above.
