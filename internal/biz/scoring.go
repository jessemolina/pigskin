package biz

import (
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
)

// ScoringRules is biz's rich, arithmetic-ready representation of one
// league's scoring configuration. It is derived from
// league.LeagueSettings.Scoring (which stays as the source-shaped
// JSONB map in the domain) at compose time; the domain aggregate never
// carries this shape directly.
//
// Every field is a rate, a flat bonus, or a bracket table. Zero-valued
// fields contribute zero — an ESPN-shaped ruleset simply leaves the
// explosive-play + yardage-bonus tables empty.
//
// Rate semantics: PointsPerPassYard = 0.04 means "0.04 fantasy points
// per passing yard." PointsPerReception = 1.0 is full PPR. Bracket
// entries encode "at or above this threshold, add this bonus," applied
// once per event.
type ScoringRules struct {
	// Passing.
	PointsPerPassYard   float64
	PointsPerPassTD     float64
	PointsPerInt        float64
	PointsPerPassBonus  []Bracket // yardage-thresholds — Yahoo has 400+ etc.
	Points40YardPassTD  float64   // explosive-play flat bonus per 40+ yard pass TD

	// Rushing.
	PointsPerRushYard   float64
	PointsPerRushTD     float64
	PointsPerRushBonus  []Bracket // yardage-thresholds — Yahoo has 125+ etc.
	Points40YardRushTD  float64
	Points40YardRush    float64 // Yahoo: +2 per 40-yard run (non-TD)

	// Receiving.
	PointsPerRecYard   float64
	PointsPerRecTD     float64
	PointsPerReception float64 // 1.0 = PPR, 0.5 = half PPR, 0 = standard
	PointsPerRecBonus  []Bracket
	Points40YardRecTD  float64
	Points40YardRec    float64

	// Misc offense.
	PointsPerFumbleLost         float64
	PointsPerTwoPointConversion float64

	// Kicking — bracket-based per distance.
	PointsPerXP           float64
	PointsPerFGMade0to39  float64
	PointsPerFGMade40to49 float64
	PointsPerFGMade50Plus float64

	// Defense / Special Teams.
	PointsPerSack           float64
	PointsPerDefInt         float64
	PointsPerFumRec         float64
	PointsPerDefensiveTD    float64
	PointsPerSafety         float64
	PointsAllowedBrackets   []Bracket // e.g., Yahoo: 0→18, 1-6→15, ... 35+→2
}

// Bracket is a threshold-driven flat bonus. Applied when the observed
// value is >= Threshold. Callers walk the list in threshold order
// and take the highest-threshold bracket that matches (for
// points-allowed style tables) OR apply every bracket that matches
// (for cumulative yardage bonuses — Yahoo doesn't stack today, so we
// keep the semantics single-select). See notes on individual fields.
type Bracket struct {
	Threshold int
	Points    float64
}

