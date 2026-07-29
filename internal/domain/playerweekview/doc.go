// Package playerweekview defines the PlayerWeekView aggregate root — the
// cross-league analytical view of a Player at a specific Week under a
// specific ScoringFormat.
//
// The spine type is [PlayerWeekView]. Value objects [ScoringFormat],
// [Tier], and [Grade] carry typed enum semantics; [Filter] shapes list
// queries. Repository access splits into [Reader] / [Writer] /
// [ReadWriter] per ADR-003 — source adapters (FantasyPros, Sleeper,
// scout loaders) implement Reader as partial contributions; postgres
// implements ReadWriter.
//
// Identity is composite ([PlayerWeekView.SeasonID],
// [PlayerWeekView.Week], [PlayerWeekView.PlayerID],
// [PlayerWeekView.ScoringFormat]). Week=0 holds the preseason/draft
// snapshot; weeks 1..22 hold in-season snapshots. Historical weeks are
// never deleted — the aggregate is history-preserving.
//
// PlayerWeekView is the canonical multi-source composable aggregate per
// ADR-007 §5: adapters return partial values populated only with the
// fields their source knows, biz merges by priority config, and a single
// Writer call persists each (season, week, player, scoring_format) row.
//
// Introduced by ADR-011 (supersedes ADR-007 §6's DraftProfile).
package playerweekview
