# 0012: Visibility implies durability, with a per-part state machine
- **Status:** Accepted (design; implemented in Phases 5-6)
- **Date:** 2026-12-02
- **Phase:** 4-6

## Context
Large object bytes are too big to put through the Raft log, so they replicate on a side channel. Metadata commits through Raft. Without a rule, an object could become visible before its bytes are safely replicated, and a node failure would lose a "successful" upload.

## Decision
**An object becomes visible only after its bytes are fsynced on at least 2 of 3 nodes.**
- Simple large PUT: write temp file, fsync, verify MD5, stream to one peer (verify, fsync, rename, ack), then commit the metadata op and return 200. Failure before commit returns 503 and the client retries; orphans are garbage collected.
- Multipart part states: `written` (committed, bytes local, ETag returned) then `quorum` (bytes on at least 2 nodes) or `dead` (bytes on no node; client re-PUTs that part). CompleteMultipartUpload waits until every part is `quorum`.
- A new leader runs a recovery pass over `written` parts: re-drive replication, fetch from a peer, or mark `dead`.
- Orphan blobs and temp files older than a margin (default 24h) and not in flight are deleted by GC.
- Reads do not re-verify MD5 by default (too slow at GB scale); `verify_on_read` and an offline `repair scan` are the opt-in checks.

## Why
Clients never see success for something not durable. The only loss window is an in-flight upload, which can always be retried.

## Consequences
- One extra peer hop of bytes before a large PUT returns 200.
- With only one live node, GETs for objects whose bytes it lacks return 503.
- Needs identity-based blob naming and a recovery/GC pass.

## Revisit when
Latency of the extra hop matters, or we move to erasure coding.
