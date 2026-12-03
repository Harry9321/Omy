# 0011: Cluster v1 is a 3-node fully replicated Raft cluster; partitioning deferred
- **Status:** Accepted. Partially supersedes [0008](0008-cluster-design-deferred.md).
- **Date:** 2026-12-02
- **Phase:** 5-7

## Context
0008 planned fixed partitions, consistent hashing and rebalancing. The Python plan used a much simpler model: 3 nodes, every node holds everything, Raft orders all metadata changes. They differ in what they scale.

## Options considered
1. **Partitioned placement + rebalancing (0008):** scales capacity beyond one node's disk, but rebalancing is the riskiest, most expensive part of the project.
2. **Full replication on 3 nodes:** gives redundancy and failover, not extra capacity. Capacity is one node's disk. Far simpler: no placement, no rebalancing; a replaced node rebuilds from a snapshot plus a blob diff.

## Decision
Build option 2 first (Phases 5-6). Keep 0008's partition/rebalancing design as an optional Phase 7 item, started only if capacity demands it.
Raft (hashicorp/raft) orders metadata ops, with a deterministic state machine applying them to local SQLite. Writes go to the leader; followers reply `307` to the leader; reads are served locally.

## Why
Delivers high availability sooner with far less risk. Most users of a self-hosted store need redundancy before they need scale-out.

## Consequences
- "Horizontally scalable" is **not** claimed for v1: more nodes add copies, not capacity.
- 0008's "never delete before new copies are verified" rule still applies to node rebuild and any future rebalancing.
- Metadata moves from "SQLite on one node" to "SQLite as a local mirror of the Raft log". SQLite files never cross the wire; only ops and snapshots do.

## Revisit when
Data outgrows one node's disk (start Phase 7 partitioning), or a 3-node quorum is too small.
