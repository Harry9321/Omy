# Documentation index

Rule: **every non-trivial decision gets a file in `decisions/`, and every phase gets a file in `phases/`.** Update `CHANGELOG.md` whenever something changes. Docs are part of the work, not an afterthought.

| File | Answers |
|---|---|
| [01-overview.md](01-overview.md) | What are we building, why, when, how |
| [02-architecture.md](02-architecture.md) | Components, data layout, request flow |
| [03-roadmap.md](03-roadmap.md) | Phases, estimates, risks, current status |
| [04-glossary.md](04-glossary.md) | Terms (rebalancing, vnode, quorum, ...) |
| [05-supported-operations.md](05-supported-operations.md) | The S3 operations and errors in scope |
| [archive/](archive/README.md) | Superseded material (original Python plan) |
| [decisions/](decisions/README.md) | Each decision: context, options, choice, why, consequences |
| [phases/](phases/README.md) | Per-phase plan and outcome |
| [CHANGELOG.md](CHANGELOG.md) | Dated history of changes |

## How to keep these docs useful
- Write the **why**, not just the what. Code shows what; only docs hold the reasoning.
- Never delete an old decision. If it changes, add a new one that supersedes it and mark the old one "Superseded by".
- Record rejected options too. They stop you re-debating the same thing.
