# Decision log (ADRs)

One file per decision, numbered in order. Never delete; supersede instead.

| # | Decision | Status |
|---|---|---|
| [0001](0001-build-from-scratch.md) | Build from scratch instead of adopting an existing store | Accepted (reason: learning Go) |
| [0002](0002-language-go.md) | Use Go | Accepted |
| [0003](0003-metadata-sqlite.md) | SQLite for metadata (bbolt as alternative) | Accepted |
| [0004](0004-data-layout-uuid-sharded.md) | UUID-named files in sharded directories | Accepted |
| [0005](0005-atomic-writes.md) | Temp file, fsync, rename | Accepted |
| [0006](0006-auth-sigv4.md) | AWS Signature V4 authentication | Accepted |
| [0007](0007-phased-delivery.md) | Phased delivery, single node before cluster | Accepted |
| [0008](0008-cluster-design-deferred.md) | Cluster design: Raft + partitions, deferred to Phase 5-6 | Partially superseded by 0011 |
| [0009](0009-compat-testing.md) | Test against real clients and Ceph s3-tests | Accepted |
| [0010](0010-switch-python-to-go.md) | Switch from Python to Go; archive the Python plan | Accepted |
| [0011](0011-cluster-full-replication-first.md) | Cluster v1: 3-node full replication; partitioning deferred | Accepted |
| [0012](0012-durability-iron-rule.md) | Visibility implies durability; part state machine | Accepted |
| [0013](0013-small-objects-inline-in-sqlite.md) | Small objects (up to 256 KiB) inline in SQLite | Accepted, to measure |
| [0014](0014-multi-tenancy-and-keys.md) | Owners, scoped keys, encrypted secrets | Accepted |
| [0015](0015-admin-cli.md) | Admin via `omyctl` CLI | Accepted |
| [0016](0016-project-name-omy.md) | Project name: Omy (module, binary, CLI names) | Accepted |
| [0017](0017-xml-for-s3-api.md) | XML for the S3 API | Accepted |
| [0018](0018-sqlite-driver-modernc.md) | SQLite driver: `modernc.org/sqlite` (pure Go) | Accepted |

Template: [template.md](template.md)
