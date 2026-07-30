// Package league defines the League aggregate root — a private
// competition under agreed rules, scoped to a Season.
//
// The spine type is [League]. Two entities live within — [Team] and
// [LeagueSettings] — reached only through the root per aggregate boundary
// rule. Value objects [ScoringSettings] (with [Bracket] for
// yardage-threshold and points-allowed tables), [RosterConfig], and
// [DraftStatus] carry typed semantics. Canonical-store access splits into
// [Reader] / [Writer] / [ReadWriter] per ADR-003; source adapters
// implement [Upstream] per ADR-013.
//
// Identity ([League.ID], [Team.ID]) is a pigskin-owned synthetic UUID per
// ADR-007. Source-native keys (Yahoo league keys, manual-import ids, etc.)
// live in the league_source_ids alias table and are resolved by adapters
// in internal/data/{source}/; the domain carries no source concept.
package league
