# ADR-001: Framework stack on alpha releases

**Status:** Accepted
**Date:** 2026-07-24
**Deciders:** @Jesse Molina

## Context

pigskin depends on the mentaurolabs `go-*` framework family for process lifecycle, HTTP servers, telemetry, configuration, and postgres access. The org is mid-refactor: `go-web` previously owned the process lifecycle (`web.Engine`), but that responsibility has been extracted to a new sibling package `go-app` (see MentauroLabs/go-web#25 closure comment). The latest tags across the family include prereleases:

- `go-app` v0.1.0-alpha.2 (only alphas exist)
- `go-web` v0.4.0-alpha.2 (Engine removed; stable v0.3.3 still has Engine)
- `go-telemetry` v0.3.0-alpha.2 (value-taking boolean builders per MentauroLabs/go-telemetry#6 / PR#7; alpha.1 added `Close` to satisfy `app.Closer`; stable v0.2.0 predates both)
- `go-config` v0.1.0 (stable)
- `go-data` v0.1.0 (stable)

pigskin's v0.1.0 target is a draft-season MVP with no scheduled work (POST-only trigger). Choosing between the stable stack (go-web v0.3.3, no go-app) and the alpha stack forces a call now.

## Decision

Adopt the latest tags across the framework family, including prereleases:

```
go-app        v0.1.0-alpha.2
go-web        v0.4.0-alpha.2
go-telemetry  v0.3.0-alpha.2
go-config     v0.1.0
go-data       v0.1.0
```

Pin exact tags in `go.mod` — no minor-version drift. Upgrades are manual, deliberate, and branch-tested before landing on main. Framework-version changes require an entry in `docs/frameworks.md` and, for major bumps, a follow-up ADR.

## Consequences

- **No framework migration debt in v0.2.0** — we are already on the target architecture (`app.Manager` + `Runnable` are available for the scheduled sync coming in v0.2).
- **`app.AddCloser(provider)` works out of the box** because go-telemetry v0.3.0-alpha.1 satisfies the `Closer` interface via structural typing.
- **Alpha volatility risk during v0.1.0 build window** — mitigated by pinning exact tags and doing manual upgrades only.
- **Reference services in the org are still on v0.3.x go-web** — we cannot copy their `main.go` verbatim; must build against the go-app quick-example pattern.

## Alternatives Considered

- **Stable-only stack** (go-web v0.3.3 + go-telemetry v0.2.0, no go-app). Rejected because go-web v0.3.x will be superseded once services migrate; we would owe a full framework migration in v0.2. The migration debt exceeds the alpha volatility risk.
- **Hybrid** (stable go-web v0.3.3 with early adoption of go-app). Rejected — go-web v0.4 depends on go-app; the two must be adopted together.

## References

- MentauroLabs/go-web#25 (closed — closure comment documents the Engine → go-app extraction)
- MentauroLabs/dot-claude#31 (open — internal/app → internal/biz rename; adopt when merged)
- `.claude/memory/plans/v0-1-0.md` — the plan that anchors this decision
