# Phase 0: Foundations
**Status:** in progress (started 2026-11-28)

## Goal
Have a repo, tooling and written scope so Phase 1 can start without open questions.

## Scope / tasks
- [x] Repo skeleton and docs structure
- [x] Install Go and verify the toolchain (Go 1.27.4 at ~/.local/go, configured in .vscode/settings.json)
- [x] `go mod init` (module `github.com/Harry9321/Omy`), CI workflow, golangci-lint config, YAML config (`internal/config`)
- [x] Reviewed and fixed the **supported S3 operations and error codes** list: [05-supported-operations.md](../05-supported-operations.md) (prevents scope creep)
- [x] Compare the old Python plan with the Go docs; record changes (ADRs 0010-0015, roadmap revised)
- [x] Owner's reason recorded in [0001](../decisions/0001-build-from-scratch.md) (learning Go); [0010](../decisions/0010-switch-python-to-go.md) updated
- [x] Install test tools: aws-cli and boto3 in test/.venv (rclone and Ceph s3-tests dropped for now)
- [x] "hello" HTTP server (`/healthz`) builds, tests pass locally; CI workflow written but not yet run (no remote)

## Out of scope
Any real S3 behavior (Phase 1).

## Decisions made
[0001](../decisions/0001-build-from-scratch.md) to [0015](../decisions/0015-admin-cli.md)

## Outcome
_To fill when done._

## Lessons learned
_To fill when done._
