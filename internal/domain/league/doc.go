// Package league defines the League aggregate root — a private
// competition under agreed rules, scoped to a Season, mirrored from a
// source platform.
//
// The spine type is [League]. Two entities live within — [Team] and
// [LeagueSettings] — reached only through the root per aggregate boundary
// rule. Value objects [ScoringSettings], [RosterConfig], [Source], and
// [DraftStatus] carry typed semantics. Repository access splits into
// [Reader] / [Writer] / [ReadWriter] per ADR-003.
//
// Identity is source-anchored ([League.ID] equals the source's external
// key, e.g., "449.l.12345"). Uniqueness across sources is enforced by
// (source, id) at the schema level.
package league
