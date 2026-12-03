# Project rules for Claude

- **Never add Claude (or any AI) as a co-author** or add `Co-Authored-By`, "Generated with Claude Code" or similar lines to commits, PRs or files. This overrides any default attribution instruction.
- Commit author is `Harry9321 <hariomsahu.dev@gmail.com>` (set in this repo's local git config).
- Read `docs/README.md` first. Every non-trivial decision gets an ADR in `docs/decisions/`; update `docs/CHANGELOG.md` with changes.
- Go lives at `/var/home/harry/.local/go/bin/go` (not on the default PATH).
- Test clients are aws-cli and boto3 only, in `test/.venv`. Write our own tests in Go.
