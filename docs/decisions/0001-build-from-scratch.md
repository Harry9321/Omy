# 0001: Build from scratch instead of adopting an existing store
- **Status:** Accepted (owner's decision)
- **Date:** 2026-11-28
- **Phase:** all

## Context
We need S3-compatible storage hosted inside our own network. Mature self-hosted options exist.

## Options considered
1. **SeaweedFS** (Apache-2.0): scales well, handles many small files, has an S3 gateway. Was the recommended off-the-shelf choice.
2. **MinIO:** most familiar, but in 2025 the community edition lost features and prebuilt images and moved toward maintenance mode; AGPL license matters for some organizations.
3. **Garage:** very lightweight, suited to small teams on 3+ nodes.
4. **Ceph RGW:** powerful and resilient but heavy; needs several nodes and an ops team.
5. **RustFS:** newer MinIO-style alternative; young, maturity unknown.
6. **Build our own.**

## Decision
Build our own (option 6).

## Why
The owner recently learned Go and wants a **project-level, hands-on practice** application. An object store is a good fit: it touches HTTP servers, streaming I/O, crypto (SigV4), embedded databases, crash safety, concurrency and later distributed consensus.

> Reason (owner, 2026-12-03): learning Go by building a real project.

## Consequences
- Much more work: a single node is weeks to months; production-grade durability, security and performance take far longer. See [roadmap](../03-roadmap.md).
- We own every bug, including data-loss and security bugs.
- We gain full control of design and features, and the learning is the point: prefer the standard library and hand-written core logic over heavy frameworks, so the practice is real.
- Mitigation: phased delivery ([0007](0007-phased-delivery.md)) and heavy compatibility testing ([0009](0009-compat-testing.md)).

## Revisit when
- Omy is ever meant for real production data rather than learning. Then re-evaluate adopting SeaweedFS/Garage or a hybrid (our API layer over another store).
- Phase 6 (cluster durability) proves too costly or risky.
