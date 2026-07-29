// Package fantasypros translates FantasyPros wire responses (via
// pkg/fantasypros) into pigskin domain aggregates. It is the anti-
// corruption seam per ADR-002 — the only place in the codebase that
// imports both the FantasyPros wire types and the pigskin domain.
//
// Per ADR-013 the readers here implement [player.Upstream] and
// [playerweekview.Upstream] — List-only source-adapter interfaces —
// rather than the canonical-store [Reader].
//
// # Model
//
// A [Resolver] owns the alias-table interaction (`player_source_ids`).
// Each Upstream — [PlayerReader], [PlayerWeekViewReader] — takes a
// FantasyPros wire client and a Resolver, walks the appropriate
// endpoint(s), and returns partial domain values with canonical UUIDs
// filled in. Biz merges the partials per ADR-007 §5.
//
// # Endpoint sequence per ADR-012 §4
//
// consensus-rankings runs first — it is the only endpoint that
// denormalizes cross-source aliases (Yahoo, CBS, SportRadar). Bootstrap
// happens as a side effect of the rankings pass, so subsequent
// endpoints (projections, /players) can rely on canonical UUIDs already
// being resolvable via the alias table.
//
// # Package Layout
//
//	internal/data/fantasypros/
//	├── doc.go
//	├── resolvers.go       Resolver — player_source_ids interaction
//	├── translate.go       Wire → domain value-object helpers
//	├── player.go          PlayerReader (player.Upstream)
//	└── playerweekview.go  PlayerWeekViewReader (playerweekview.Upstream)
package fantasypros
