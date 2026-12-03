# 0008: Cluster design (Raft + partitions), deferred to Phase 5-6
- **Status:** Accepted as design intent only. **Partially superseded by [0011](0011-cluster-full-replication-first.md)** (cluster v1 is full replication; partitioning and rebalancing become optional Phase 7).
- **Date:** 2026-11-28
- **Phase:** 5-6

## Context
Multi-node needs: agreement on who owns what, placement, replication, failure handling, and rebalancing when nodes join or leave.

## Options considered
**Placement**
1. `hash(key) % N`: rejected; adding a node reshuffles almost all data.
2. **Consistent hashing with virtual nodes:** adding a node moves about 1/N of data, load spreads evenly.
3. **Fixed partitions mapped to nodes (Ceph PGs, Garage):** rebalancing moves whole partitions; easy to track and throttle.

**Cluster map consistency**
1. **Raft** (hashicorp/raft or etcd): proven; gives a consistent, versioned map.
2. Gossip: eventually consistent; harder to reason about for ownership.

**Durability**
1. 3x replication first (simple).
2. Reed-Solomon erasure coding later (less space, more complexity).

## Decision (intent)
Fixed partitions mapped to nodes (with consistent hashing or vnodes), cluster map managed by Raft, 3x replication first, erasure coding later.

Rebalancing rules: copy, verify checksum, update map, only then delete the old copy; throttle migration; during a move, write to both old and new owner; never delete before new copies are confirmed.

## Why
Matches how proven systems (Ceph, Garage) work, and the "never delete before verified" rule is the main protection against data loss.

## Consequences
Detailed design must be written when Phase 5 starts and will likely refine or supersede parts of this.

## Revisit when
Phase 5 begins.
