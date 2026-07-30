package biz

import (
	"math"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
	"github.com/jessemolina/pigskin/pkg/analytics"
)

// ComputeFantasyPoints applies a league's [league.ScoringSettings] to a
// [playerweekstat.PlayerWeekStat] and returns the resulting fantasy
// points.
//
// Per ADR-010 this is arithmetic over mirrored data: pigskin owns
// neither the stats (aggregators) nor the rules (platform configs /
// hand-authored files). Only the multiplication is pigskin's.
//
// Rules are source-neutral value objects on the League aggregate,
// populated by any Upstream (file YAML today, Yahoo/ESPN when their
// adapters land). This function does not care where the rules came
// from — the seam that decouples "how do we get the rules" from "how
// do we apply them."
func ComputeFantasyPoints(stat *playerweekstat.PlayerWeekStat, scoring *league.ScoringSettings) float64 {
	if stat == nil || scoring == nil {
		return 0
	}

	pts := 0.0

	// Passing.
	pts += float64(stat.PassYards) * scoring.PointsPerPassYard
	pts += float64(stat.PassTDs) * scoring.PointsPerPassTD
	pts += float64(stat.PassInts) * scoring.PointsPerInt
	pts += pickBracket(scoring.PointsPerPassBonus, stat.PassYards)

	// Rushing.
	pts += float64(stat.RushYards) * scoring.PointsPerRushYard
	pts += float64(stat.RushTDs) * scoring.PointsPerRushTD
	pts += pickBracket(scoring.PointsPerRushBonus, stat.RushYards)

	// Receiving.
	pts += float64(stat.RecYards) * scoring.PointsPerRecYard
	pts += float64(stat.RecTDs) * scoring.PointsPerRecTD
	pts += float64(stat.Receptions) * scoring.PointsPerReception
	pts += pickBracket(scoring.PointsPerRecBonus, stat.RecYards)

	// Misc offense.
	pts += float64(stat.FumblesLost) * scoring.PointsPerFumbleLost
	pts += float64(stat.TwoPointConversions) * scoring.PointsPerTwoPointConversion

	// Kicking.
	pts += float64(stat.XPMade) * scoring.PointsPerXP
	pts += float64(stat.FGMade0to39) * scoring.PointsPerFGMade0to39
	pts += float64(stat.FGMade40to49) * scoring.PointsPerFGMade40to49
	pts += float64(stat.FGMade50Plus) * scoring.PointsPerFGMade50Plus

	// Defense / Special Teams.
	pts += float64(stat.Sacks) * scoring.PointsPerSack
	pts += float64(stat.Ints) * scoring.PointsPerDefInt
	pts += float64(stat.FumRec) * scoring.PointsPerFumRec
	pts += float64(stat.DefensiveTDs) * scoring.PointsPerDefensiveTD
	pts += float64(stat.Safeties) * scoring.PointsPerSafety
	// Points-allowed brackets only apply to defense rows — otherwise an
	// offensive player's zero PointsAllowed would trip the shutout bonus.
	if isDefensiveLine(stat) {
		pts += pickBracket(scoring.PointsAllowedBrackets, stat.PointsAllowed)
	}

	return pts
}

// pickBracket returns the Points for the highest-threshold bracket
// whose Threshold <= value; zero if no bracket matches. Semantics are
// "select-one" — points-allowed and yardage-bonus tables both work
// this way (Yahoo's 400/500/600 passing bonus escalates rather than
// stacks, per the 2026 config).
func pickBracket(brackets []league.Bracket, value int) float64 {
	var out float64
	var picked int
	for _, b := range brackets {
		if value >= b.Threshold && b.Threshold >= picked {
			out = b.Points
			picked = b.Threshold
		}
	}
	return out
}

// isDefensiveLine reports whether stat represents a defense/ST row. Any
// nonzero defensive counter — including YardsAllowed — is the tell.
// Offensive skill lines and kicker lines leave all of these at zero.
func isDefensiveLine(stat *playerweekstat.PlayerWeekStat) bool {
	return stat.Sacks > 0 ||
		stat.Ints > 0 ||
		stat.FumRec > 0 ||
		stat.DefensiveTDs > 0 ||
		stat.Safeties > 0 ||
		stat.YardsAllowed > 0
}

