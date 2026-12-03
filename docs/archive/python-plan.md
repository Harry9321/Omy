> **ARCHIVED, superseded by decision [0010](../decisions/0010-switch-python-to-go.md).** Kept as design reference. Ideas adopted from it are recorded in ADRs 0011-0015.

# Blob Storage — Design & Build Plan

A horizontally scalable, self-contained object storage service in Python.
No external dependencies (no etcd, no external DB, no object store): RAFT consensus
is built in, state lives in SQLite + local disk, and admin is a CLI.

## 1. Fixed requirements (decided)

| Decision | Choice |
|---|---|
| API | S3-compatible subset, AWS SigV4 auth (works with `aws cli` / boto3) |
| Small files (≤256 KiB) | Content stored in SQLite, replicated through the RAFT log → read from local page cache |
| Large files | Metadata (manifest) in RAFT state; raw bytes on local disk, replicated out-of-band (side channel), quorum-durable (2/3) |
| Max object size | Unbounded (multipart parts are the unit, S3 parts ≤5 GiB) |
| Consensus | aioraft, 3-node cluster, one failure tolerated |
| Runtime | Python 3.12, asyncio, aiohttp |
| Tenancy | Multi-tenant: every API key belongs to an owner; objects isolated per owner (owner is internal, never in S3 URLs) |
| Deployment | Docker image + docker-compose (3 nodes) |
| Admin | `bsctl` CLI; admin ops over the S3 API with an admin-scoped key, cluster bootstrap over the node port |
| Out of scope (v1) | Versioning, tagging, lifecycle, presigned URLs, UploadPartCopy, quotas, TLS inside the app (put a proxy in front), erasure coding |

## 2. Architecture

One binary, three concerns per node:

```mermaid
flowchart LR
  subgraph node["Node (3 identical)"]
    API["S3 HTTP API<br/>:8000 (SigV4)"]
    REPR["Internal replication HTTP<br/>:8900 (node token)"]
    RAFT["aioraft node<br/>:8899 (node token)"]
    FSM["State machine<br/>apply ops"]
    SQLITE[("SQLite<br/>owners, keys, buckets,<br/>objects, small-file payload")]
    BLOBS[("Disk blob store<br/>large-file bytes")]
    API --> RAFT
    API --> FSM
    RAFT --> FSM
    FSM --> SQLITE
    FSM --> BLOBS
    REPR --> BLOBS
  end
  C["aws cli / boto3"] -->|SigV4, any node| API
  API -.->|307 to leader for writes| C
```

- **Any node serves reads.** Writes (PUT/DELETE/POST that mutate state) require the
  leader; non-leader nodes answer with `307` + `Location: http://<leader>:8000/<path>`.
  AWS SDKs follow 307 preserving method/body and re-sign (S3 does exactly this).
- **Ports:** 8000 public API · 8899 RAFT (aioraft TCP, bound to cluster network) ·
  8900 internal replication HTTP (bound to cluster network). All non-public ports
  require the pre-shared **node token** issued at `bsctl cluster init`.
- **Client reachability:** each node knows the public endpoints of all peers
  (config `peers = [{node_id, api, raft, internal}]`) for redirects and backfill.

## 3. Data & consistency model

Two data classes, two paths:

| | Small file ≤256 KiB (simple PUT only) | Large file (>256 KiB PUT, any multipart part) |
|---|---|---|
| Bytes live in | SQLite `objects.payload` BLOB | one disk file per part / simple put |
| How bytes replicate | inline in the RAFT log — the commit *is* the replication | side channel: leader streams to peers; RAFT carries only metadata + quorum markers |
| Durable when | committed (majority ack) | fsynced on ≥2/3 nodes |
| Read | local SQLite, no disk I/O | local file; if missing → backfill from a peer |

**Iron rule — visibility ⇒ durability.** An object becomes visible (its
finalize op commits) *only after* its bytes are quorum-durable (fsynced on
≥2 of 3 nodes). RAFT never commits an object whose bytes are not safely
replicated. Consequences:

- A PUT or CompleteMultipartUpload that cannot reach byte quorum returns 503;
  the client never sees success for an object that is not durable. No phantom
  objects — the only loss window is the in-flight upload itself, which the
  client can always retry.
