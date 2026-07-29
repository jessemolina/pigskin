// Package admin exposes operator-only HTTP handlers — the POST-triggered
// sync surface for v0.1.0 per ADR-004. All routes are unauthenticated;
// they are intended to be reachable only from the operator's local
// network (no public exposure).
//
// The single v0.1.0 route is `POST /admin/sync`. It invokes
// [biz.SyncService.SyncAll] and returns a JSON body with the ingest
// counts and duration.
package admin
