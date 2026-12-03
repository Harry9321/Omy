# 0002: Use Go
- **Status:** Accepted (see also [0010](0010-switch-python-to-go.md))
- **Date:** 2026-11-28
- **Phase:** 0

## Context
We need a language for a network server doing HTTP, concurrent I/O, crypto (SigV4) and later clustering.

## Options considered
1. **Go:** strong standard-library HTTP server and crypto, goroutines suit many concurrent connections, builds to one static binary, excellent ecosystem for this domain (hashicorp/raft, etcd, bbolt, BadgerDB). Fast to write and easy to deploy, including air-gapped.
2. **Rust:** better performance control and memory safety, but slower development and a steeper learning curve for a project that is already large.
3. **Python/Node:** fast to prototype, but weaker for high-throughput streaming and single-binary deployment.

## Decision
Go.

## Why
Best fit for a network service with one-binary deployment and ready-made building blocks for the cluster phase. Rust was the close second; productivity won.

## Consequences
- Need the Go toolchain installed (not present on the dev machine as of 2026-11-28).
- GC pauses are acceptable for this workload; large objects must be streamed, not buffered.

## Revisit when
Profiling shows GC or memory behavior is a real bottleneck we cannot fix in Go.