- While the cluster holds a quorum (≥2 live nodes), every live node can serve
  every visible object, backfilling from a peer when its local copy is missing.
  With only one live node (no write quorum), that node may be missing bytes
  until its peers return; such GETs return 503.

**Simple large PUT — upload state machine:**

```
S0 writing   stream to <id>.put.<nonce>.tmp   (same dir → same fs → atomic rename)
S1 local     fsync file; MD5 verified
S2 quorum    stream to one peer; it verifies MD5, fsyncs, renames, acks
S3 visible   propose+commit object.put_large → 200 returned to client
```

Crash/failure in S0–S2 → 503, nothing committed; the orphaned file is
garbage-collected (§6) and the client retries the whole PUT. A leader change
mid-PUT invalidates it the same way; multipart is the path for uploads that
must survive leader changes part-by-part. Cost of S2: one extra peer hop of the
object's bytes before the 200 — negligible next to the client→leader upload
(which is itself a full transfer).

**Multipart part state machine** (per part; `parts.state`):

```
written   upload.part committed — bytes local, leader returned the part ETag.
          A part is *not* a visible object, so committing before its bytes are
          replicated is safe: the ETag is the client's retry token, and the
          object manifest is not committed until every part is quorum.
quorum    upload.part_quorum committed — bytes fsynced on ≥2 nodes.
dead      committed, but bytes exist on no node (none local, none on peers).
```

Replication to peers runs async after `written`. `CompleteMultipartUpload`
blocks until every part is `quorum`, then commits the object manifest — so the
object becomes visible only with all its bytes quorum-durable. A `dead` part
fails Complete with `InvalidPart`; the client re-PUTs just that part (re-PUT
overwrites the row → back to `written`).

**Consistency semantics**
- Visibility is linearizable: the finalize op commits at a RAFT index; leader
  GETs see it immediately, follower GETs see it once their apply catches up
  (milliseconds of lag). Read-your-writes is guaranteed on the leader.
- If a local copy is lost after a successful upload (crash, corruption), GET
  backfills from a surviving peer; if no live peer has the bytes (only possible
  with 2 of 3 nodes lost) → 503 until the nodes return.

**Unbounded object size — practical constraints** (no application-level cap):
- Parts ≤ 5 GiB (S3 limit, SDK-enforced) and ≤ 10,000 parts per upload (S3
  limit) → largest addressable object is 50 TB.
- Parts are single files ≤ 5 GiB → no filesystem single-file limit in play.
- Capacity is enforced by the disk: ENOSPC mid-upload → temp file removed,
  nothing committed, 503. All handlers stream — constant memory regardless of
  size.

**On-disk blob layout** (identity-hashed, no key sanitization needed):

```
data/blobs/<id[:2]>/<id>          id = sha256(identity)
  identity (simple put)  = "put|{owner}|{bucket}|{key}"
  identity (mp part)     = "part|{upload_id}|{part_number}"
  identity (mp object)   = "mp|{upload_id}|{key}"   (manifest only, refs part files)
```

Write path: stream to `<id>.put.<nonce>.tmp` → fsync → rename to `<id>` →
fsync the directory. A file at the published name `<id>` is always complete
(partial writes exist only under tmp names). Checksum: MD5 streamed during
write = S3 ETag; re-verified by every receiver (peer ack, backfill) and by
`bsctl repair scan`. Reads do not re-verify by default (MD5 over 5 GB takes
seconds); opt in with `verify_on_read`, or audit offline with `repair scan`.

**Crash mid 5 GiB write — recovery matrix:**

| Crash point | Local state | Outcome |
|---|---|---|
| During S0 (tmp write) | truncated tmp file | garbage → GC (§6); client retries PUT |
| After S1, before rename | complete tmp file | garbage → GC |
| After rename, before commit/ack | published, referenced by no state | orphan → GC after `gc_margin`; the retry re-PUT re-derives the same identity, so it is idempotent |
| After commit (simple PUT) / after ack (part) | referenced by state | state is truth; bytes quorum-durable per the iron rule (simple PUT) or recovery pass applies (§5, parts) |

## 4. SQLite schema (per node; rebuilt identically from the RAFT log)

WAL mode, one writer (the FSM apply loop), concurrent readers.