// pickBracket returns the Points for the highest-threshold bracket
// whose Threshold <= value; zero if no bracket matches. Semantics are
// "select-one" — points-allowed and yardage-bonus tables both work
// this way (Yahoo's 400/500/600 passing bonus escalates rather than
// stacks, per the 2026 config).
func pickBracket(brackets []Bracket, value int) float64 {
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

// ComputeFantasyPoints applies a league's ScoringRules to a
// PlayerWeekStat and returns the resulting fantasy points.
//
// Per ADR-010, this is arithmetic over mirrored data: pigskin owns
// neither the stats (aggregators) nor the rules (platform configs).
// Only the multiplication is pigskin's.
func ComputeFantasyPoints(stat *playerweekstat.PlayerWeekStat, rules *ScoringRules) float64 {
	if stat == nil || rules == nil {
		return 0
	}

	pts := 0.0

	// Passing.
	pts += float64(stat.PassYards) * rules.PointsPerPassYard
	pts += float64(stat.PassTDs) * rules.PointsPerPassTD
	pts += float64(stat.PassInts) * rules.PointsPerInt
	pts += pickBracket(rules.PointsPerPassBonus, stat.PassYards)

	// Rushing.
	pts += float64(stat.RushYards) * rules.PointsPerRushYard
	pts += float64(stat.RushTDs) * rules.PointsPerRushTD
	pts += pickBracket(rules.PointsPerRushBonus, stat.RushYards)

	// Receiving.
	pts += float64(stat.RecYards) * rules.PointsPerRecYard
	pts += float64(stat.RecTDs) * rules.PointsPerRecTD
	pts += float64(stat.Receptions) * rules.PointsPerReception
	pts += pickBracket(rules.PointsPerRecBonus, stat.RecYards)

	// Misc offense.
	pts += float64(stat.FumblesLost) * rules.PointsPerFumbleLost
	pts += float64(stat.TwoPointConversions) * rules.PointsPerTwoPointConversion

	// Kicking.
	pts += float64(stat.XPMade) * rules.PointsPerXP
	pts += float64(stat.FGMade0to39) * rules.PointsPerFGMade0to39
	pts += float64(stat.FGMade40to49) * rules.PointsPerFGMade40to49
	pts += float64(stat.FGMade50Plus) * rules.PointsPerFGMade50Plus

	// Defense / Special Teams.
	pts += float64(stat.Sacks) * rules.PointsPerSack
	pts += float64(stat.Ints) * rules.PointsPerDefInt
	pts += float64(stat.FumRec) * rules.PointsPerFumRec
	pts += float64(stat.DefensiveTDs) * rules.PointsPerDefensiveTD
	pts += float64(stat.Safeties) * rules.PointsPerSafety
	// Points-allowed brackets only apply when the stat line is a defense
	// row — otherwise every offensive player's zero-valued PointsAllowed
	// would trip the shutout bonus. Presence of any defensive counter
	// (or non-zero YardsAllowed) is our heuristic.
	if isDefensiveLine(stat) {
		pts += pickBracket(rules.PointsAllowedBrackets, stat.PointsAllowed)
	}

	return pts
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

// TacosAndCervezaRules is the hand-authored Yahoo "Tacos & Cerveza"
// league scoring per .claude/memory/notes/2026-leagues-scoring.md.
// Rushing-heavy, explosive-play, high-variance format.
//
// Exposed for both test fixtures and (until the Yahoo adapter lands)
// hand-composed sync flows.
func TacosAndCervezaRules() *ScoringRules {
	return &ScoringRules{
		// Passing.
		PointsPerPassYard: 1.0 / 25.0, // 1 pt per 25 yd
		PointsPerPassTD:   6.0,
		PointsPerInt:      -2.0,
		PointsPerPassBonus: []Bracket{
			{Threshold: 400, Points: 3.0},
		},

		// Rushing.
		PointsPerRushYard: 1.0 / 8.0, // 1 pt per 8 yd
		PointsPerRushTD:   6.0,
		PointsPerRushBonus: []Bracket{
			{Threshold: 125, Points: 3.0},
		},

		// Receiving.
		PointsPerRecYard:   1.0 / 15.0, // 1 pt per 15 yd
		PointsPerRecTD:     6.0,
		PointsPerReception: 1.0, // full PPR
		PointsPerRecBonus: []Bracket{
			{Threshold: 145, Points: 3.0},
		},

		// Misc offense.
		PointsPerFumbleLost:         -2.0,
		PointsPerTwoPointConversion: 2.0,

		// Kicking — Yahoo's per-distance FG scoring; simplified to the
		// three buckets pigskin's PlayerWeekStat carries. Refine when
		// the Yahoo league adapter lands with the full distance grid.
		PointsPerXP:           1.0,
		PointsPerFGMade0to39:  3.0,
		PointsPerFGMade40to49: 4.0,
		PointsPerFGMade50Plus: 5.0,

		// Defense / Special Teams — Yahoo's points-allowed table.
		PointsPerSack:        1.0,
		PointsPerDefInt:      2.0,
		PointsPerFumRec:      2.0,
		PointsPerDefensiveTD: 6.0,
		PointsPerSafety:      2.0,
		PointsAllowedBrackets: []Bracket{
			{Threshold: 0, Points: 18.0},
			{Threshold: 1, Points: 15.0},
			{Threshold: 7, Points: 10.0},
			{Threshold: 14, Points: 6.0},
			{Threshold: 21, Points: 4.0},
			{Threshold: 28, Points: 3.0},
			{Threshold: 35, Points: 2.0},
		},
	}
}

// FratasyRules is the hand-authored ESPN "Fratasy" league scoring per
// .claude/memory/notes/2026-leagues-scoring.md. Conventional full-PPR
// with keeper considerations; no explosive-play bonuses.
func FratasyRules() *ScoringRules {
	return &ScoringRules{
		// Passing.
		PointsPerPassYard: 0.04, // 1 pt per 25 yd
		PointsPerPassTD:   4.0,
		PointsPerInt:      -2.0,

		// Rushing.
		PointsPerRushYard: 0.1, // 1 pt per 10 yd
		PointsPerRushTD:   6.0,

		// Receiving.
		PointsPerRecYard:   0.1,
		PointsPerRecTD:     6.0,
		PointsPerReception: 1.0,

		// Misc offense.
		PointsPerFumbleLost:         -2.0,
		PointsPerTwoPointConversion: 2.0,

		// Kicking.
		PointsPerXP:           1.0,
		PointsPerFGMade0to39:  3.0,
		PointsPerFGMade40to49: 4.0,
		PointsPerFGMade50Plus: 5.0,

		// Defense / Special Teams — ESPN's points-allowed table is
		// similar shape to Yahoo but the exact bonuses depend on
		// league config; using the widely-published defaults here.
		PointsPerSack:        1.0,
		PointsPerDefInt:      2.0,
		PointsPerFumRec:      2.0,
		PointsPerDefensiveTD: 6.0,
		PointsPerSafety:      2.0,
		PointsAllowedBrackets: []Bracket{
			{Threshold: 0, Points: 10.0},
			{Threshold: 1, Points: 7.0},
			{Threshold: 7, Points: 4.0},
			{Threshold: 14, Points: 1.0},
			{Threshold: 28, Points: -1.0},
			{Threshold: 35, Points: -4.0},
		},
	}
}
