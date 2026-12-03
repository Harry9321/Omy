# Omy

An S3-compatible object storage server, built from scratch in Go.

**Status:** Phases 0-1 done (single-node S3 core works with aws-cli and boto3); Phase 2 (auth) next. Skeleton server runs (`make run`, then `curl localhost:8000/healthz`); no S3 behavior yet.

## Start here
All project knowledge lives in [docs/](docs/README.md). If you are returning after a long break, read in this order:
1. [docs/01-overview.md](docs/01-overview.md): what, why, when, how
2. [docs/02-architecture.md](docs/02-architecture.md): how the system is shaped
3. [docs/decisions/](docs/decisions/README.md): every major decision and the reasoning
4. [docs/03-roadmap.md](docs/03-roadmap.md): the phases and where we are
5. [docs/CHANGELOG.md](docs/CHANGELOG.md): what changed and when

## Repo structure
```
omy/
├── README.md
├── docs/                  all project documentation (see docs/README.md)
│   ├── 01-overview.md
│   ├── 02-architecture.md
│   ├── 03-roadmap.md
│   ├── 04-glossary.md
│   ├── 05-supported-operations.md
│   ├── archive/           superseded material (original Python plan)
│   ├── CHANGELOG.md
│   ├── decisions/         one file per decision (ADRs)
│   └── phases/            one file per phase: goal, scope, outcome
├── cmd/omy/           main entrypoint (the server binary)
├── cmd/omyctl/             admin CLI (Phase 2+)
├── internal/
│   ├── api/               HTTP handlers, S3 XML, error codes
│   ├── auth/              SigV4 verification, users, keys, policies
│   ├── metadata/          buckets, keys, sizes, ETags (SQLite)
│   ├── storage/           object bytes on disk, atomic writes, scrubber
│   └── cluster/           Raft, state machine, replication, rebuild (Phase 5+)
├── configs/               example config files
├── scripts/               helper scripts (compat tests, dev setup)
└── test/                  integration and compatibility tests
```