```sql
owners(id TEXT PK, name TEXT UNIQUE, created_at TEXT);
api_keys(akid TEXT PK, owner_id TEXT REFERENCES owners, scopes TEXT,  -- 'r,w,admin'
         secret_enc BLOB,  -- AES-GCM, cluster key envelope
         created_at TEXT, revoked_at TEXT NULL);
buckets(name TEXT PK, owner_id TEXT, created_at TEXT);
objects(owner_id TEXT, bucket TEXT, key TEXT,          -- PK (bucket,key)
        kind TEXT,       -- 'small' | 'large' | 'mp'
        size INTEGER, etag TEXT, part_count INTEGER NULL,
        created_at TEXT, payload BLOB NULL,  -- small only, ≤256 KiB
        PRIMARY KEY (bucket, key));
uploads(upload_id TEXT PK, owner_id TEXT, bucket TEXT, key TEXT,
        created_at TEXT, aborted INTEGER DEFAULT 0);
parts(upload_id TEXT, part_number INTEGER, size INTEGER, etag TEXT,
      state TEXT DEFAULT 'written',   -- 'written' | 'quorum' | 'dead' (§3)
      PRIMARY KEY (upload_id, part_number));
kv_meta(k TEXT PK, v TEXT);   -- cluster facts: node join state, watermarks
```

Multi-tenancy enforcement: `(bucket, owner_id)` binding is fixed at bucket creation;
every request resolves the owner from the SigV4 access key and all lookups are
scoped by it. Admin-scoped keys may cross owners.

## 5. RAFT state machine (aioraft)

Log entries are compact ops (JSON or msgpack):

```
bucket.create(name, owner_id, ts)          bucket.delete(name)
object.put_small(bucket, key, owner_id, size, etag, payload)
object.put_large(bucket, key, owner_id, size, etag, identity)
object.delete(bucket, key)                 object.delete_multi(bucket, keys[])
upload.create(upload_id, bucket, key, owner_id, ts)
upload.part(upload_id, part_number, size, etag, identity)
upload.part_quorum(upload_id, part_number)
upload.part_dead(upload_id, part_number)
upload.complete(upload_id, bucket, key, owner_id, size, etag, parts[])
upload.abort(upload_id)
owner.create(owner_id, name, ts)
key.create(akid, owner_id, scopes, secret_enc, ts)
key.revoke(akid)
```

- **Proposal:** only the leader's FSM proposes (a small in-memory queue with an
  fsync-friendly batch of 1). API handler → propose → await commit (with timeout →
  503). Value ops carry the payload (≤256 KiB) so followers need no side reads.
- **Apply:** each node applies committed entries to its local SQLite (single
  transaction per entry) and, for `object.put_large`/`upload.part`, registers
  the blob path. For `object.put_large`, the leader and ≥1 follower already
  have the bytes *before* the op is proposed (iron rule, §3); a follower
  without them backfills on read. Apply is idempotent per term/index.
- **Crash recovery (startup / new leader):** for every committed part in
  state `written`: local file present → re-drive replication; else probe peers
  for the identity (the old leader may have streamed it before dying); a peer
  has it → fetch, verify, commit `upload.part_quorum`; no peer has it → commit
  `upload.part_dead` (client re-PUTs that part on Complete).
- **Orphan blob GC:** at startup + every 15 min: published files whose identity
  is referenced by no state row, and tmp files, older than `gc_margin`
  (default 24 h) and not in this node's live in-flight set → delete. Covers
  crash-between-publish-and-commit, follower acks whose metadata never
  committed, and abandoned simple PUTs.
- **SQLite is never replicated — it is a local mirror of RAFT state.** Each
  node rebuilds it by applying every committed op (fresh join = full log
  replay) or by installing a snapshot. Only ops and snapshots cross the wire;
  the `.db`/`.wal` files themselves never do.
- **Snapshots:** on trigger (log length threshold), the node pauses the apply
  loop, `VACUUM INTO`-exports a consistent point-in-time DB, derives the blob
  manifest (`{identity: {size, md5}}`) from the exported rows (so DB and
  manifest agree at the snapshot index), and resumes applying. Install: pause
  apply, close the connection, swap in the DB file atomically (WAL/SHM
  removed), reopen, resume from the log index past the snapshot; then diff the
  blob manifest and pull missing blobs from a peer. aioraft's
  SnapshotInstallCallback drives this.