// ProjectionSource labels how a projected_points value was derived —
// exposed on the wire so board consumers can distinguish exact
// multiplication from approximation.
type ProjectionSource string

const (
	// ProjectionSourceComputed indicates the value came from exact
	// per-yard / per-TD multiplication with no approximation. A league
	// with no yardage brackets and no 40-yd flat awards falls here.
	ProjectionSourceComputed ProjectionSource = "computed"

	// ProjectionSourceEstimated indicates one or more approximation
	// steps fired: yardage-bracket interpolation between the source's
	// published buckets (issue #59) or position-averaged explosive-play
	// counts (issue #60).
	ProjectionSourceEstimated ProjectionSource = "estimated"
)

// ComputeProjectedFantasyPoints applies a league's [league.ScoringSettings]
// to a [projectedplayerweek.ProjectedPlayerWeek] and returns the expected
// fantasy points plus a source label indicating whether approximation
// was involved.
//
// Sibling to [ComputeFantasyPoints]: same arithmetic shape, float inputs
// throughout because projections are expected values (e.g., 4287.3
// passing yards). Reusing [ComputeFantasyPoints] with int-rounded fields
// would drop sub-yard fractions the projection carries.
//
// Bonus contributions:
//
//   - Yardage-bracket bonuses (Yahoo's 400+ pass, Tacos' 125+ rush, 145+
//     rec) come from [expectedYardageBonusPts], which scales
//     position-averaged "games per yard" rates by the player's total
//     category yardage, then interpolates via
//     [analytics.EstimateThresholdCrossings] to the league's bracket
//     threshold. FantasyPros publishes only season-total volumes, not
//     per-game distributions, so game counts are approximated from
//     historical NFL position averages.
//   - 40+ yard explosive-play flat awards come from
//     [expectedExplosivePlayBonusPts], which multiplies the league's
//     rates against a position-averaged event count.
//
// Both approximation paths flip the returned source to
// [ProjectionSourceEstimated]. Leagues with no bonus brackets and no
// 40-yd awards remain [ProjectionSourceComputed].
//
// Defense points-allowed brackets are skipped: FantasyPros publishes a
// 7-bucket distribution rather than a single points-allowed value that
// the bracket table wants. A follow-up may translate the bucket
// distribution to an expected-bonus contribution.
func ComputeProjectedFantasyPoints(
	pw *projectedplayerweek.ProjectedPlayerWeek,
	pos player.Position,
	scoring *league.ScoringSettings,
) (float64, ProjectionSource) {
	if pw == nil || scoring == nil {
		return 0, ProjectionSourceComputed
	}

	pts := 0.0
	source := ProjectionSourceComputed

	// Passing.
	pts += pw.PassYards * scoring.PointsPerPassYard
	pts += pw.PassTDs * scoring.PointsPerPassTD
	pts += pw.PassInts * scoring.PointsPerInt

	// Rushing.
	pts += pw.RushYards * scoring.PointsPerRushYard
	pts += pw.RushTDs * scoring.PointsPerRushTD

	// Receiving.
	pts += pw.RecYards * scoring.PointsPerRecYard
	pts += pw.RecTDs * scoring.PointsPerRecTD
	pts += pw.Receptions * scoring.PointsPerReception

	// Misc offense.
	pts += pw.Fumbles * scoring.PointsPerFumbleLost
	pts += pw.TwoPointConversions * scoring.PointsPerTwoPointConversion

	// Kicking — totals only; distance-split contributions collapse to
	// the mean of the three brackets, weighted by no data. For MVP we
	// use the 0-39 rate as a proxy (most FGs are short); if this shows
	// up as a material distortion, a distance-split projection aggregate
	// is the fix.
	pts += pw.FGMade * scoring.PointsPerFGMade0to39
	pts += pw.XPMade * scoring.PointsPerXP

	// Defense / Special Teams.
	pts += pw.Sacks * scoring.PointsPerSack
	pts += pw.Ints * scoring.PointsPerDefInt
	pts += pw.FumRec * scoring.PointsPerFumRec
	pts += pw.DefensiveTDs * scoring.PointsPerDefensiveTD
	pts += pw.Safeties * scoring.PointsPerSafety

	// Yardage-bracket bonuses (issue #59) — scale position-averaged rate
	// tables by the player's total yardage per category, then interpolate
	// to each bracket threshold.
	rates := positionYardageApprox[pos]
	if bonus := expectedYardageBonusPts(scoring.PointsPerPassBonus, rates.PassGamesPerYd, pw.PassYards); bonus != 0 {
		pts += bonus
		source = ProjectionSourceEstimated
	}
	if bonus := expectedYardageBonusPts(scoring.PointsPerRushBonus, rates.RushGamesPerYd, pw.RushYards); bonus != 0 {
		pts += bonus
		source = ProjectionSourceEstimated
	}
	if bonus := expectedYardageBonusPts(scoring.PointsPerRecBonus, rates.RecGamesPerYd, pw.RecYards); bonus != 0 {
		pts += bonus
		source = ProjectionSourceEstimated
	}

	// 40+ yard explosive-play flat awards (issue #60) — position-averaged
	// event counts per season.
	if bonus := expectedExplosivePlayBonusPts(pos, scoring); bonus != 0 {
		pts += bonus
		source = ProjectionSourceEstimated
	}

	// Guard against IEEE 754 noise on the wire boundary; annotators
	// downstream compare against real thresholds (tier breaks) that
	// won't survive residual e-16 tails.
	return math.Round(pts*1e6) / 1e6, source
}

