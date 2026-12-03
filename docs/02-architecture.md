# Architecture

## Layers
```
S3 clients (boto3, aws-cli, rclone)
        |  HTTP + SigV4 auth
   +----v-------------+
   |  API layer       |  parse requests, auth, XML responses   -> internal/api, internal/auth
   +------------------+
   |  Metadata store  |  owners, keys, buckets, objects, small payloads -> internal/metadata
   +------------------+
   |  Data store      |  large object bytes on disk            -> internal/storage
   +------------------+
   (Phase 5+)  cluster layer: membership, placement, replication, rebalancing -> internal/cluster
```
Each layer talks only to the one below it. This keeps the cluster layer addable later without rewriting the API.

## Two data classes ([0013](decisions/0013-small-objects-inline-in-sqlite.md))
| | Small (simple PUT up to 256 KiB) | Large (above that, and every multipart part) |
|---|---|---|
| Bytes live in | SQLite `objects.payload` | one file per object or part |
| Replication (cluster) | inline in the Raft log | side channel between nodes |
| Durable when | Raft commit | fsynced on at least 2 of 3 nodes |

## Storage layout (large objects)
Files live in sharded directories, e.g. `data/ab/cd/abcdef...`; the name is an ID, never the S3 key ([0004](decisions/0004-data-layout-uuid-sharded.md)). In cluster mode the ID is derived deterministically from the object identity (`sha256("put|owner|bucket|key")`, or `part|upload|n`), so a retried upload lands on the same name and is idempotent.

## Write path (PutObject)
Small: stream into memory (bounded by 256 KiB), compute MD5, commit one SQLite transaction.
Large:
1. Stream the body to a temp file in the data directory while computing MD5 (the ETag). Never buffer whole objects.
2. `fsync` the temp file, verify MD5.
3. `rename` to the final path, `fsync` the directory.
4. Insert the metadata row in SQLite.
5. Return success only after the above.
Cluster mode adds a step between 3 and 4: stream to one peer, which verifies, fsyncs, renames and acks, and only then commit the metadata op ([0012](decisions/0012-durability-iron-rule.md)).
A crash before the commit leaves an orphan file, which garbage collection removes after a margin (Phase 4). A crash never leaves an acknowledged half-written object. See [0005](decisions/0005-atomic-writes.md).

## Read path (GetObject)
Look up the key (scoped by owner), serve the SQLite payload or open the file, stream it back, honoring Range. In cluster mode, if the local file is missing, backfill from a peer.

## Auth and tenancy ([0006](decisions/0006-auth-sigv4.md), [0014](decisions/0014-multi-tenancy-and-keys.md))
The request's access key resolves to an owner and scopes (`r`, `w`, `admin`). All lookups are scoped by owner. Secrets are encrypted at rest.

## Cluster design (Phase 5-6, [0011](decisions/0011-cluster-full-replication-first.md))
- 3 nodes, **every node holds everything**. Raft orders metadata ops; each node applies them to its own SQLite. SQLite files never cross the wire; only ops and snapshots do.
- Ports: public S3 API, Raft, and internal replication; the latter two bound to the cluster network with a pre-shared node token.
- Writes need the leader; followers answer `307` to the leader. Reads are served locally.
- Multipart part states: `written` then `quorum` (or `dead`). CompleteMultipartUpload waits for all parts to be `quorum`.
- New leader runs a recovery pass over `written` parts. A new or rebuilt node installs a snapshot, then diffs and pulls missing blobs, and stays read-only until in sync.
- Optional later (Phase 7): fixed partitions and rebalancing per [0008](decisions/0008-cluster-design-deferred.md): copy, verify checksum, update map, only then delete.
See the [glossary](04-glossary.md).
