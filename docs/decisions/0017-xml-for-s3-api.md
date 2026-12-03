# 0017: Use XML for the S3 API
- **Status:** Accepted (owner's decision)
- **Date:** 2026-12-03
- **Phase:** 1

## Context
S3 requests and responses (listings, errors, DeleteObjects, CompleteMultipartUpload) use XML. JSON was considered as a more modern format.

## Options considered
1. **JSON:** simpler, but aws-cli, boto3 and every S3 SDK expect XML and would fail to parse it.
2. **XML:** required for compatibility; Go's standard `encoding/xml` handles it with no dependency.

## Decision
XML for everything on the S3 API. The format of any future admin or internal endpoints is decided when they are built (Phase 2 onward).

## Why
Compatibility with S3 clients is the point of the project ([0006](0006-auth-sigv4.md), [0009](0009-compat-testing.md)).

## Consequences
S3 response and request types live in `internal/api` using `encoding/xml`. Keys with unusual characters need careful escaping and tests.

## Revisit when
Never for the S3 API. Admin endpoints are open.
