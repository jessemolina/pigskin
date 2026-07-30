package v1

import (
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/biz"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	pb "github.com/jessemolina/pigskin/pkg/pigskinv1"
)

// TestToBoardRow_RoundsFloats — every computed float must survive
// round-trip through round2 to two decimals so IEEE 754 tails don't
// leak into API responses.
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
		{"rank_ecr", row.RankEcr, 9.0},
		{"adp", row.Adp, 1.25},
		{"adp_delta", row.AdpDelta, -7.75},
		{"projected_points", row.ProjectedPoints, 372.46},
		{"vor", row.Vor, 93.04},
		{"tier_break_pts", row.TierBreakPts, 36.15},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}

// TestRound2_Boundaries pins the rounding rule at half-cent + negative
// values — math.Round rounds half away from zero (not banker's).
func TestRound2_Boundaries(t *testing.T) {
	cases := []struct {
		in, want float64
	}{
		{0, 0},
		{1.234, 1.23},
		{1.235, 1.24},
		{-1.235, -1.24},
		{1.999, 2.00},
		{0.005, 0.01},
	}
	for _, c := range cases {
		if got := round2(c.in); got != c.want {
			t.Errorf("round2(%v): got %v, want %v", c.in, got, c.want)
		}
	}
}

// TestFromScoringFormat_KnownValues covers the wire → biz enum
// translation. Unknown values return empty (handler defaults to ppr).
func TestFromScoringFormat_KnownValues(t *testing.T) {
	cases := []struct {
		in   pb.ScoringFormat
		want string
	}{
		{pb.ScoringFormat_SCORING_FORMAT_PPR, "ppr"},
		{pb.ScoringFormat_SCORING_FORMAT_HALF, "half"},
		{pb.ScoringFormat_SCORING_FORMAT_STANDARD, "std"},
		{pb.ScoringFormat_SCORING_FORMAT_UNSPECIFIED, ""},
	}
	for _, c := range cases {
		if got := fromScoringFormat(c.in); got != c.want {
			t.Errorf("fromScoringFormat(%v): got %q, want %q", c.in, got, c.want)
		}
	}
}

// TestFromSort_KnownValues covers the wire → SortFunc translation.
// Unspecified/ADP default to SortedByADP; unknown returns error.
func TestFromSort_KnownValues(t *testing.T) {
	if fn, err := fromSort(pb.Sort_SORT_UNSPECIFIED); err != nil || fn == nil {
		t.Errorf("unspecified: got err=%v fn=%v", err, fn)
	}
	if fn, err := fromSort(pb.Sort_SORT_VOR); err != nil || fn == nil {
		t.Errorf("vor: got err=%v fn=%v", err, fn)
	}
	// Sort(999) is intentionally out-of-range.
	if _, err := fromSort(pb.Sort(999)); err == nil {
		t.Errorf("expected error for unknown sort value")
	}
}

// TestIsLeagueScope covers the allow-list — only tacos/fratasy resolve
// to a persisted League lookup.
func TestIsLeagueScope(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"tacos", true},
		{"fratasy", true},
		{"TACOS", true},
		{"board", false},
		{"whatever", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isLeagueScope(c.in); got != c.want {
			t.Errorf("isLeagueScope(%q): got %v, want %v", c.in, got, c.want)
		}
	}
}
