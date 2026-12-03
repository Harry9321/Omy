# 0007: Phased delivery; single node before cluster
- **Status:** Accepted
- **Date:** 2026-11-28
- **Phase:** all

## Context
The project is large and the hardest part (distributed durability) is the riskiest.

## Options considered
1. **Design for the cluster from day one:** avoids rework, but delays any working software and risks designing blind.
2. **Single node first, cluster later:** working software early, S3 correctness proven before distribution adds complexity.

## Decision
Phases 0-4 deliver a solid single node. Cluster work starts at Phase 5. The layer boundaries in [architecture](../02-architecture.md) keep the cluster addable.

## Why
Most S3 compatibility bugs are independent of clustering. Fixing them on one node is far cheaper than debugging them across several. A working single node is also useful on its own.

## Consequences
- Update 2026-12-02: the 3-node full-replication model is in [0011](0011-cluster-full-replication-first.md); the durability rule is in [0012](0012-durability-iron-rule.md).
- Some rework in Phase 5 (metadata especially).
- Discipline needed: interfaces between layers must stay clean.

## Revisit when
Requirements demand high availability before the single node is finished.
