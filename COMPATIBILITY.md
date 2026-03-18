# db9 Golang ORM Compatibility Matrix

Date: 2026-03-18

## Summary

| Stack | Status | Evidence | Main risk |
|---|---|---|---|
| `pgx` | `GREEN` | db9 documents `pgx` directly; protocol code has explicit `pgx/GORM` unknown-type handling; `pgx_smoke/` is included here. | advanced PostgreSQL edge semantics outside ordinary CRUD/tx |
| `database/sql` / `sqlc`-style | `GREEN` | `stdlib_smoke/` is included here; `sqlc` generally compiles to this kind of query path rather than heavy catalog introspection. | advanced PostgreSQL edge semantics outside ordinary CRUD/tx |
| `GORM` | `YELLOW-GREEN` | first-party `gorm_smoke/` exists and is carried into this repo; it covers `AutoMigrate`, CRUD, savepoints, arrays, windows, and vectors. | catalog completeness/performance on migration/introspection-heavy paths |
| `Bun` | `YELLOW-RED` | no first-party Bun smoke or dedicated compatibility coverage found | schema diff / migrate / introspection likely to hit current catalog gaps |
| `Ent` | `RED-YELLOW` | no first-party Ent smoke or dedicated compatibility coverage found | schema generation / migration / introspection is the highest-risk Go path today |

## Highest-Signal Open Gaps

1. Catalog introspection completeness
   - `db9-server#1845`
   - `db9-server#1665`
2. Catalog introspection performance for GORM-style `AutoMigrate`
   - documented in `DIFY_COMPATIBILITY.md`
3. Identity / SERIAL parity
   - `db9-server#1654`
   - `db9-server#1719`
   - `db9-server#1698`
4. Transaction/session edge parity
   - `db9-server#1520`
   - `db9-server#1521`
   - `db9-server#1519`

## Practical Recommendation

- Safest Go path today: `pgx` / `database/sql` / `sqlc`
- Usable but not risk-free: `GORM`
- Do not claim green yet: `Bun`, `Ent`

