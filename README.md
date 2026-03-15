# folderstructure-go

Production-ready Gin backend with Clean Architecture, PostgreSQL + MongoDB support, SQLC, Swagger, and versioned migrations.

## Migration Setup (Production Grade)

This project uses **versioned SQL migrations** for PostgreSQL and does **not** rely on application startup for schema creation.

### Why this is production-grade

- Versioned, immutable migration files (`.up.sql` / `.down.sql`)
- Explicit migration execution step (local/CI/CD/release job)
- Rollback support with one-step or full down
- Dirty-state recovery command (`force`)
- Docker migration job for containerized deployments

---

## Migration Directory

- `internal/database/postgres/migrations`

Naming pattern:

- `000001_create_users_table.up.sql`
- `000001_create_users_table.down.sql`

---

## Commands

### Apply latest migrations

```bash
make migrate-up
```

### Roll back one migration

```bash
make migrate-down
```

### Roll back all migrations

```bash
make migrate-down-all
```

### Check migration version

```bash
make migrate-version
```

### Recover from dirty migration state

```bash
make migrate-force VERSION=1
```

### Create new migration files

```bash
make migrate-create NAME=add_user_status_column
```

This creates:

- `internal/database/postgres/migrations/<timestamp>_add_user_status_column.up.sql`
- `internal/database/postgres/migrations/<timestamp>_add_user_status_column.down.sql`

---

## How migrations run

Migrations are executed by `cmd/migrate/main.go`:

- Loads `.env` (or `.env.example` fallback)
- Requires `DB_DRIVER=postgres`
- Uses `POSTGRES_DSN`
- Executes selected command (`up`, `down`, `down-all`, `version`, `force`)

Run directly if needed:

```bash
go run ./cmd/migrate -command up
```

---

## Docker / Compose Flow

`docker-compose.yml` includes a one-shot `migrate` service:

1. `postgres` becomes healthy
2. `migrate` applies migrations
3. `app` starts after `migrate` succeeds

Start stack:

```bash
make up
```

---

## CI/CD Recommendation

In production pipelines, run migration as a dedicated step before deploying app instances:

1. Build and test
2. Run `make migrate-up`
3. Deploy new app version

Avoid running destructive migration commands (`down-all`) in production.

---

## SQLC + Migrations

- SQLC config: `sqlc.yaml`
- SQLC source schema: `internal/database/postgres/sql/schema.sql`
- SQLC queries: `internal/database/postgres/sql/users.sql`

After schema/query changes for SQLC, regenerate:

```bash
make sqlc
```

If migration changes schema, keep SQLC schema in sync before regeneration.

---

## Release Script

`scripts/release.sh` enforces the correct deployment order:

**build → test → migrate → deploy**

Migration failure deliberately aborts the release — the app is never deployed with broken schema.

### Usage

```bash
# Full release (default)
make release

# Skip unit tests (use with caution in emergencies)
make release-skip-tests

# Run only migrations, no build or deploy
make release-migrate-only

# Or call directly with flags
./scripts/release.sh
./scripts/release.sh --skip-tests
./scripts/release.sh --migrate-only
```

### What each step does

| Step | Action | On failure |
|------|--------|------------|
| 1. Build | `go build -o bin/server ./cmd/server` | Abort immediately |
| 2. Test | `go test ./...` | Abort immediately |
| 3. Migrate | `go run ./cmd/migrate -command up` | Abort — app is NOT deployed |
| 4. Deploy | `docker compose up -d --no-deps --build app` | Reported, non-blocking |

### Production tips

- Run `make release-migrate-only` first against a staging DB to verify migrations before production.
- In CI/CD, use `make release-skip-tests` if tests already ran in an earlier pipeline step.
- Never run `make migrate-down-all` against a production database.