- **Leader redirects & commit timeout** are API-layer concerns (§7), not FSM's.

## 6. Side-channel replication protocol (large-file bytes)

Internal HTTP on :8900, `X-Node-Token` auth, streaming bodies:

```
PUT  /internal/blob/{identity}?md5={etag}     upload bytes (leader → follower, backfill peer → peer)
GET  /internal/blob/{identity}                fetch bytes (miss/backfill/repair)
HEAD /internal/blob/{identity}                existence probe (recovery pass, backfill routing)
GET  /internal/blobs/manifest?since={cursor}  identity+size+md5 list (join diff, repair)
```

**Happy path (multipart part):**

```mermaid
sequenceDiagram
  participant C as client (aws cli)
  participant L as leader
  participant F as follower
  C->>L: PUT part (stream)
  L->>L: write temp file, fsync, MD5
  L->>L: propose upload.part → commit
  L-->>C: 200 + ETag
  L->>F: PUT /internal/blob/{identity} (stream)
  F->>F: verify MD5, fsync, rename
  F-->>L: 200
  L->>L: propose upload.part_quorum (durable marker)
  Note over C,F: CompleteMultipartUpload waits until all parts quorum
```

- Leader streams to followers concurrently (bounded concurrency per node); a
  part is quorum-durable at leader + 1 ack. `upload.part_quorum` commits that
  fact so a re-elected leader knows which parts still need repair. Fan-out
  then continues to the third node (best-effort, retried) so replicas converge
  to 3/3; `repair scan` closes any remaining gap.
- **Follower down / lagging:** replication queues per part with retries +
  exponential backoff; `CompleteMultipartUpload` waits (client-visible delay only
  in failure cases).
- **Leader change mid-upload:** new leader runs the §5 recovery pass over
  committed `parts` rows: `written` parts → re-drive replication, fetch from a
  peer (HEAD probe first), or mark `dead` (client re-PUTs that part — re-PUT of
  the same part number overwrites the row). A simple large PUT in flight dies
  with the leader: nothing was committed, the client's retry re-derives the
  same identity.
- **Node join / rebuild:** new node joins RAFT (empty), leader sends snapshot
  (SQLite export), node installs it, then diffs blob manifests and pulls missing
  blobs. `bsctl cluster join` orchestrates; the node is read-only until blobs
  are in sync (tracked in `kv_meta`).
- **Corruption / drift:** `bsctl repair scan` walks local blobs, verifies MD5,
  backfills mismatches/missing from peers, reports. Reads do not re-verify by
  default (§3 policy); a client-side ETag mismatch is the in-band signal.

## 7. HTTP API surface (S3 subset)

Routing: method + path + query (S3 is verb-and-query driven). All responses and
errors are S3 XML (`Error` with `Code`/`Message`), correct status codes, `ETag`,
`Content-Length`, and `Accept-Ranges: bytes`.

