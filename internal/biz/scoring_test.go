package biz

import (
	"math"
	"testing"

	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
)

// close reports whether a and b are within 0.001 — floating-point
// slack for the divided-yardage rates.
func close(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

func TestComputeFantasyPoints_TacosAndCerveza(t *testing.T) {
	rules := TacosAndCervezaRules()

	tests := []struct {
		name string
		stat *playerweekstat.PlayerWeekStat
		want float64
	}{
		{
			// Dual-threat QB — per the 2026-leagues-scoring note:
			// "250 pass, 2 pass TDs, 50 rush yds ≈ 28.25 pts."
			name: "dual-threat QB",
			stat: &playerweekstat.PlayerWeekStat{
				PassYards: 250,
				PassTDs:   2,
				RushYards: 50,
			},
			want: 250.0/25.0 + 2*6 + 50.0/8.0, // 10 + 12 + 6.25
		},
		{
			// Pass-catching RB — rushing 1/8, receiving 1/15, PPR.
			name: "pass-catching RB",
			stat: &playerweekstat.PlayerWeekStat{
				RushAttempts: 15,
				RushYards:    80,
				RushTDs:      1,
				Receptions:   5,
				RecYards:     40,
			},
			want: 80.0/8.0 + 6 + 5 + 40.0/15.0, // 10 + 6 + 5 + 2.667
		},
		{
			// Volume WR — 10 catches, 100 yds, 1 TD. Receiving-yardage
			// discount is the whole point of this format.
			name: "volume WR",
			stat: &playerweekstat.PlayerWeekStat{
				Targets:    12,
				Receptions: 10,
				RecYards:   100,
				RecTDs:     1,
			},
			want: 10 + 100.0/15.0 + 6, // 10 + 6.667 + 6
		},
		{
			// QB with an explosive-play threshold — 400+ pass yds
			// triggers the +3 yardage bonus.
			name: "QB with 400-yd bonus",
			stat: &playerweekstat.PlayerWeekStat{
				PassYards: 425,
				PassTDs:   3,
			},
			want: 425.0/25.0 + 3*6 + 3, // 17 + 18 + 3
		},
		{
			// Turnover penalty — 3 INTs and a lost fumble.
			name: "turnover-heavy QB",
			stat: &playerweekstat.PlayerWeekStat{
				PassYards:   200,
				PassInts:    3,
				FumblesLost: 1,
			},
			want: 200.0/25.0 + 3*-2 + 1*-2, // 8 - 6 - 2 = 0
		},
		{
			// Kicker — 2 short + 1 mid + 3 XPs.
			name: "kicker mixed distances",
			stat: &playerweekstat.PlayerWeekStat{
				FGMade0to39:  2,
				FGMade40to49: 1,
				XPMade:       3,
			},
			want: 2*3 + 1*4 + 3*1, // 6 + 4 + 3 = 13
		},
		{
			// Defense — 3 sacks, 2 INTs, 1 fumble recovery, 7 pts allowed
			// (falls in the 1-6 bracket ... note bracket is 1 → 15,
			// 7 → 10, so 7 pts allowed picks the 7-bracket → 10).
			name: "defense allowing 7",
			stat: &playerweekstat.PlayerWeekStat{
				Sacks:         3,
				Ints:          2,
				FumRec:        1,
				PointsAllowed: 7,
			},
			want: 3 + 4 + 2 + 10, // 19
		},
		{
			// Defense pitching a shutout — the 0 bracket wins. Non-zero
			// YardsAllowed is the tell that this is a defensive stat
			// line (a real shutout always allows some yardage).
			name: "defense shutout",
			stat: &playerweekstat.PlayerWeekStat{
				PointsAllowed: 0,
				YardsAllowed:  180,
			},
			want: 18,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeFantasyPoints(tt.stat, rules)
			if !close(got, tt.want) {
				t.Errorf("ComputeFantasyPoints() = %.4f, want %.4f", got, tt.want)
			}
		})
	}
}

func TestComputeFantasyPoints_Fratasy(t *testing.T) {
	rules := FratasyRules()

	tests := []struct {
		name string
		stat *playerweekstat.PlayerWeekStat
		want float64
	}{
		{
			// Same dual-threat QB — worth ~23 pts in a 4-pt-TD, standard-
			// rushing format vs. Yahoo's ~28.25.
			name: "dual-threat QB",
			stat: &playerweekstat.PlayerWeekStat{
				PassYards: 250,
				PassTDs:   2,
				RushYards: 50,
			},
			want: 250*0.04 + 2*4 + 50*0.1, // 10 + 8 + 5 = 23
		},
		{
			// Pass-catching RB rewarded normally — rushing and receiving
			// yards are equally weighted, receptions are 1 pt.
			name: "pass-catching RB",
			stat: &playerweekstat.PlayerWeekStat{
				RushAttempts: 15,
				RushYards:    80,
				RushTDs:      1,
				Receptions:   5,
				RecYards:     40,
			},
			want: 80*0.1 + 6 + 5 + 40*0.1, // 8 + 6 + 5 + 4 = 23
		},
		{
			// Volume WR — Fratasy's format is friendly to targets, so
			// the note argues this player is more valuable here than in
			// Yahoo (where receiving yards are discounted).
			name: "volume WR",
			stat: &playerweekstat.PlayerWeekStat{
				Targets:    12,
				Receptions: 10,
				RecYards:   100,
				RecTDs:     1,
			},
			want: 10 + 100*0.1 + 6, // 10 + 10 + 6 = 26
		},
		{
			// No 40-yd bonus in Fratasy — same QB yardage totals as the
			// "QB with 400-yd bonus" case above, but 0 explosive-play
			// contribution.
			name: "QB 425 pass yds without Yahoo bonus",
			stat: &playerweekstat.PlayerWeekStat{
				PassYards: 425,
				PassTDs:   3,
			},
			want: 425*0.04 + 3*4, // 17 + 12 = 29 (no bonus)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeFantasyPoints(tt.stat, rules)
			if !close(got, tt.want) {
				t.Errorf("ComputeFantasyPoints() = %.4f, want %.4f", got, tt.want)
			}
		})
	}
}

func TestComputeFantasyPoints_NilInputs(t *testing.T) {
	rules := FratasyRules()
	stat := &playerweekstat.PlayerWeekStat{PassYards: 100}

	if got := ComputeFantasyPoints(nil, rules); got != 0 {
		t.Errorf("nil stat: got %v, want 0", got)
	}
	if got := ComputeFantasyPoints(stat, nil); got != 0 {
		t.Errorf("nil rules: got %v, want 0", got)
	}
}

func TestPickBracket(t *testing.T) {
	// Yahoo-shape points-allowed table — descending point values as the
	// threshold grows. Highest-threshold-that-matches wins.
	tbl := []Bracket{
		{Threshold: 0, Points: 18},
		{Threshold: 1, Points: 15},
		{Threshold: 7, Points: 10},
		{Threshold: 14, Points: 6},
		{Threshold: 21, Points: 4},
	}

	tests := []struct {
		name  string
		value int
		want  float64
	}{
		{"shutout (0)", 0, 18},
		{"1 point allowed", 1, 15},
		{"6 points (still 1-6 bracket)", 6, 15},
		{"7 points (steps up)", 7, 10},
		{"20 points (14 bracket)", 20, 6},
		{"25 points (21 bracket)", 25, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pickBracket(tbl, tt.value); !close(got, tt.want) {
				t.Errorf("pickBracket(%d) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}
