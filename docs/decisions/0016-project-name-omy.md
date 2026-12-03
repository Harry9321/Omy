# 0016: Project name is Omy
- **Status:** Accepted
- **Date:** 2026-12-03
- **Phase:** 0

## Context
The project had a working folder name (`s3_object_store`) and placeholder names for the module (`s3store`) and CLI (`s3ctl`).

## Decision
The project is **Omy**. GitHub repo: `github.com/Harry9321/Omy`. Go module: `github.com/Harry9321/Omy`. Server binary: `omy` (`cmd/omy`). Admin CLI: `omyctl` (`cmd/omyctl`).

## Why
A short, unique name; doing the rename before more code exists keeps it cheap.

## Consequences
Old names (`s3store`, `s3ctl`, `s3_object_store`) appear only in historical changelog entries and the archived Python plan.

## Revisit when
Never expected.
