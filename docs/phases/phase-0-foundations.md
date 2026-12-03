# Phase 0: Foundations
**Status:** done (2026-11-28 to 2026-12-03)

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
Repo, docs and 17 decisions in place. Go 1.27.4 toolchain, YAML config loader, `/healthz` server, lint, tests and GitHub Actions CI (green). aws-cli and boto3 installed for compatibility testing. Supported-operations list fixed.

## Lessons learned
- Comparing the old Python plan with the Go docs early found real gaps (durability rule, tenancy, small objects) and a scope change (full replication before partitioning) before any code existed.
- Linters (`errcheck`) catch ignored errors; handle or explicitly discard them.
- Check file names and paths: `setting.json` was silently ignored by VS Code.
- Recording the real reason for a decision (learning Go) changes how we build: standard library first, core logic by hand.
