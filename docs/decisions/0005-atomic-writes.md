# 0005: Atomic writes via temp file, fsync, rename
- **Status:** Accepted
- **Date:** 2026-11-28
- **Phase:** 1 (hardened in 4)

## Context
A crash or power loss during upload must never leave a corrupt or partial object that looks complete.

## Options considered
1. **Write directly to the final path:** a crash leaves partial data under a real name.
2. **Write to temp, fsync, rename:** rename is atomic on POSIX filesystems within one filesystem.
3. **Write-ahead log:** more powerful, far more complex.

## Decision
Write to a temp file in the same filesystem, `fsync`, then `rename` into place, then commit metadata. Acknowledge the client only after both succeed.

## Why
Simple, well understood, and gives the guarantee we need: an acknowledged object is durable, and an unacknowledged one is either absent or cleaned up.

## Consequences
- `fsync` costs latency; accepted for durability.
- Temp files must live on the same filesystem as the data directory.
- Startup must delete orphaned temp files (Phase 4).
- The parent directory should also be fsynced for full durability.

## Revisit when
Write latency becomes a problem and batching or a WAL is justified.
