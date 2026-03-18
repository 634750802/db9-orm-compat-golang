# R3 Round 1: Go ORM Compatibility With db9

Date: 2026-03-18

## Validation

R3 ran this repo locally on 2026-03-18 against a fresh staging db9 database on `pg.staging.db9.io`.

Observed results:
- `go test ./pgx_smoke -count=1 -v` -> pass
- `go test ./stdlib_smoke -count=1 -v` -> pass
- `go test ./gorm_smoke -count=1 -v` -> pass
- `go test ./... -count=1` -> pass

## Scope

This repo turns the current Go-side compatibility research into a runnable artifact.

What is directly runnable here:
- `gorm_smoke/`
- `pgx_smoke/`
- `stdlib_smoke/`

What is still report-only:
- `Bun`
- `Ent`

That split is intentional. I did not find first-party Bun/Ent coverage in the upstream repo, so this repo does not pretend they are already validated.

## Executive Summary

- The best current Go path is `pgx` / `database/sql` / `sqlc`-style code, not introspection-heavy ORM tooling.
- `GORM` looks broadly usable today for normal application/runtime paths and a meaningful migration subset. There is real first-party smoke coverage for it, and that smoke suite exercises more than just connection and CRUD.
- The biggest remaining risk is catalog/introspection completeness and performance, not base pgwire connectivity.
- `Bun` and `Ent` should still be treated as unverified today.

## Evidence Behind The Green Paths

### Raw Go PostgreSQL access

Why this is green:
- db9 explicitly documents Go `pgx` connection usage upstream.
- db9's protocol decoder has an explicit `Type::UNKNOWN` binary path with the comment `pgx/GORM sends binary unknown`.
- Upstream compatibility notes record that a prior pgx `time.Time` / OID-705 issue was explicitly fixed.

What the local runnable repo adds:
- `pgx_smoke/` verifies connect, DDL, `INSERT ... RETURNING`, positional binds, rollback, and savepoint roundtrip.
- `stdlib_smoke/` verifies the same shape through `database/sql`, which is the closest direct stand-in for `sqlc`-generated query code.

### GORM

Why this is yellow-green instead of just yellow:
- Upstream already had a real `e2e/gorm_smoke/` suite.
- That suite covers:
  - `AutoMigrate`
  - CRUD
  - unique lookup
  - transaction rollback
  - savepoints and nested transactions
  - joins, subqueries, group/having, windows
  - arrays
  - vector table/index/query
- The upstream CI job `gorm-smoke` exists, although it is still best-effort rather than a hard gate.

What this repo does:
- copies the first-party `gorm_smoke` suite into a standalone repo so the Go path can be run directly without the full upstream repository

## The Main Remaining Risks

### 1. Catalog introspection completeness

Most important upstream issues:
- `db9-server#1845`: current client introspection still fails on missing `pg_*` relations/functions and a `pg_extension` comparison path
- `db9-server#1665`: `pg_proc` still omits polymorphic built-ins like `unnest`, `array_agg`, and `sum`

This matters more for schema tooling than for plain query execution.

### 2. Catalog introspection performance

Upstream `DIFY_COMPATIBILITY.md` documents that GORM-style `AutoMigrate` introspection queries over `information_schema` / `pg_catalog` can still be very slow on real workloads.

This means:
- the path may succeed
- but it can still be operationally expensive enough to matter

### 3. Identity / SERIAL parity

Important open issues:
- `db9-server#1654`
- `db9-server#1719`
- `db9-server#1698`

These are migration/schema-parity issues, so they matter more to ORMs than to hand-written SQL apps.

### 4. Transaction/session edge parity

Important open issues:
- `db9-server#1520`
- `db9-server#1521`
- `db9-server#1519`

These are not first-order blockers for ordinary ORM CRUD, but they still matter if applications or tests rely on PostgreSQL-accurate session semantics inside explicit transactions.

## Why Bun And Ent Stay Unverified

I do not see:
- first-party Bun smoke suites
- first-party Ent smoke suites
- dedicated Bun/Ent compatibility docs
- a direct Bun/Ent issue trail proving green status

So the honest current read is:
- runtime SQL path may be okay by inference from `pgx`
- schema diff / migrate / introspection remains unverified and higher-risk

## Practical Recommendation

If you need a Go answer today:

1. Prefer `pgx` / `database/sql` / `sqlc`.
2. Treat `GORM` as usable, but watch migration/introspection cost and catalog edge cases.
3. Do not claim `Bun` or `Ent` compatibility yet.

## Next Useful Additions

If this repo is extended later, the highest-value next steps are:

1. add a real `bun_smoke/`
2. add a real `ent_smoke/`
3. keep the current repo honest: only add suites that are actually runnable and evidenced
