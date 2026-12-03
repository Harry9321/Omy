# Changelog
Newest first. One line per notable change, with the reason when it is not obvious.

## 2026-12-03
- **Phase 1 complete** (CI green). Phase 2 starts next session.
- Phase 1 code: object metadata (put/get/delete/list), blob storage (`internal/storage`), S3 handlers and XML (`internal/api`) with the `Metadata` interface, `omy` wired to SQLite and disk. Verified with aws-cli and boto3; added `scripts/smoke.py`.
- Duplicate-bucket detection now uses the driver's typed error code instead of matching text. ADR 0003 updated: the metadata interface is defined by the API layer when handlers land.
- ADR 0018: `modernc.org/sqlite`. Added `internal/metadata` with the schema and bucket operations, with tests.
- **Phase 0 complete.** ADR 0017: XML for the S3 API. Phase 1 started.
- Supported-operations list reviewed: added CopyObject (Phase 3), split Range/conditional GET into Phase 3, added common error codes incl. NotImplemented for unlisted operations.
- Recorded the owner's reason for building from scratch: learning Go through a real project (ADR 0001, 0010, overview).
- Project named **Omy** ([0016](decisions/0016-project-name-omy.md)): module `github.com/Harry9321/Omy`, binary `omy`, CLI `omyctl`; renamed from `s3store`/`s3ctl`. Git repo initialised.
- Decisions: CI on GitHub Actions; compat test clients are aws-cli and boto3 only (rclone and Ceph s3-tests dropped for now). Added CLAUDE.md with project rules (no AI co-author). Local git identity set.
- Phase 0 code: `go mod init s3store`, YAML config loader with tests, `/healthz` server, `cmd/s3store` entrypoint, Makefile, `.golangci.yml`, GitHub Actions CI, `.gitignore`, `configs/example.yaml`.
- Fixed `.vscode/setting.json` typo (renamed to `settings.json`) and added Go to PATH for the VS Code terminal.

## 2026-12-02
- Compared the original Python plan with the Go docs and merged the best of both.
- Archived the Python plan as [archive/python-plan.md](archive/python-plan.md).
- New decisions 0010-0015: Python to Go, 3-node full replication first, durability iron rule, small objects in SQLite, owners/scopes/encrypted keys, `omyctl` admin CLI.
- Decision 0008 marked partially superseded (partitioning and rebalancing now optional Phase 7). Small "Update" notes added to 0002, 0004, 0006, 0007.
- Roadmap revised: Phase 5 Raft + replicated metadata, Phase 6 side-channel durability and rebuild, Phase 7 optional rebalancing.
- Added [05-supported-operations.md](05-supported-operations.md) (draft Phase 0 scope list).

## 2026-11-28
- Project folder renamed from `mutli_agent_customer_support_platform` to `s3_object_store` (the old name was unrelated to this project; the folder was empty).
- Created repo skeleton and the `docs/` folder: overview, architecture, roadmap, glossary, decisions 0001-0009, phase files.
- Phase 0 started. No code yet. Go is not installed on the dev machine; install it before Phase 0 coding.
