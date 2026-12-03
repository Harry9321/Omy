# 0014: Owners, scoped API keys, encrypted secrets
- **Status:** Accepted
- **Date:** 2026-12-02
- **Phase:** 1 (schema), 2 (enforcement)

## Context
[0006](0006-auth-sigv4.md) chose SigV4 but did not define who owns data or how secrets are stored.

## Decision
- Every API key belongs to an **owner**; buckets are bound to the creating owner. Owner is internal, never in S3 URLs.
- Key scopes: `r`, `w`, `admin` (admin may cross owners and manage keys). No anonymous access.
- Secrets are stored encrypted (AES-256-GCM) under a cluster key, because SigV4 needs the raw secret.
- Revocation is a normal state change (replicated in cluster mode).
- The schema carries `owner_id` from Phase 1 so no migration is needed in Phase 2.

## Why
Isolation between teams from the start is cheap in the schema and painful to retrofit.

## Consequences
Phase 2 also covers presigned URLs and TLS (kept from the earlier Go plan; the Python plan had deferred them). Bucket-level ACLs/policies beyond owner and scope remain Phase 2+ optional.

## Revisit when
We need SSO or an external identity provider.
