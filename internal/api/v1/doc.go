// Package v1 exposes pigskin's public read-side HTTP surface — the
// versioned JSON contract consumed by external clients (frontends,
// sibling services, MCP tooling).
//
// The spine construct is [NewService], which returns a
// go-web/rest.Service registering the v1 route group under /v1. The
// package holds one file per read entity: [leagues], [boards], plus
// [healthz] as a mount-check.
//
// # Versioning contract
//
// v1 is stable within the version — additive changes (new endpoints,
// new response fields) are safe; breaking changes wait for v2. Callers
// who cannot coordinate schema migrations with pigskin's release cycle
// depend on this promise.
//
// v1 is read-only by convention. Mutations continue to live under
// [internal/api/admin] (POST-only triggers, ADR-004). If v1 ever grows
// a mutation surface, that shift needs its own ADR.
//
// # Layer discipline
//
// v1 handlers import [internal/biz] only — they never touch
// [internal/data] or [internal/domain] repositories directly. Reads
// always go through the canonical-store Registry per ADR-013. Source
// Upstreams are the sync-side concern; v1 sees only what has been
// synced.
//
// # Package Layout
//
//	doc.go       — this file
//	router.go    — NewService + route registration
//	healthz.go   — GET /v1/healthz (liveness signal)
//	leagues.go   — GET /v1/leagues, GET /v1/leagues/:id
//	boards.go    — GET /v1/boards/:scope (JSON board)
package v1
