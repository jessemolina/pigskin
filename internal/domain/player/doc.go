// Package player defines the Player aggregate root — a real NFL player,
// modeled cross-league and cross-source.
//
// The spine type is [Player]. Value objects [Position], [NFLTeam], and
// [InjuryStatus] carry typed enum semantics; [Filter] shapes list queries.
// Repository access splits into [Reader] / [Writer] / [ReadWriter] per
// ADR-003 — source adapters implement Reader (mirror-only per ADR-006);
// postgres implements ReadWriter.
//
// Identity is a pigskin-owned synthetic UUID per ADR-007 (supersedes
// ADR-005). Source-native identifiers live in the player_source_ids
// alias table and are resolved by adapters in internal/data/{source}/;
// the domain layer never sees them.
package player
