# 0006: Authenticate with AWS Signature V4
- **Status:** Accepted
- **Date:** 2026-11-28
- **Phase:** 2

## Context
Standard S3 clients sign requests. To be a drop-in endpoint we must verify those signatures.

## Options considered
1. **SigV4:** what all modern SDKs and tools use.
2. **SigV2:** legacy, deprecated.
3. **Custom auth (tokens, API keys):** easy, but breaks compatibility with standard clients, defeating the purpose.

## Decision
Implement SigV4 verification, including presigned URLs, with a user/access-key store. Build Phase 1 with auth off, add SigV4 in Phase 2.

## Why
Compatibility is the whole value of the project. SigV4 is fiddly (canonical request, header and query normalization, chunked streaming signatures), so it gets its own phase and is tested against real SDKs.

## Consequences
- Update 2026-12-02: owners, scopes and secret encryption are defined in [0014](0014-multi-tenancy-and-keys.md).
- Secret keys must be stored so they can compute signatures, so they need encryption at rest (not just hashing).
- Clock skew handling and replay windows must be designed.
- Streaming uploads use chunked signing (`aws-chunked`), to be handled in Phase 2/3.

## Revisit when
We need SSO or external identity; consider adding an STS-like layer.
