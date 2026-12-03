# 0015: Admin through a CLI (`omyctl`), using the S3 API plus node-token endpoints
- **Status:** Accepted
- **Date:** 2026-12-02
- **Phase:** 2 (owners and keys), 5-6 (cluster commands)

## Decision
A second binary, `omyctl`. Day-2 commands (owners, keys, buckets, objects) sign requests with an admin key. Cluster commands (init, join, status, repair) talk to internal ports with a pre-shared node token. A web console stays Phase 7.

## Why
Operators need to bootstrap and inspect without a UI, and without a separate auth system.

## Consequences
Internal ports (Raft, replication) must be bound to the cluster network and require the node token. Named `omyctl` per [0016](0016-project-name-omy.md) (the Python plan called it `bsctl`).

## Revisit when
A console or API for admin is built.
