# ADR-004: POST as sole v0.1.0 trigger; sync not a Runnable

**Status:** Accepted
**Date:** 2026-07-24
**Deciders:** @Jesse Molina

## Context

`sync.Service.Run(ctx)` is the atomic operation that reads from Yahoo and writes to Postgres. Triggers for `Run` fall on an axis: manual (HTTP POST, CLI), scheduled (ticker, cron), reactive (event bus). See `.claude/memory/notes/trigger-axes-cheat-sheet.md` for the full taxonomy.

For v0.1.0 (draft-focused MVP, ~4-6 weeks to draft season), manual refresh is acceptable and dramatically reduces scope. `go-app.Runnable` is available as a first-class background-work primitive, but wiring a scheduler adds config surface (interval, jitter, leader election), lifecycle coordination, and observability surface we do not need yet.

## Decision

**POST `/admin/sync` is the sole v0.1.0 trigger.** `sync.Service` is a plain service, not wrapped in `app.Runnable`. The handler:

- Calls `sync.Service.Run(ctx)` synchronously; blocks until the sync completes.
- Returns 200 on success, 5xx on failure.
- Returns **409 Conflict** if a sync is already in flight (serialized via a mutex inside `sync.Service`).
- Requires bearer-token authentication (`PIGSKIN_ADMIN_TOKEN` env var).

No CLI subcommand, no in-process ticker, no K8s CronJob for v0.1.0.

## Consequences

- **Simpler v0.1.0** — no scheduler, no auth beyond a single bearer token, no async job semantics.
- **`app.Runnable` primitive is available and unused** — v0.2.0 migration is a small addition (wrap `sync.Service` in a `TickRunner`, register via `mgr.AddRunnable`), not a framework swap.
- **Handler timeouts must accommodate full sync duration** — a full Yahoo pull may take 30-90 seconds; HTTP infrastructure (load balancers, proxies) must be configured accordingly.
- **Concurrent triggers are gracefully rejected**, not queued — appropriate for manual refresh where the caller can retry.

## Alternatives Considered

- **CLI subcommand (`pigskin sync yahoo`) as primary trigger.** Rejected: HTTP surface is coming anyway for query endpoints; POST piggybacks on infrastructure we're building regardless.
- **In-process ticker via `app.Runnable`.** Deferred to v0.2.0. Adds scheduling semantics we don't need for manual refresh.
- **Async 202 + job-status endpoint.** Deferred to v0.2.0. Blocking is acceptable when the caller is a human triggering a 30-90 second job.
- **K8s CronJob invoking the CLI.** Deferred to v0.2.0. Adds deployment coupling (two deployments) without offsetting benefit for manual refresh.

## References

- `.claude/memory/notes/trigger-axes-cheat-sheet.md` — trigger taxonomy
- MentauroLabs/go-web#25 — historical context on `Runnable` primitive
- `docs/design/ontology.md` — sync order across aggregates
