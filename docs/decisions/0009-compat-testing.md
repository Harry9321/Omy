# 0009: Test with real S3 clients and Ceph s3-tests
- **Status:** Accepted
- **Date:** 2026-11-28
- **Phase:** 0 onward

## Context
"S3-compatible" is easy to claim and hard to achieve. Subtle XML, header and error-code differences break real clients.

## Options considered
1. Write only our own unit tests: they encode our own misunderstandings.
2. **Test with real clients (aws-cli, boto3, rclone) and Ceph's s3-tests suite.**

## Decision
Use both from early on. Compatibility is judged by those tools, with the supported-operations list (Phase 0) defining what is in scope.

## Why
Independent, external verification of the behavior we claim.

## Consequences
- Need Python and the s3-tests environment set up in Phase 0.
- Track the s3-tests pass rate in the changelog or phase files.
- Some tests cover unsupported features; keep an explicit skip list with reasons.

## Revisit when
We find a client or workload the suite does not cover.
