package biz

import (
	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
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
