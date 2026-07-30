package biz

import (
	"testing"

	"github.com/mentaurolabs/go-check"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
)

// scoreEpsilon is the floating-point tolerance for compute results —
// covers the divided-yardage rates (1/8, 1/15, etc.).
const scoreEpsilon = 0.001

// tacosScoringForTest is the "Tacos & Cerveza" ScoringSettings assembled
// inline to keep the compute-path test hermetic. Production loads the
// same values from configs/scoring/tacos.yaml via internal/data/file/.
// Kept in sync with configs/scoring/tacos.yaml — when the YAML gains a
// new field, mirror it here or the test drifts from production.
func tacosScoringForTest() *league.ScoringSettings {
	return &league.ScoringSettings{
		PointsPerPassYard: 1.0 / 25.0,
		PointsPerPassTD:   6.0,
		PointsPerInt:      -2.0,
		PointsPerPassBonus: []league.Bracket{
			{Threshold: 400, Points: 3.0},
		},
		Points40YardPassTD: 3.0,
		Points40YardPass:   1.0, // +1 per 40+ yard non-TD completion

		PointsPerRushYard: 1.0 / 8.0,
		PointsPerRushTD:   6.0,
		PointsPerRushBonus: []league.Bracket{
			{Threshold: 125, Points: 3.0},
		},
		Points40YardRushTD: 3.0,
		Points40YardRush:   2.0,

		PointsPerRecYard:   1.0 / 15.0,
		PointsPerRecTD:     6.0,
		PointsPerReception: 1.0,
		PointsPerRecBonus: []league.Bracket{
			{Threshold: 145, Points: 3.0},
		},
		Points40YardRecTD: 3.0,
		Points40YardRec:   1.0,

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

// projArgs is the compound input for ComputeProjectedFantasyPoints — a
// three-arg function wrapped for go-check.
type projArgs struct {
	pw    *projectedplayerweek.ProjectedPlayerWeek
	pos   player.Position
	rules *league.ScoringSettings
}

// TestComputeProjectedFantasyPoints_TacosBase exercises the base
// arithmetic (no bonus contributions) against the Tacos ruleset. Uses
// PositionK — kickers aren't in the explosive-play approximation map,
// so this isolates the per-yard/per-TD multiplication from the #60
// approximations. Yardage-bracket bonuses (#59) stay at zero because
// the fixtures leave the 100/200/300/400 buckets empty.
func TestComputeProjectedFantasyPoints_TacosBase(t *testing.T) {
	scoring := tacosScoringForTest()

	table := check.NewTable(
		check.WithPureFunc(func(a projArgs) float64 {
			pts, _ := ComputeProjectedFantasyPoints(a.pw, a.pos, a.rules)
			return pts
		}),
		check.WithEvaluator[projArgs, float64](check.ApproximateEpsilon(scoreEpsilon)),
	)
	table.Add(
		// Dual-threat QB base line — same shape as the actuals compute path.
		check.NewCase("dual-threat QB base projection",
			projArgs{
				pw:    &projectedplayerweek.ProjectedPlayerWeek{PassYards: 250, PassTDs: 2, RushYards: 50},
				pos:   player.PositionK, // skip explosive-play approximation
				rules: scoring,
			},
			250.0/25.0+2*6+50.0/8.0),

		// Volume WR — receptions × 1 (PPR) + yardage rate + TDs.
		check.NewCase("volume WR base projection",
			projArgs{
				pw:    &projectedplayerweek.ProjectedPlayerWeek{Receptions: 10, RecYards: 100, RecTDs: 1},
				pos:   player.PositionK,
				rules: scoring,
			},
			10+100.0/15.0+6),

		// Full-season float projections retain precision.
		check.NewCase("season-long QB base projection",
			projArgs{
				pw:    &projectedplayerweek.ProjectedPlayerWeek{PassYards: 4287.3, PassTDs: 32.4, RushYards: 512.6, RushTDs: 4.1, PassInts: 12.7},
				pos:   player.PositionK,
				rules: scoring,
			},
			4287.3/25.0+32.4*6+512.6/8.0+4.1*6+12.7*-2),
	)
	table.Run(t)
}

// TestComputeProjectedFantasyPoints_TacosYardageBonus validates the #59
// position-averaged approximation path. The Tacos config carries
// single-threshold brackets at 125 (rush), 145 (rec), 400 (pass); the
// biz compute layer scales positionYardageApprox rates by the player's
// total yardage, then interpolates to each bracket via
// analytics.EstimateThresholdCrossings.
//
// Uses PositionRB / PositionWR for the position-averaged rates to fire.
// Passing K would return zero (K isn't in positionYardageApprox), so
// this test uses the actual skill positions and computes the expected
// yardage contribution alongside — the explosive-play contribution for
// the same position rides along and is baked into expected values.
func TestComputeProjectedFantasyPoints_TacosYardageBonus(t *testing.T) {
	scoring := tacosScoringForTest()

	// Bijan-shape RB — 1500 rush yds. RB rates: {100: 0.00556, 200: 0.000333}.
	// Scaled: {100: 8.34, 200: 0.4995}.
	// Interpolate to 125: 8.34 - 0.25 * (8.34 - 0.4995) = 8.34 - 1.9601 = 6.3799.
	// Bracket points = 3 → yardage bonus contribution = 19.14.
	// Plus RB explosive-play (Rush40YdPlays=6 × Points40YardRush=2 +
	// Rush40YdTDs=2 × Points40YardRushTD=3) = 12 + 6 = 18.
	bijan := &projectedplayerweek.ProjectedPlayerWeek{
		RushYards: 1500,
		RushTDs:   6,
	}
	baseBijan := 1500.0/8.0 + 6*6 // per-yard + per-TD only
	yardageBonusBijan := 6.3799 * 3.0
	explosiveBonusBijan := 18.0
	pts, source := ComputeProjectedFantasyPoints(bijan, player.PositionRB, scoring)
	if !approxEq(pts, baseBijan+yardageBonusBijan+explosiveBonusBijan, 0.01) {
		t.Errorf("Bijan compute: got %v, want %v (base %v + yardage %v + explosive %v)",
			pts, baseBijan+yardageBonusBijan+explosiveBonusBijan, baseBijan, yardageBonusBijan, explosiveBonusBijan)
	}
	if source != ProjectionSourceEstimated {
		t.Errorf("source flag: got %q, want %q (yardage bracket = estimated)", source, ProjectionSourceEstimated)
	}

	// Jefferson-shape WR — 1400 rec yds. WR rates: {100: 0.004, 200: 0.0002}.
	// Scaled: {100: 5.6, 200: 0.28}.
	// Interpolate to 145: 5.6 - 0.45 * (5.6 - 0.28) = 5.6 - 2.394 = 3.206.
	// Bracket points = 3 → yardage bonus contribution = 9.618.
	// Plus WR explosive-play = 8 + 9 = 17.
	jefferson := &projectedplayerweek.ProjectedPlayerWeek{
		Receptions: 100,
		RecYards:   1400,
		RecTDs:     8,
	}
	baseJefferson := 100 + 1400.0/15.0 + 8*6
	yardageBonusJefferson := 3.206 * 3.0
	explosiveBonusJefferson := 17.0
	pts, source = ComputeProjectedFantasyPoints(jefferson, player.PositionWR, scoring)
	if !approxEq(pts, baseJefferson+yardageBonusJefferson+explosiveBonusJefferson, 0.01) {
		t.Errorf("Jefferson compute: got %v, want %v", pts, baseJefferson+yardageBonusJefferson+explosiveBonusJefferson)
	}
	if source != ProjectionSourceEstimated {
		t.Errorf("source flag: got %q, want %q", source, ProjectionSourceEstimated)
	}
}

// TestComputeProjectedFantasyPoints_TacosExplosivePlayAndYardage validates
// the #60 position-averaged explosive-play path together with the #59
// yardage-bonus path — both fire simultaneously for a skill-position
// player under Tacos rules.
func TestComputeProjectedFantasyPoints_TacosExplosivePlayAndYardage(t *testing.T) {
	scoring := tacosScoringForTest()

	// Josh Allen QB — dual-threat.
	//
	// Base: 4000/25 + 32*6 + 550/8 + 12*6 = 492.75
	//
	// #60 explosive-play (QB rates × Tacos scoring):
	//   Pass40YdCompletions=12 × Points40YardPass=1  = 12
	//   Pass40YdTDs=4         × Points40YardPassTD=3 = 12
	//   Rush40YdPlays=3       × Points40YardRush=2   = 6
	//   Rush40YdTDs=1         × Points40YardRushTD=3 = 3
	// Explosive contribution = 33.
	//
	// #59 yardage bonus (QB Tacos has one 400+ pass bracket at +3):
	//   Rates: {300: 0.00125, 400: 0.000125}. Scaled by 4000 pass yds:
	//   {300: 5, 400: 0.5}. Exact match at 400 → 0.5 games. × 3 = 1.5.
	allen := &projectedplayerweek.ProjectedPlayerWeek{
		PassYards: 4000, PassTDs: 32, RushYards: 550, RushTDs: 12,
	}
	baseAllen := 4000.0/25.0 + 32*6 + 550.0/8.0 + 12*6
	explosiveAllen := 12*1.0 + 4*3.0 + 3*2.0 + 1*3.0
	yardageAllen := 0.5 * 3.0
	pts, source := ComputeProjectedFantasyPoints(allen, player.PositionQB, scoring)
	if !approxEq(pts, baseAllen+explosiveAllen+yardageAllen, scoreEpsilon) {
		t.Errorf("Allen compute: got %v, want %v (base %v + explosive %v + yardage %v)",
			pts, baseAllen+explosiveAllen+yardageAllen, baseAllen, explosiveAllen, yardageAllen)
	}
	if source != ProjectionSourceEstimated {
		t.Errorf("source flag: got %q, want %q (explosive-play = estimated)", source, ProjectionSourceEstimated)
	}

	// K row — no approximation fires because kickers aren't in either
	// positionYardageApprox or explosivePlayApprox. Source stays Computed.
	kicker := &projectedplayerweek.ProjectedPlayerWeek{FGMade: 25, XPMade: 30}
	pts, source = ComputeProjectedFantasyPoints(kicker, player.PositionK, scoring)
	if pts != 25*3+30 { // fg × per_fg_0_39 + xp × per_xp
		t.Errorf("kicker base pts: got %v, want %v", pts, 25*3+30)
	}
	if source != ProjectionSourceComputed {
		t.Errorf("kicker source: got %q, want %q (no approximation fired)", source, ProjectionSourceComputed)
	}
}

// TestComputeProjectedFantasyPoints_NilInputs mirrors the sibling nil
// guard on ComputeFantasyPoints — heterogeneous inputs stay on standard
// testing per the check.md rules.
func TestComputeProjectedFantasyPoints_NilInputs(t *testing.T) {
	scoring := tacosScoringForTest()
	pw := &projectedplayerweek.ProjectedPlayerWeek{PassYards: 100}

	if got, _ := ComputeProjectedFantasyPoints(nil, player.PositionQB, scoring); got != 0 {
		t.Errorf("nil pw: got %v, want 0", got)
	}
	if got, _ := ComputeProjectedFantasyPoints(pw, player.PositionQB, nil); got != 0 {
		t.Errorf("nil scoring: got %v, want 0", got)
	}
}

// approxEq is a small float tolerance helper — scoring_test's existing
// go-check evaluators use it via the package's Approximate paths, but
// the non-table tests above need it directly.
func approxEq(a, b, eps float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < eps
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
