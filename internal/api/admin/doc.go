// Package admin exposes operator-only HTTP handlers — the POST-triggered
// sync surface for v0.1.0 per ADR-004. All routes are unauthenticated;
// they are intended to be reachable only from the operator's local
// network (no public exposure).
//
// Admin is unversioned by design: the operator owns every call, so
// breaking changes are cheap. Consumer-facing read endpoints live
// under [internal/api/v1] — that surface carries the versioning
// contract.
//
// Routes:
//
//   - POST /admin/sync           — invokes [biz.SyncService.SyncAll]
//     (leagues + players + player-week views); returns per-aggregate
//     counts and duration.
//   - POST /admin/sync/leagues   — invokes [biz.SyncService.SyncLeagues]
//     in isolation; fast path for iterating on configs/scoring/*.yaml
//     without paying the FantasyPros sync cost.
//   - GET  /admin/board.csv      — printable draftprep board.
package admin
