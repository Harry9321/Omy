# 0003: SQLite for metadata
- **Status:** Accepted
- **Date:** 2026-11-28
- **Phase:** 1

## Context
We must store buckets, object keys, sizes, ETags, content types, user metadata, multipart state. ListObjectsV2 needs ordered, prefix and delimiter queries with pagination.

## Options considered
1. **SQLite:** embedded, transactional, SQL gives ordered range scans and easy schema changes, simple to inspect and debug.
2. **Embedded key-value store (bbolt, BadgerDB):** fast and simple, ordered keys suit prefix listing, but we hand-build indexes and queries.
3. **Filesystem alone:** rejected outright. S3 keys contain `/`, `..` and other awkward characters, there are no transactions, and listing is slow and fragile.

## Decision
SQLite for Phase 1. bbolt remains an acceptable alternative if SQLite performance or cgo/build concerns appear.

## Why
Transactions and SQL make correctness and debugging easier early, when getting S3 behavior right matters more than raw speed. Keeping metadata behind an interface in `internal/metadata` makes swapping later cheap.

## Consequences
- Update 2026-12-03: the interface is **defined by its consumer** (the API layer, with the methods handlers need) when handlers are written in Phase 1; `metadata.Store` stays a concrete SQLite type that satisfies it. The seam exists for the cluster phase (the API proposes ops to Raft instead of writing directly) and for handler tests, not for swapping databases. Small objects always live in SQLite ([0013](0013-small-objects-inline-in-sqlite.md)); that is about where bytes go, not about this interface.
- Choose a SQLite driver deliberately (pure-Go vs cgo affects cross-compilation and air-gapped builds). Record that choice when made.
- Single-writer limits throughput on one node.
- In the cluster phase metadata must be replicated, so this store will likely be replaced or wrapped (see [0008](0008-cluster-design-deferred.md)).

## Revisit when
Metadata write throughput becomes a bottleneck, or at Phase 5 when metadata must be replicated.
