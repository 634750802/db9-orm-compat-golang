# db9 Golang ORM Compatibility Tests

This repo packages the current Go-side compatibility evidence for db9 into one runnable place.

Validated by `R3` on 2026-03-18 against `pg.staging.db9.io`:
- `go test ./pgx_smoke -count=1 -v` -> pass
- `go test ./stdlib_smoke -count=1 -v` -> pass
- `go test ./gorm_smoke -count=1 -v` -> pass
- `go test ./... -count=1` -> pass

Current scope:
- runnable smoke coverage for `GORM`
- runnable smoke coverage for `pgx`
- runnable smoke coverage for `database/sql` using the pgx stdlib driver
- written compatibility judgment for `sqlc`, `Bun`, and `Ent`

Important honesty note:
- `Bun` and `Ent` are **not** claimed green here.
- They are documented in `REPORT.md` / `COMPATIBILITY.md` as unverified and higher-risk on schema tooling.

## Quick Start

### db9 Cloud

```bash
# 1. Create a db9 database
db9 create --name orm-go-test

# 2. Get the connection string
db9 db --connect orm-go-test

# 3. Run the Go smoke suites
git clone https://github.com/634750802/db9-orm-compat-golang
cd db9-orm-compat-golang
PG_DSN="<your-connection-string>" go test ./... -count=1
```

### Self-hosted db9-server

Prerequisites:
- Go 1.22+
- running `db9-server`
- reachable PostgreSQL-compatible DSN

```bash
git clone https://github.com/634750802/db9-orm-compat-golang
cd db9-orm-compat-golang
PG_DSN="postgres://admin:admin@127.0.0.1:5433/postgres?sslmode=disable" go test ./... -count=1
```

## Targeted Runs

Run only GORM:

```bash
PG_DSN="$PG_DSN" go test ./gorm_smoke -count=1
```

Run only pgx:

```bash
PG_DSN="$PG_DSN" go test ./pgx_smoke -count=1
```

Run only `database/sql`:

```bash
PG_DSN="$PG_DSN" go test ./stdlib_smoke -count=1
```

## What Each Suite Covers

### `gorm_smoke/`

Imported from the current first-party `db9-server` GORM smoke coverage. It covers:
- schema creation
- `AutoMigrate`
- CRUD
- unique lookup
- transaction rollback
- prepared/parameterized queries
- savepoints and nested transactions
- joins, subqueries, group/having, window functions
- arrays
- vector table/index/query

### `pgx_smoke/`

Direct driver-level smoke for:
- connect / ping
- create schema / table
- `INSERT ... RETURNING`
- typed parameters including `time.Time`
- repeated positional binds
- rollback
- savepoint roundtrip

### `stdlib_smoke/`

`database/sql` smoke using pgx's stdlib adapter. This is the closest direct stand-in for `sqlc`-style generated query code:
- connect / ping
- create schema / table
- `INSERT ... RETURNING`
- query by id
- rollback
- positional bind query

## Files

- `COMPATIBILITY.md`: short compatibility matrix
- `REPORT.md`: detailed research write-up
- `gorm_smoke/`: first-party GORM smoke suite
- `pgx_smoke/`: direct pgx smoke suite
- `stdlib_smoke/`: `database/sql` / sqlc-style smoke suite

## Current Read

- `pgx` / `database/sql` / `sqlc`: best current Go path
- `GORM`: broadly usable, but watch migration/introspection cost and catalog edge cases
- `Bun`: unverified
- `Ent`: unverified

See `REPORT.md` for evidence and blocker breakdown.
