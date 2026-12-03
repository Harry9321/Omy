# Overview: what, why, when, how

## What
A self-hosted, S3-compatible object storage server. Applications use the standard S3 API (boto3, aws-cli, rclone, AWS SDKs) against our own endpoint. All data stays inside our own network.

It is built incrementally: first a correct single-node server, then authentication, large-object support, reliability, and finally a 3-node replicated cluster. Partitioned scale-out with rebalancing is optional and later.

History: the project was first planned in Python ([archived plan](archive/python-plan.md)) and switched to Go before any code ([0010](decisions/0010-switch-python-to-go.md)).

## Why
- We need S3-style object storage that runs entirely inside our own infrastructure; nothing goes to a public cloud.
- The decision to **build from scratch** was made by the project owner. Ready-made options exist (SeaweedFS, MinIO, Garage, Ceph RGW, RustFS) and were considered; see [decision 0001](decisions/0001-build-from-scratch.md).
- **Main goal: learning.** The owner built Omy to practise Go on a real, project-sized application ([0001](decisions/0001-build-from-scratch.md)). It is not meant to replace production stores.

## When
Estimates assume 1-2 engineers and are rough. Details in [03-roadmap.md](03-roadmap.md).

| Milestone | Phases | Estimate |
|---|---|---|
| Working single node | 0-4 | about 2-3 months |
| 3-node HA cluster | 0-6 | about 4-6 months |
| Production rollout | 0-8 | about 6-9 months |

Project started: 2026-11-28 (Phase 0).

## How
- **Language:** Go ([0002](decisions/0002-language-go.md))
- **Metadata:** embedded SQLite ([0003](decisions/0003-metadata-sqlite.md))
- **Small objects (up to 256 KiB):** inline in SQLite ([0013](decisions/0013-small-objects-inline-in-sqlite.md))
- **Large objects:** files on disk, ID-named in sharded directories ([0004](decisions/0004-data-layout-uuid-sharded.md))
- **Crash safety:** temp file, fsync, rename ([0005](decisions/0005-atomic-writes.md))
- **Auth:** AWS Signature V4 ([0006](decisions/0006-auth-sigv4.md)); owners, scopes, encrypted secrets ([0014](decisions/0014-multi-tenancy-and-keys.md))
- **Admin:** `omyctl` CLI ([0015](decisions/0015-admin-cli.md))
- **Process:** phased delivery, single node before cluster ([0007](decisions/0007-phased-delivery.md))
- **Cluster (later):** 3-node Raft, full replication ([0011](decisions/0011-cluster-full-replication-first.md)); durability rule ([0012](decisions/0012-durability-iron-rule.md)); partitions and rebalancing optional ([0008](decisions/0008-cluster-design-deferred.md))
- **Testing:** real S3 clients plus Ceph's s3-tests ([0009](decisions/0009-compat-testing.md))

## What "done" means
Practical S3 compatibility for the operations we chose to support: if aws-cli, boto3 and rclone work against the server, and the s3-tests pass rate is high on supported features, it is compatible. The exact supported list is fixed in Phase 0 to prevent scope creep.

## Non-goals (for now)
- Full S3 feature parity (versioning, lifecycle, object lock, etc. are Phase 7, as needed).
- Multi-node anything before a single node is solid.
- Capacity scale-out in v1: more nodes add copies, not capacity ([0011](decisions/0011-cluster-full-replication-first.md)).
- Competing with Ceph/MinIO on performance.
