package biz

import (
	"math"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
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

// ComputeProjectedFantasyPoints applies a league's [league.ScoringSettings]
// to a [projectedplayerweek.ProjectedPlayerWeek] and returns the expected
// fantasy points.
//
// Sibling to [ComputeFantasyPoints]: same arithmetic shape, float inputs
// throughout because projections are expected values (e.g., 4287.3
// passing yards). Reusing [ComputeFantasyPoints] with int-rounded fields
// would drop sub-yard fractions the projection carries; a projection is
// worth being computed at full precision.
//
// Yardage-bracket bonuses (400+ pass yd game, 125+ rush yd game, etc.)
// require a per-game distribution which the base projections endpoint
// does not publish — the FantasyPros bonus fields feeding those brackets
// are captured by a follow-up (issue #59). Callers get zero contribution
// from PointsPerPassBonus / PointsPerRushBonus / PointsPerRecBonus until
// that lands.
//
// Explosive-play (40+ yd) awards similarly require a per-game count that
// the projections endpoint does not publish — approximation is issue
// #60. Zero contribution today.
//
// Defense points-allowed brackets are skipped: FantasyPros publishes a
// 7-bucket distribution rather than a single points-allowed value, and
// the bracket table wants a single value. A follow-up may translate the
// bucket distribution to an expected-bonus contribution.
func ComputeProjectedFantasyPoints(pw *projectedplayerweek.ProjectedPlayerWeek, scoring *league.ScoringSettings) float64 {
	if pw == nil || scoring == nil {
		return 0
	}

	pts := 0.0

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

	// Guard against IEEE 754 noise on the wire boundary; annotators
	// downstream compare against real thresholds (tier breaks) that
	// won't survive residual e-16 tails.
	return math.Round(pts*1e6) / 1e6
}
