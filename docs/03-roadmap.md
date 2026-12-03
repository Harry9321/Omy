# Roadmap

**Current phase: 2 (Auth and security), starts next. Phase 1 done 2026-12-03. Phase 0 done 2026-12-03.** Update this line as work advances.

Estimates are rough, for 1-2 engineers. Per-phase detail goes in [phases/](phases/README.md).
Revised 2026-12-02 after comparing with the archived [Python plan](archive/python-plan.md) ([0010](decisions/0010-switch-python-to-go.md)).

| Phase | Goal | Estimate | Done when |
|---|---|---|---|
| 0 Foundations | Repo, CI, lint, config, **supported-ops list ([05](05-supported-operations.md))**, test tools | 1 wk | "hello" HTTP server builds and runs in CI |
| 1 Single-node core | Buckets, objects, ListObjectsV2/v1, SQLite metadata with `owner_id`, **small objects inline in SQLite**, large objects as files, atomic writes | 2-3 wk | `aws s3 cp/ls/rm` work with auth off |
| 2 Auth and security | SigV4 (incl. UNSIGNED-PAYLOAD and streaming payload), presigned URLs, **owners/scopes/keys with encrypted secrets**, TLS, **`omyctl` owner/key commands** | 2-3 wk | Real SDKs authenticate; bad signatures rejected; owners isolated |
| 3 Large objects | Multipart (all ops), ranges, conditionals, multi-delete, Content-MD5, streaming | 2-3 wk | 10 GB upload works; high s3-tests pass rate |
| 4 Single-node reliability | Checksums, `repair scan`, crash recovery, **orphan blob and temp-file GC**, metrics, `/healthz` | 2 wk | Killing mid-upload never loses an acknowledged object |
| 5 Cluster foundation | **Raft (hashicorp/raft) over 3 nodes, op log, deterministic state machine into local SQLite, leader `307` redirects, snapshots**, `omyctl cluster init/status` | 3-4 wk | 3 nodes; write on leader, read from any; kill any node, API stays consistent |
| 6 Cluster durability | **Side-channel blob replication, quorum rule ([0012](decisions/0012-durability-iron-rule.md)), part states, backfill-on-miss, leader-change recovery, node join/rebuild**, `/readyz` | 3-5 wk | Kill any node, no acknowledged loss; replaced node rebuilds |
| 7 Advanced (as needed) | **Optional partitioning + rebalancing (old 0008) if capacity demands**, versioning, lifecycle, quotas, SSE, object lock, console | varies | per feature |
| 8 Hardening and rollout | Chaos/load tests, security review, runbooks, pilot | 3-4 wk | Pilot workload runs stably |

## What changed from the first Go roadmap
- Phase 5-6 are now **full replication on 3 nodes**, not partitions and rebalancing. Rebalancing moved to optional Phase 7 ([0011](decisions/0011-cluster-full-replication-first.md)).
- Added: small-object inline storage, owners/scopes, admin CLI, durability iron rule, orphan GC.
- Kept: single node first, Ceph s3-tests, presigned URLs and TLS in Phase 2.

## Biggest risks
| Risk | Mitigation |
|---|---|
| SigV4 and multipart edge cases | Test with real SDKs and AWS test vectors from the start |
| Data loss in Phase 6 | Iron rule (0012); never delete a copy before new ones are verified; test failures constantly |
| Scope creep | Fix the supported-operations list in Phase 0 |
| Underestimating durability work | Single node is the first deliverable; cluster is a separate effort |
| SQLite write amplification for 256 KiB blobs | Config knob; measure, lower threshold to 64 KiB if needed |
| Raft state machine determinism bugs | Property-test op streams against a reference model |
| "Horizontally scalable" overclaim | v1 adds redundancy, not capacity (0011) |

## Standing rule
A backup plan exists from day one. Replication is not a backup; keep a copy on a separate system.
