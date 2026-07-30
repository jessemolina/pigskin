package biz

import (
	"testing"

	"github.com/mentaurolabs/go-check"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
)

// scoreEpsilon is the floating-point tolerance for compute results —
// covers the divided-yardage rates (1/8, 1/15, etc.).
const scoreEpsilon = 0.001

// tacosScoringForTest is the "Tacos & Cerveza" ScoringSettings assembled
// inline to keep the compute-path test hermetic. Production loads the
// same values from configs/scoring/tacos.yaml via internal/data/file/.
func tacosScoringForTest() *league.ScoringSettings {
	return &league.ScoringSettings{
		PointsPerPassYard: 1.0 / 25.0,
		PointsPerPassTD:   6.0,
		PointsPerInt:      -2.0,
		PointsPerPassBonus: []league.Bracket{
			{Threshold: 400, Points: 3.0},
		},

		PointsPerRushYard: 1.0 / 8.0,
		PointsPerRushTD:   6.0,
		PointsPerRushBonus: []league.Bracket{
			{Threshold: 125, Points: 3.0},
		},

		PointsPerRecYard:   1.0 / 15.0,
		PointsPerRecTD:     6.0,
		PointsPerReception: 1.0,
		PointsPerRecBonus: []league.Bracket{
			{Threshold: 145, Points: 3.0},
		},

		PointsPerFumbleLost:         -2.0,
		PointsPerTwoPointConversion: 2.0,

		PointsPerXP:           1.0,
		PointsPerFGMade0to39:  3.0,
		PointsPerFGMade40to49: 4.0,
		PointsPerFGMade50Plus: 5.0,

		PointsPerSack:        1.0,
		PointsPerDefInt:      2.0,
		PointsPerFumRec:      2.0,
		PointsPerDefensiveTD: 6.0,
		PointsPerSafety:      2.0,
		PointsAllowedBrackets: []league.Bracket{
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

// fratasyScoringForTest is the "Fratasy" ESPN ScoringSettings. Kept
// inline for the compute-path test; production loads from
// configs/scoring/fratasy.yaml.
func fratasyScoringForTest() *league.ScoringSettings {
	return &league.ScoringSettings{
		PointsPerPassYard: 0.04,
		PointsPerPassTD:   4.0,
		PointsPerInt:      -2.0,

		PointsPerRushYard: 0.1,
		PointsPerRushTD:   6.0,

		PointsPerRecYard:   0.1,
		PointsPerRecTD:     6.0,
		PointsPerReception: 1.0,

		PointsPerFumbleLost:         -2.0,
		PointsPerTwoPointConversion: 2.0,

		PointsPerXP:           1.0,
		PointsPerFGMade0to39:  3.0,
		PointsPerFGMade40to49: 4.0,
		PointsPerFGMade50Plus: 5.0,

		PointsPerSack:        1.0,
		PointsPerDefInt:      2.0,
		PointsPerFumRec:      2.0,
		PointsPerDefensiveTD: 6.0,
		PointsPerSafety:      2.0,
		PointsAllowedBrackets: []league.Bracket{
			{Threshold: 0, Points: 10.0},
			{Threshold: 1, Points: 7.0},
			{Threshold: 7, Points: 4.0},
			{Threshold: 14, Points: 1.0},
			{Threshold: 28, Points: -1.0},
			{Threshold: 35, Points: -4.0},
		},
	}
}

func TestComputeFantasyPoints_TacosAndCerveza(t *testing.T) {
	scoring := tacosScoringForTest()

	table := check.NewTable(
		check.WithPureFunc[*playerweekstat.PlayerWeekStat, float64](func(stat *playerweekstat.PlayerWeekStat) float64 {
			return ComputeFantasyPoints(stat, scoring)
		}),
		check.WithEvaluator[*playerweekstat.PlayerWeekStat, float64](check.ApproximateEpsilon(scoreEpsilon)),
	)
	table.Add(
		// Dual-threat QB — per the 2026-leagues-scoring note:
		// "250 pass, 2 pass TDs, 50 rush yds ≈ 28.25 pts."
		check.NewCase("dual-threat QB",
			&playerweekstat.PlayerWeekStat{PassYards: 250, PassTDs: 2, RushYards: 50},
			250.0/25.0+2*6+50.0/8.0),

		// Pass-catching RB — rushing 1/8, receiving 1/15, PPR.
		check.NewCase("pass-catching RB",
			&playerweekstat.PlayerWeekStat{RushAttempts: 15, RushYards: 80, RushTDs: 1, Receptions: 5, RecYards: 40},
			80.0/8.0+6+5+40.0/15.0),

		// Volume WR — receiving-yardage discount is the format's whole point.
		check.NewCase("volume WR",
			&playerweekstat.PlayerWeekStat{Targets: 12, Receptions: 10, RecYards: 100, RecTDs: 1},
			10+100.0/15.0+6),

		// QB with 400+ pass-yd explosive-play threshold — +3 bonus.
		check.NewCase("QB with 400-yd bonus",
			&playerweekstat.PlayerWeekStat{PassYards: 425, PassTDs: 3},
			425.0/25.0+3*6+3),

		// Turnover penalty — 3 INTs and a lost fumble net to zero.
		check.NewCase("turnover-heavy QB",
			&playerweekstat.PlayerWeekStat{PassYards: 200, PassInts: 3, FumblesLost: 1},
			200.0/25.0+3*-2+1*-2),

		// Kicker — 2 short + 1 mid + 3 XPs.
		check.NewCase("kicker mixed distances",
			&playerweekstat.PlayerWeekStat{FGMade0to39: 2, FGMade40to49: 1, XPMade: 3},
			float64(2*3+1*4+3*1)),

		// Defense allowing 7 → 10-pt bracket + counters.
		check.NewCase("defense allowing 7",
			&playerweekstat.PlayerWeekStat{Sacks: 3, Ints: 2, FumRec: 1, PointsAllowed: 7, YardsAllowed: 300},
			float64(3+4+2+10)),

		// Defense shutout — nonzero YardsAllowed distinguishes defensive lines
		// from offensive ones (D5 heuristic in scoring.go).
		check.NewCase("defense shutout",
			&playerweekstat.PlayerWeekStat{PointsAllowed: 0, YardsAllowed: 180},
			18.0),
	)
	table.Run(t)
}

func TestComputeFantasyPoints_Fratasy(t *testing.T) {
	scoring := fratasyScoringForTest()

	table := check.NewTable(
		check.WithPureFunc[*playerweekstat.PlayerWeekStat, float64](func(stat *playerweekstat.PlayerWeekStat) float64 {
			return ComputeFantasyPoints(stat, scoring)
		}),
		check.WithEvaluator[*playerweekstat.PlayerWeekStat, float64](check.ApproximateEpsilon(scoreEpsilon)),
	)
	table.Add(
		// Same dual-threat QB — worth ~23 pts vs. Yahoo's ~28.25.
		check.NewCase("dual-threat QB",
			&playerweekstat.PlayerWeekStat{PassYards: 250, PassTDs: 2, RushYards: 50},
			250*0.04+2*4+50*0.1),

		// Pass-catching RB rewarded normally.
		check.NewCase("pass-catching RB",
			&playerweekstat.PlayerWeekStat{RushAttempts: 15, RushYards: 80, RushTDs: 1, Receptions: 5, RecYards: 40},
			80*0.1+6+5+40*0.1),

		// Volume WR — favored by full-PPR + equal yardage weighting.
		check.NewCase("volume WR",
			&playerweekstat.PlayerWeekStat{Targets: 12, Receptions: 10, RecYards: 100, RecTDs: 1},
			10+100*0.1+6),

		// No 40-yd bonus in Fratasy.
		check.NewCase("QB 425 pass yds without Yahoo bonus",
			&playerweekstat.PlayerWeekStat{PassYards: 425, PassTDs: 3},
			425*0.04+3*4),
	)
	table.Run(t)
}

// TestComputeFantasyPoints_NilInputs stays as standard testing — the
// input structure varies per case (nil stat vs. nil scoring), which
// doesn't fit go-check's homogeneous-input table shape.
func TestComputeFantasyPoints_NilInputs(t *testing.T) {
	scoring := fratasyScoringForTest()
	stat := &playerweekstat.PlayerWeekStat{PassYards: 100}

	if got := ComputeFantasyPoints(nil, scoring); got != 0 {
		t.Errorf("nil stat: got %v, want 0", got)
	}
	if got := ComputeFantasyPoints(stat, nil); got != 0 {
		t.Errorf("nil scoring: got %v, want 0", got)
	}
}

// TestComputeProjectedFantasyPoints_TacosDualThreatQB exercises the
// float-input compute path against the Tacos ruleset. The expected value
// tracks ComputeFantasyPoints under equivalent int inputs — the two
// functions share arithmetic shape and diverge only on the input type.
func TestComputeProjectedFantasyPoints_Tacos(t *testing.T) {
	scoring := tacosScoringForTest()

	table := check.NewTable(
		check.WithPureFunc[*projectedplayerweek.ProjectedPlayerWeek, float64](func(pw *projectedplayerweek.ProjectedPlayerWeek) float64 {
			return ComputeProjectedFantasyPoints(pw, scoring)
		}),
		check.WithEvaluator[*projectedplayerweek.ProjectedPlayerWeek, float64](check.ApproximateEpsilon(scoreEpsilon)),
	)
	table.Add(
		// Dual-threat QB — same shape as the actuals compute path.
		check.NewCase("dual-threat QB projection",
			&projectedplayerweek.ProjectedPlayerWeek{PassYards: 250, PassTDs: 2, RushYards: 50},
			250.0/25.0+2*6+50.0/8.0),

		// Volume WR — receptions × 1 (PPR) + yardage rate + TDs.
		check.NewCase("volume WR projection",
			&projectedplayerweek.ProjectedPlayerWeek{Receptions: 10, RecYards: 100, RecTDs: 1},
			10+100.0/15.0+6),

		// Full-season float projections retain precision.
		check.NewCase("season-long QB projection",
			&projectedplayerweek.ProjectedPlayerWeek{PassYards: 4287.3, PassTDs: 32.4, RushYards: 512.6, RushTDs: 4.1, PassInts: 12.7},
			4287.3/25.0+32.4*6+512.6/8.0+4.1*6+12.7*-2),
	)
	table.Run(t)
}

// TestComputeProjectedFantasyPoints_NilInputs mirrors the sibling nil
// guard on ComputeFantasyPoints — heterogeneous inputs stay on standard
// testing per the check.md rules.
func TestComputeProjectedFantasyPoints_NilInputs(t *testing.T) {
	scoring := tacosScoringForTest()
	pw := &projectedplayerweek.ProjectedPlayerWeek{PassYards: 100}

	if got := ComputeProjectedFantasyPoints(nil, scoring); got != 0 {
		t.Errorf("nil pw: got %v, want 0", got)
	}
	if got := ComputeProjectedFantasyPoints(pw, nil); got != 0 {
		t.Errorf("nil scoring: got %v, want 0", got)
	}
}

func TestPickBracket(t *testing.T) {
	// Yahoo-shape points-allowed table — descending point values as the
	// threshold grows.
	tbl := []league.Bracket{
		{Threshold: 0, Points: 18},
		{Threshold: 1, Points: 15},
		{Threshold: 7, Points: 10},
		{Threshold: 14, Points: 6},
		{Threshold: 21, Points: 4},
	}

	table := check.NewTable(
		check.WithPureFunc[int, float64](func(v int) float64 { return pickBracket(tbl, v) }),
		check.WithEvaluator[int, float64](check.ApproximateEpsilon(scoreEpsilon)),
	)
	table.Add(
		check.NewCase("shutout (0)", 0, 18.0),
		check.NewCase("1 point allowed", 1, 15.0),
		check.NewCase("6 points still in 1-6 bracket", 6, 15.0),
		check.NewCase("7 points steps up", 7, 10.0),
		check.NewCase("20 points in 14 bracket", 20, 6.0),
		check.NewCase("25 points in 21 bracket", 25, 4.0),
	)
	table.Run(t)
}
