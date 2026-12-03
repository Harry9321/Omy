# 0004: Store object bytes as UUID-named files in sharded directories
- **Status:** Accepted
- **Date:** 2026-11-28
- **Phase:** 1

## Context
Objects need a place on disk. S3 keys are arbitrary strings up to 1024 bytes and may include `/`, `..`, unicode and control characters.

## Options considered
1. **Map the key directly to a path:** simple, but path traversal risk, illegal characters, length limits, and rename-on-overwrite problems.
2. **Name by content hash:** enables deduplication, but needs the full hash before placement and complicates overwrites and deletes (reference counting).
3. **Name by UUID, sharded:** `data/ab/cd/abcd...`. Key-independent and safe.

## Decision
Name each stored object by a UUID (content hash remains possible later) in two-level sharded directories. The key-to-file mapping lives in the metadata store.

## Why
It removes a whole class of security and portability bugs, and sharding prevents millions of files in one directory, which slows filesystems.

## Consequences
- Update 2026-12-02: small objects (up to 256 KiB) are now stored inside SQLite, see [0013](0013-small-objects-inline-in-sqlite.md). This layout applies to large objects and multipart parts.
- Files on disk are meaningless without the metadata DB. Metadata and data must be backed up together.
- Orphans (file without row, or row without file) are possible after crashes and need detection and cleanup (Phase 4).

## Revisit when
We want deduplication, or move to erasure-coded shards in Phase 6.
