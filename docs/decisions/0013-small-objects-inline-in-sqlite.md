# 0013: Small objects (up to 256 KiB) are stored inside SQLite
- **Status:** Accepted, to be validated by measurement
- **Date:** 2026-12-02
- **Phase:** 1 (storage), 5 (replication)

## Context
Many S3 objects are tiny. A file per tiny object wastes inodes and I/O, and each would need side-channel replication.

## Options considered
1. All bytes on disk as files ([0004](0004-data-layout-uuid-sharded.md)).
2. **Inline small payloads in the SQLite row,** large ones as files. In cluster mode small payloads ride the Raft log, so the commit itself is the replication.

## Decision
Threshold `small_file_max` = 262144 bytes (config). Simple PUTs at or below it go into `objects.payload`; everything else, and every multipart part, goes to disk. Phase 1 builds this split from the start.

## Why
Faster small reads (no file I/O), atomic with metadata, and no side channel needed for small objects.

## Consequences
- 0004 still governs large objects; its "files meaningless without the DB" point now also covers small objects.
- SQLite write amplification under load is a risk. If measured to hurt, lower the threshold to 64 KiB (it is a config knob).

## Revisit when
Phase 4 or load tests show the threshold is wrong.