| Area | Operation (request) | Notes |
|---|---|---|
| Bucket | `PUT /{bucket}` | create (owner = key's owner) |
| | `DELETE /{bucket}` | only when empty |
| | `HEAD /{bucket}` | 200/404 |
| | `GET /?list-type=2&prefix&delimiter&continuation-token&max-keys` | ListObjectsV2 |
| | `GET /{bucket}?list-type=2…` | ListObjectsV2 scoped |
| | `GET /{bucket}` | ListObjects v1 (boto3 `list_objects`) |
| Object | `PUT /{bucket}/{key}` | simple put; ≤256 KiB → SQLite, else §3 S0–S3 (200 only after byte quorum) |
| | `GET /{bucket}/{key}` | full or `Range`; `If-Match`/`If-None-Match` |
| | `HEAD /{bucket}/{key}` | |
| | `DELETE /{bucket}/{key}` | |
| | `POST /{bucket}?delete` | DeleteObjects (multi) — used by `aws s3 rm` |
| Multipart | `POST /{bucket}/{key}?uploads` | CreateMultipartUpload |
| | `PUT /{bucket}/{key}?uploadId&partNumber` | UploadPart (streaming, ≤5 GiB) |
| | `POST /{bucket}/{key}?uploadId` | CompleteMultipartUpload (waits all parts quorum; `InvalidPart` if a part is `dead`) |
| | `DELETE /{bucket}/{key}?uploadId` | Abort |
| | `GET /{bucket}/{key}?uploadId` | ListParts (resume support) |
| | `GET /{bucket}?uploads` | ListMultipartUploads |
| Misc | `GET /{bucket}?location` | GetBucketLocation → configured region |

- **ETags:** simple uploads = MD5 hex (quoted, S3 convention); multipart =
  `"{md5}-{n}"` per the S3 formula.
- **SigV4:** verify `Authorization: AWS4-HMAC-SHA256` signatures end-to-end
  (canonical request → string-to-sign → HMAC chain). Accept
  `x-amz-content-sha256: UNSIGNED-PAYLOAD` (used by CLI streaming uploads) and
  `STREAMING-AWS4-HMAC-SHA256-PAYLOAD` (signed chunked upload — the SDK default
  for some paths). Region in the credential scope is accepted as-is (the service
  is region-agnostic; `?location` returns a fixed region, default `us-east-1`).
- **Non-leader writes** → `307` + `Location` to the leader's public API endpoint
  (SDKs re-sign transparently). All reads/HEADs served locally.
- **Authz:** owner scoping per §4; scopes `r` (read), `w` (write), `admin`
  (manage keys/owners + cross-owner ops). No anonymous access.
- **Errors:** `NoSuchBucket`, `NoSuchKey`, `BucketNotEmpty`, `NoSuchUpload`,
  `PartNotFound`, `InvalidPart`, `AccessDenied`, `SignatureDoesNotMatch`,
  `EntityTooLarge`, `SlowDown` (backpressure), `ServiceUnavailable` (no quorum).

## 8. API keys & crypto

- Keys are S3 credential pairs: `access_key_id` (32-char, `AKIA`-style) +
  `secret_access_key` (40-char base64). Generated by `bsctl key create`.
- SigV4 verification needs the raw secret → store encrypted at rest:
  AES-256-GCM under the **cluster key** (32 random bytes, `bsctl cluster init`
  output, distributed to every node via config). `secret_enc = nonce||ct`.
- Rotation: `bsctl key create` (new pair) + `bsctl key revoke --akid …`;
  revoke is a committed op, so it propagates cluster-wide.
- Owner model: `bsctl owner create` first; keys belong to owners; buckets belong
  to the creating owner. One well-known **admin owner** (owner_id `admin`) holds
  admin-scoped keys used by the CLI for day-2 operations.

## 9. CLI — `bsctl`

One Python package, two entry points: `blob-storage` (server daemon) and `bsctl`.

| Group | Commands |
|---|---|
| Cluster | `cluster init --nodes 3` (gen node token + cluster key, print per-node config) · `cluster join <node_url>` · `cluster status` (roles, indices, lag, blob-sync state) |
| Owner | `owner create <name>` · `owner list` · `owner delete <name>` (cascade rules) |
| Key | `key create --owner <o> --scopes r,w,admin` (prints secret once) · `key list` · `key revoke --akid` |
| Objects | `buckets list` · `buckets delete <b>` · `objects ls <b> [prefix]` · `objects get/put/rm` (thin wrappers, for debugging without aws cli) |
| Ops | `repair scan` (verify+backfill blobs) · `metrics` (curl wrapper) · `logs tail` |

Day-2 admin commands sign requests with the admin key (SigV4, same verifier);
`cluster init/join/status` talk node-token to :8899/:8900 directly.

## 10. Configuration

TOML per node (`/etc/blob-storage/node.toml` + env overrides `BS_…`):

```toml
node_id = "n1"
data_dir = "/var/lib/blob-storage"
api_listen = "0.0.0.0:8000"
cluster_listen = "0.0.0.0:8899"
internal_listen = "0.0.0.0:8900"
region = "us-east-1"
small_file_max = 262144            # bytes, threshold
commit_timeout = 5.0               # s, propose → commit else 503
gc_margin = "24h"                  # age before orphan blobs/tmp files are GC'd
verify_on_read = false             # MD5-check on every GET (slow for GB-scale)
peers = [
  { node_id = "n1", api = "n1:8000", raft = "n1:8899", internal = "n1:8900" },
  { node_id = "n2", api = "n2:8000", raft = "n2:8899", internal = "n2:8900" },
  { node_id = "n3", api = "n3:8000", raft = "n3:8899", internal = "n3:8900" },
]
[node_token]  value = "<64-hex from cluster init>"
[cluster_key] value = "<64-hex from cluster init>"
```

## 11. Code layout

```
blob-storage/
  pyproject.toml            # deps: aiohttp, aioraft, pytest, pytest-asyncio, boto3(test)
  PLAN.md
  README.md                 # quickstart: init 3 nodes, compose up, aws cli example
  src/bs/
    __main__.py             # `blob-storage` entry: load config, start node
    config.py               # TOML + env, validation, peer list
    node.py                 # lifecycle: wire http, raft, fsm, replicate, graceful stop
    http/
      server.py             # aiohttp app: 8000 (S3) + 8900 (internal), /metrics, /healthz
      s3route.py            # method+path+query → (operation, bucket, key, params)
      s3xml.py              # request XML parse (complete-mp, delete) + response builders
      sigv4.py              # verifier (incl. UNSIGNED-PAYLOAD, streaming payload)
      handlers/
        bucket.py  object.py  multipart.py  admin.py
      authn.py              # sigv4 verify → (akid, owner, scopes) + authz check
    raft/
      raftnode.py           # aioraft ServerNode wiring, transport, token auth,
                            # leader-change callback (for redirects/metrics)
      fsm.py                # StateMachine: propose queue, apply → store, commit waiters
      ops.py                # op dataclasses + (de)serialize
      snapshot.py           # VACUUM INTO export + manifest, install (swap + blob diff)
    store/
      db.py                 # sqlite: WAL, schema, migrations, one-writer API
      blobs.py              # identity hashing, temp-write+fsync+rename, md5 stream, read stream
    replicate/
      internal.py           # :8900 handlers: blob put/get, manifest (node-token auth)
      sync.py               # leader fan-out with backoff/retry, quorum bookkeeping,
                            # backfill-on-miss, join pipeline
    cli/
      __main__.py           # `bsctl` (argparse)
      cluster.py  owners.py  keys.py  objects.py  ops.py
  tests/
    unit/                   # sigv4 vectors, s3xml, fsm apply, blobs, store
    integration/            # in-process 3-node cluster: failover, multipart e2e, backfill
    e2e/                    # docker-compose cluster + real aws cli / boto3
  deploy/
    Dockerfile              # python:3.12-slim, non-root, HEALTHCHECK
    docker-compose.yml      # n1..n3, volumes, internal network
```

Key structural rules:
- **One writer per subsystem:** FSM apply loop is the only writer to SQLite;
  `blobs.py` is the only writer to the blob dir. No cross-thread state.
- **Handlers stay thin:** route → authn → propose → stream response. All state
  knowledge lives in `store/` + `fsm`.
- **Redirect logic** (`authn.py`/`server.py`): needs-leader ops consult the
  current leader (cached, invalidated on leader-change callback).

## 12. Failure scenarios & behavior

| Scenario | Behavior |
|---|---|
| Leader dies | aioraft elects new leader (1–3 s). Committed state intact. In-flight small-file PUTs: client retry → new commit. Large parts with quorum: bytes on surviving peer, no data loss. Parts without quorum: §5 recovery pass — re-drive replication or fetch from a peer; only if no node has the bytes is the part marked `dead` and the client re-PUTs. In-flight simple large PUTs die (nothing committed); client retry is idempotent. |
| Follower lags | Applies on catch-up; reads from it are stale by its lag (documented); replication queue drains. |
| Follower disk full | Node keeps serving reads; replication retries; `cluster status` flags it; no data loss (quorum on leader+other). |
| Blob corruption | Read-time MD5 mismatch → refetch from peer; `repair scan` for offline audits. |
| Whole node gone, re-added | `cluster join` → snapshot install → blob diff pull → read-only until in sync. |
| No quorum (leader alone) | Commits fail → writes 503 `ServiceUnavailable`; reads still served from local state. |
| Clock skew | RAFT uses timeouts not clocks; all timestamps are leader-issued (single source) so list ordering is deterministic. |

## 13. Observability

- `/healthz` (liveness), `/readyz` (has quorum + blobs in sync).
- `/metrics` (Prometheus text): raft term/commit index, apply lag, leader id,
  commit latency histogram, propose queue depth, blob replication queue + lag,
  bytes in/out, request counts by operation/status.
- Structured JSON logs (stdlib `logging` + json formatter), request id propagated
  from API → FSM → replication.

## 14. Testing strategy

1. **Unit** — SigV4 against AWS-published test vectors (+UNSIGNED-PAYLOAD,
   streaming payload); s3xml round-trips; FSM apply sequences vs a reference
   state model (property-test op streams); blob temp/rename/checksum.
2. **Integration** (in-process 3 nodes, aioraft local transport, tmp dirs):
   - simple put/get/delete/list small+large, Range, multi-delete
   - multipart full cycle incl. CompleteMultipartUpload quorum wait
   - kill leader mid-upload → re-election → part re-PUT → complete succeeds
   - follower down during part replication → recover → backfill
   - node rebuild via snapshot + blob diff
   - iron rule: follower down during a >256 KiB PUT → PUT returns 503, object
     never visible, orphan GC'd; Complete with a part whose only other copy is
     lost → waits, then `InvalidPart` once the part is marked `dead`
   - kill -9 mid-tmp-write of a large upload → restart → no partial file ever
     served, GC removes the tmp, state clean
3. **E2E** (docker-compose, real `aws cli` + boto3): `s3 mb/cp/ls/rm` with
   small and >100 MiB files, `--expected-size`, resume-after-interrupt
   (`aws s3 cp` of a big file with a forced network blip), ListObjectsV2 paging.
4. **Load (M6):** one-node soak, 1k small PUTs, 10×1 GiB multipart; assert p50/p99
   commit latency and replication queue drain.

## 15. Milestones

| # | Deliverable | Acceptance |
|---|---|---|
| M1 | Skeleton + single node: config, SQLite store, S3 subset (buckets, simple put/get/delete, ListObjectsV2+v1), SigV4, keys in DB | `boto3` can put/get/delete/list 1 KiB–1 MiB objects against one node |
| M2 | Large files single node: blob store, >256 KiB path, multipart all ops, Range, multi-delete, S3 XML errors | `aws s3 cp` 1 GiB file works incl. resume |
| M3 | RAFT: aioraft wiring, FSM ops, replicated metadata + small files, leader redirects, snapshots | 3 nodes; kill any node → API still consistent; small-file read served from any node |
| M4 | Side channel: internal API, part fan-out, quorum tracking, backfill-on-miss, join pipeline, `cluster init/join/status` | 3-node compose; large file GET works from any node within seconds of upload; `cluster status` shows sync |
| M5 | Failure & ops: leader-change mid-upload, rebuild node, `repair scan`, metrics/healthz, Docker+compose, e2e suite green | All §12 scenarios pass in tests; fresh 3-node compose from `docker compose up` |
| M6 | Hardening: load run, README quickstart, packaging (wheel), release | Soak results in README; `pip install` + `bsctl` quickstart documented |

M3 is the risk gate: a one-day spike validates aioraft (transport auth,
snapshot install, commit-wait API) before FSM work starts; fallback is a
custom RAFT over the identical op set (ops + FSM design is aioraft-agnostic).

## 16. Risks & mitigations

| Risk | Mitigation |
|---|---|
| aioraft maturity (transport quirks, snapshot API) | Early spike (M3 entry); op/FSM layer isolated from aioraft so a swap is contained to `raft/raftnode.py` + `snapshot.py` |
| SigV4 edge cases from SDKs (streaming payload, chunked encoding) | Pin M1 to the exact `aws cli`/boto3 versions we support; test vectors + e2e guard |
| Unbounded objects vs disk | Parts ≤5 GiB bound any single file; no per-owner quota (v1 non-goal) — `cluster status` exposes disk usage |
| Visible object briefly on only 2 of 3 nodes | Iron rule: ≥2 copies exist at the moment of visibility; fan-out continues to the 3rd (best-effort, retried); backfill-on-miss covers the gap; `repair scan` converges |
| SQLite 256 KiB BLOB write amplification under load | WAL + single writer; measure in M6 — if it hurts, drop threshold to 64 KiB (config knob already exists) |
| Two writers on one blob identity (crash-restart mid-rename) | temp-file + atomic rename + MD5 verify before publish; restart re-derives state from SQLite manifest |
