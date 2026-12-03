# Phase 1: Single-node core
**Status:** in progress (started 2026-12-03)

## Goal
`aws s3 mb/cp/ls/rm` work against Omy on one node, with auth off.

## Scope / tasks
- [x] Choose the SQLite driver: `modernc.org/sqlite` ([0018](../decisions/0018-sqlite-driver-modernc.md))
- [x] Metadata store in `internal/metadata` with `owner_id` in the schema (concrete type; extract an interface in Phase 5)
- [x] Buckets in the metadata store: create, get, list, delete-if-empty (HTTP handlers still to do)
- [ ] Objects: put, get, head, delete; small objects (up to 256 KiB) inline in SQLite, large ones as files ([0013](../decisions/0013-small-objects-inline-in-sqlite.md))
- [ ] Atomic writes: temp file, fsync, rename ([0005](../decisions/0005-atomic-writes.md))
- [ ] ListObjectsV2 and v1 (prefix, delimiter, pagination)
- [ ] S3 XML responses and error codes ([0017](../decisions/0017-xml-for-s3-api.md))
- [ ] Go tests plus a manual aws-cli and boto3 check

## Out of scope
Auth (Phase 2), multipart, ranges and conditionals, CopyObject, multi-delete (Phase 3).

## Decisions made
_To fill._

## Outcome
_To fill when done._

## Lessons learned
_To fill when done._
