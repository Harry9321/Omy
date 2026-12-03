# 0010: Switch from Python to Go (supersedes the Python plan)
- **Status:** Accepted
- **Date:** 2026-12-02
- **Phase:** all

## Context
The project was first planned in Python 3.12 (asyncio, aiohttp, `aioraft`); see [archive/python-plan.md](../archive/python-plan.md). Before any code was written, the owner moved to Go ([0002](0002-language-go.md)). That plan was never recorded as a decision, so this ADR closes the gap.

## Options considered
1. **Stay on Python:** asyncio is workable, but `aioraft` is young (the plan itself had a "risk gate" spike and a custom-Raft fallback), GIL and GC limit streaming throughput, and deployment needs a Python runtime or container.
2. **Go:** mature Raft libraries (hashicorp/raft, etcd), single static binary, strong stdlib for HTTP and crypto, goroutines suit streaming.

## Decision
Go. The Python plan is archived, not deleted. We keep its design ideas where they are better than the earlier Go docs (see Consequences).

## Why
The owner has just learned Go and wants hands-on practice in it ([0001](0001-build-from-scratch.md)); the project is also a better fit for Go technically: removes the biggest Python risk (immature Raft library), simpler deployment, better streaming and concurrency.

## Consequences
Ideas carried over from the Python plan, each with its own ADR:
- [0011](0011-cluster-full-replication-first.md): 3-node full replication before any partitioning
- [0012](0012-durability-iron-rule.md): visibility implies durability, part state machine
- [0013](0013-small-objects-inline-in-sqlite.md): small objects stored in SQLite
- [0014](0014-multi-tenancy-and-keys.md): owners, scopes, encrypted secrets
- [0015](0015-admin-cli.md): admin CLI
Ideas kept from the earlier Go docs: Ceph s3-tests ([0009](0009-compat-testing.md)), presigned URLs and TLS in Phase 2, a fixed supported-operations list.

## Revisit when
Never expected. If Go proves wrong, write a new ADR.