// expectedYardageBonusPts sums the expected seasonal bonus contribution
// from a yardage-bracket table for one category (rushing / receiving /
// passing).
//
// rates carries the position-averaged "games per yard" factors at
// published thresholds (see [positionYardageApprox]). Multiplied by the
// player's total category yardage, these become estimated per-player
// game counts at the published thresholds. [analytics.EstimateThresholdCrossings]
// then interpolates to the league's bracket thresholds — a league that
// sets 150+ yd bracket instead of Tacos' 125+ works via the same code.
//
// This approach is HEURISTIC rather than sourced from projection data:
// FantasyPros publishes only season-total volumes, not per-game
// distributions, so game counts must be approximated. Rates are
// documented in [positionYardageApprox] with derivation notes;
// empirical calibration from historical NFL data is a future refinement.
//
// MVP simplification: for a multi-bracket table (e.g., [{125, 3}, {200, 5}]),
// this over-counts by estimated_games_at_higher × lower_bracket_points
// because bracket semantics are select-one per [pickBracket]. All
// active leagues today use single-threshold tables (Tacos: 125, 145, 400).
func expectedYardageBonusPts(brackets []league.Bracket, rates map[int]float64, totalYds float64) float64 {
	if len(brackets) == 0 || len(rates) == 0 || totalYds == 0 {
		return 0
	}
	scaled := make(map[int]float64, len(rates))
	for threshold, rate := range rates {
		scaled[threshold] = rate * totalYds
	}
	var total float64
	for _, b := range brackets {
		estimated := analytics.EstimateThresholdCrossings(scaled, b.Threshold)
		total += estimated * b.Points
	}
	return total
}

// positionYardageRates carries the "expected games per yard of total
// season volume" rate table per category, at published NFL-distribution
// thresholds (100/200 for rushing/receiving, 300/400 for passing).
// Interpretation: for a player projected at Y season-total yards in a
// category, expect (rate × Y) games at the threshold. Interpolated to
// arbitrary league bracket thresholds via [analytics.EstimateThresholdCrossings].
type positionYardageRates struct {
	PassGamesPerYd map[int]float64
	RushGamesPerYd map[int]float64
	RecGamesPerYd  map[int]float64
}

