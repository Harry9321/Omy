# 0018: Use the pure-Go SQLite driver `modernc.org/sqlite`
- **Status:** Accepted (owner's decision)
- **Date:** 2026-12-03
- **Phase:** 1

## Context
[0003](0003-metadata-sqlite.md) chose SQLite for metadata and said to pick the driver deliberately: pure Go vs cgo affects builds.

## Options considered
1. **`mattn/go-sqlite3` (cgo):** fastest, most widely used, but needs a C compiler and makes cross-compiling and CI harder.
2. **`modernc.org/sqlite` (pure Go):** no cgo, one `go build` works everywhere, somewhat slower, larger dependency.

## Decision
`modernc.org/sqlite`, used through the standard `database/sql` package (driver name `sqlite`).

## Why
Simple builds on any machine and in CI matter more than peak speed for a learning project. Because code uses `database/sql`, switching drivers later is a small change.

## Consequences
- Single connection (`SetMaxOpenConns(1)`) with WAL mode: SQLite allows one writer, and this avoids "database is locked" errors.
- Throughput is lower than cgo; measure before Phase 4.

## Revisit when
Metadata throughput becomes a bottleneck.
