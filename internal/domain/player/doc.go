// Package player defines the Player aggregate root — a real NFL player
// as mirrored from the source platform.
//
// The spine type is [Player]. Value objects [Position], [NFLTeam], and
// [InjuryStatus] carry typed enum semantics; [Filter] shapes list queries.
// Repository access splits into [Reader] / [Writer] / [ReadWriter] per
// ADR-003 — Yahoo implements Reader only (mirror-only per ADR-006);
// postgres implements ReadWriter.
//
// Identity is source-anchored per ADR-005: [Player.ID] is the source's
// stable key (e.g., "nfl.p.32671" from Yahoo) for v0.1.0. A synthetic ID
// + PlayerAlias table lands in v0.2 when the second source arrives.
package player
