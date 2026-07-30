package v1

import (
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/biz"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// TestToBoardRow_RoundsFloats covers the wire-boundary rounding that
// keeps IEEE 754 tails out of API responses. Every computed float
// field must survive round-trip through round2 to two decimals.
func TestToBoardRow_RoundsFloats(t *testing.T) {
	pid := uuid.New()
	av := &biz.AnnotatedView{
		Player: &player.Player{
			FullName: "Test Player",
			Position: player.PositionRB,
			NFLTeam:  player.NFLTeam("DET"),
		},
		View: &playerweekview.PlayerWeekView{
			PlayerID:        pid,
			RankECR:         9.000000000001,
			PositionRank:    1,
			ADP:             1.2500000004,
			NumericTier:     2,
			ProjectedPoints: 372.4599999999,
		},
		ADPDelta:     -7.7500000001,
		VOR:          93.04000000000002,
		TierBreak:    true,
		TierBreakPts: 36.14999999999998,
	}

	row := toBoardRow(av)

	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"rank_ecr", row.RankECR, 9.0},
		{"adp", row.ADP, 1.25},
		{"adp_delta", row.ADPDelta, -7.75},
		{"projected_points", row.ProjectedPoints, 372.46},
		{"vor", row.VOR, 93.04},
		{"tier_break_pts", row.TierBreakPts, 36.15},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}

// TestRound2_Boundaries covers the rounding rule at half-cent and
// negative-value cases — banker's rounding vs half-up is worth
// pinning down explicitly rather than trusting stdlib defaults.
func TestRound2_Boundaries(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{0, 0},
		{1.234, 1.23},
		{1.235, 1.24},   // math.Round rounds half away from zero
		{-1.235, -1.24}, // symmetric
		{1.999, 2.00},
		{0.005, 0.01},
	}
	for _, c := range cases {
		if got := round2(c.in); got != c.want {
			t.Errorf("round2(%v): got %v, want %v", c.in, got, c.want)
		}
	}
}
