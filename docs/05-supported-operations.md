# Supported S3 operations (draft scope, Phase 0 to finalize)

Derived from the archived Python plan. Anything not listed is out of scope until added here.

| Area | Operation | Phase |
|---|---|---|
| Bucket | CreateBucket `PUT /{b}`, DeleteBucket (only if empty), HeadBucket, GetBucketLocation `?location` | 1 |
| Listing | ListObjectsV2 (`list-type=2`, prefix, delimiter, continuation-token, max-keys), ListObjects v1, list buckets `GET /` | 1 |
| Object | PutObject, GetObject (Range, If-Match, If-None-Match), HeadObject, DeleteObject | 1, 3 |
| Multi-delete | DeleteObjects `POST /{b}?delete` (used by `aws s3 rm`) | 3 |
| Multipart | Create, UploadPart (up to 5 GiB), Complete, Abort, ListParts, ListMultipartUploads | 3 |
| Auth | SigV4 header auth, UNSIGNED-PAYLOAD, streaming chunked payload, presigned URLs | 2 |

**Conventions:** all responses and errors are S3 XML; ETag is MD5 hex quoted, multipart ETag is `"{md5}-{n}"`; region in the credential scope is accepted as-is (default `us-east-1`).
**Errors:** NoSuchBucket, NoSuchKey, BucketNotEmpty, NoSuchUpload, PartNotFound, InvalidPart, AccessDenied, SignatureDoesNotMatch, EntityTooLarge, SlowDown, ServiceUnavailable (no quorum).
**Out of scope for now:** versioning, tagging, lifecycle, UploadPartCopy, quotas, object lock, SSE, erasure coding.
**Limits:** parts up to 5 GiB and 10,000 parts per upload (S3 limits), so the largest object is about 50 TB.
