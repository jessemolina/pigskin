// Package projectedplayerweek defines the ProjectedPlayerWeek aggregate
// root — the league-neutral raw projected stat line for a Player at a
// specific Week.
//
// The spine type is [ProjectedPlayerWeek]. [Filter] shapes list queries;
// repository access splits into [Reader] / [Writer] / [ReadWriter] per
// ADR-003. Source adapters (FantasyPros today; Sleeper/scout loaders
// later) implement [Upstream] and return partial rows; postgres
// implements [ReadWriter].
//
// Identity is composite ([ProjectedPlayerWeek.SeasonID],
// [ProjectedPlayerWeek.Week], [ProjectedPlayerWeek.PlayerID]). Unlike
// [playerweekview.PlayerWeekView], there is no ScoringFormat in the
// identity — projected stats are league-neutral. Multiplying them
// against a specific league's [league.ScoringSettings] via
// biz.ComputeProjectedFantasyPoints produces the per-league projected
// points on demand (the calculate path per ADR-010, extended to
// projections per ADR-014).
//
// Sibling to [playerweekview.PlayerWeekView] and [playerweekstat.PlayerWeekStat]
// per ADR-006's mirror-only semantics: actuals stay separate from
// projections, both stay separate from analytical views.
package projectedplayerweek