// positionYardageApprox is the position → per-category rate table used
// by the yardage-bonus approximation. Values are documented heuristics
// derived from top-N fantasy-relevant player averages:
//
//   - QB: ~5 games at 300+ pass yds and ~0.5 games at 400+ per season
//     against a position-avg ~4000 season pass yds.
//   - RB: ~5 games at 100+ rush yds and ~0.3 games at 200+ against
//     ~900 season rush yds.
//   - WR: ~4 games at 100+ rec yds and ~0.2 games at 200+ against
//     ~1000 season rec yds.
//   - TE: ~1.5 games at 100+ rec yds against ~800 season rec yds
//     (deep-threat TEs like Kelce exceed; blocking TEs never reach it).
//
// Rates are stable across ~5-year windows. Empirical calibration from
// nflverse historical distributions is a v0.2 refinement — file an ADR
// when the calibration source lands.
//
// K and DEF absent — offensive yardage bonuses don't apply.
var positionYardageApprox = map[player.Position]positionYardageRates{
	player.PositionQB: {
		PassGamesPerYd: map[int]float64{300: 0.00125, 400: 0.000125},
	},
	player.PositionRB: {
		RushGamesPerYd: map[int]float64{100: 0.00556, 200: 0.000333},
	},
	player.PositionWR: {
		RecGamesPerYd: map[int]float64{100: 0.004, 200: 0.0002},
	},
	player.PositionTE: {
		RecGamesPerYd: map[int]float64{100: 0.00188, 200: 0.00007},
	},
}

// explosivePlayCounts holds the per-season expected 40+ yd event count
// approximations by position. Values are documented heuristics derived
// from ~5-year historical position averages (top ~40 fantasy-relevant
// players per position). Refine via ADR when empirical calibration data
// lands; the aggregate + compute path stay unchanged.
type explosivePlayCounts struct {
	Pass40YdCompletions float64 // completions of 40+ yd (Yahoo Tacos: +1 each)
	Pass40YdTDs         float64
	Rush40YdPlays       float64 // 40+ yd runs (non-TD)
	Rush40YdTDs         float64
	Rec40YdPlays        float64 // 40+ yd receptions (non-TD)
	Rec40YdTDs          float64
}

// explosivePlayApprox is the position → expected 40+ yd events/season
// table. K and DEF are absent — they don't accrue offensive
// explosive-play bonuses.
//
// Heuristic derivation: top-N fantasy-relevant players at each position
// average roughly the counts below over the ~17-game NFL season. QBs
// with rush upside (Allen, Lamar) exceed these; pocket passers (Cousins,
// Wilson) fall below. Same shape at RB (breakaway backs vs plodders)
// and WR (deep-threats vs possession). Position-average is coarse; the
// #60 issue calls out player-profile approximation as v0.2.
var explosivePlayApprox = map[player.Position]explosivePlayCounts{
	player.PositionQB: {Pass40YdCompletions: 12, Pass40YdTDs: 4, Rush40YdPlays: 3, Rush40YdTDs: 1},
	player.PositionRB: {Rush40YdPlays: 6, Rush40YdTDs: 2},
	player.PositionWR: {Rec40YdPlays: 8, Rec40YdTDs: 3},
	player.PositionTE: {Rec40YdPlays: 3, Rec40YdTDs: 1},
}

// expectedExplosivePlayBonusPts computes expected seasonal bonus from
// Tacos-style 40+ yd flat awards. Zero for positions not in
// [explosivePlayApprox] (K, DEF) and for scoring rules that leave
// every Points40Yard* field at zero.
func expectedExplosivePlayBonusPts(pos player.Position, scoring *league.ScoringSettings) float64 {
	counts, ok := explosivePlayApprox[pos]
	if !ok {
		return 0
	}
	pts := 0.0
	pts += counts.Pass40YdCompletions * scoring.Points40YardPass
	pts += counts.Pass40YdTDs * scoring.Points40YardPassTD
	pts += counts.Rush40YdPlays * scoring.Points40YardRush
	pts += counts.Rush40YdTDs * scoring.Points40YardRushTD
	pts += counts.Rec40YdPlays * scoring.Points40YardRec
	pts += counts.Rec40YdTDs * scoring.Points40YardRecTD
	return pts
}
