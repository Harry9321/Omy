# Phase 1: Single-node core
**Status:** code complete, awaiting CI and owner sign-off (started 2026-12-03)

## Goal
`aws s3 mb/cp/ls/rm` work against Omy on one node, with auth off.

## Scope / tasks
- [x] Choose the SQLite driver: `modernc.org/sqlite` ([0018](../decisions/0018-sqlite-driver-modernc.md))
- [x] Metadata store in `internal/metadata` with `owner_id` in the schema (concrete type; extract an interface in Phase 5)
- [x] Buckets: create, delete (only if empty), head, list, location (store and HTTP)
- [x] Objects: put, get, head, delete; small objects (up to 256 KiB) inline in SQLite, large ones as files ([0013](../decisions/0013-small-objects-inline-in-sqlite.md))
- [x] Atomic writes: temp file, fsync, rename ([0005](../decisions/0005-atomic-writes.md))
- [x] ListObjectsV2 and v1 (prefix, delimiter, pagination, `encoding-type=url`)
- [x] S3 XML responses and error codes ([0017](../decisions/0017-xml-for-s3-api.md))
- [x] Go tests plus real aws-cli and boto3 checks ([scripts/smoke.py](../../scripts/smoke.py))

## Out of scope
Auth (Phase 2), multipart, ranges and conditionals, CopyObject, multi-delete (Phase 3).

## Decisions made
[0017](../decisions/0017-xml-for-s3-api.md), [0018](../decisions/0018-sqlite-driver-modernc.md). The `Metadata` interface lives in `internal/api` and is satisfied by `metadata.Store` (ADR 0003 update).

## Outcome
`aws s3 mb/cp/ls/rm/rb` and boto3 (put, get with Range, list with pagination, delete) work against Omy. A 5 MB random file round-trips byte-for-byte. Small objects are stored in SQLite, large ones as fsynced, renamed files; overwrite and delete remove the old file.

## Known gaps (deliberate, see roadmap)
- No auth; everything belongs to the owner `default` (Phase 2).
- aws-chunked bodies are decoded but chunk signatures and trailing checksums are not verified (Phase 2).
- User metadata (`x-amz-meta-*`) and `Content-MD5` are not stored/verified (Phase 3).
- Crash between writing a blob and committing its row leaves an orphan file; cleanup is Phase 4.
- Listing skips keys under a returned common prefix by scanning (see the `shortcut:` note in `internal/metadata/objects.go`).

## Lessons learned
- Newer aws-cli/boto3 send bodies in aws-chunked form even over plain HTTP; Go's `httputil.NewChunkedReader` already parses it, so no custom decoder was needed.
- `http.ServeMux` cleans `//` and `..` out of paths, which would corrupt object keys; routing by hand avoids it.
- `http.ServeContent` gives Range, conditional GET and HEAD for free once ETag and content type are set.
- Clients ask for `encoding-type=url` on listings and decode keys, so listings must URL-encode keys.
