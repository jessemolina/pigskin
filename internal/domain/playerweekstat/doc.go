// Package playerweekstat defines the PlayerWeekStat aggregate root — the
// universal per-Player per-Week real-NFL stat line, league-agnostic.
//
// The spine type is [PlayerWeekStat]. Position-conditional stat fields
// (passing, rushing, receiving, kicking, defense/ST) hold the raw
// numbers a game produces; leagues never touch this aggregate. Repository
// access splits into [Reader] / [Writer] / [ReadWriter] per ADR-003 —
// source adapters (FantasyPros /player-points primary, Sleeper stats
// secondary) implement Reader; postgres implements ReadWriter.
//
// Identity is composite ([PlayerWeekStat.SeasonID],
// [PlayerWeekStat.Week], [PlayerWeekStat.PlayerID]). Week is 1..22 —
// there is no Week=0 for real-game stats, unlike the sibling
// PlayerWeekView aggregate.
//
// PlayerWeekStat is the foundation of the calculate path per ADR-010.
// biz.ComputeFantasyPoints combines a stat line with a
// League.ScoringSettings to produce per-league fantasy points, unlocking
// cross-league comparison of a single week's performance under
// different rulesets.
//
// v0.1.0 defines the aggregate shape and Writer plumbing; no data flows
// in until the in-season concerns land in v0.2 (v0.1.0 is preseason-only).
//
// Introduced by ADR-010.
package playerweekstat
