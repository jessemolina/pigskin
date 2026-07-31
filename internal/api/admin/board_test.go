package admin

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/biz"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

func TestParseBoardQuery_Defaults(t *testing.T) {
	opts, filename, err := parseBoardQuery(map[string][]string{}, 2026, 0)
	if err != nil {
		t.Fatalf("parseBoardQuery: %v", err)
	}
	if opts.SeasonID != 2026 || opts.Week != 0 {
		t.Errorf("defaults not applied: %+v", opts)
	}
	if opts.ScoringFormat != playerweekview.ScoringPPR {
		t.Errorf("format default: got %q, want ppr", opts.ScoringFormat)
	}
	if opts.IncludeUndrafted {
		t.Errorf("IncludeUndrafted should default false")
	}
	if opts.Sort == nil {
		t.Errorf("Sort should default to non-nil (SortedByADP)")
	}
	if !strings.HasPrefix(filename, "board-") || !strings.HasSuffix(filename, ".csv") {
		t.Errorf("filename shape: %q", filename)
	}
}

func TestParseBoardQuery_PositionsAndSort(t *testing.T) {
	q := map[string][]string{
		"positions": {"rb,wr, te"},
		"sort":      {"vor"},
		"scope":     {"fratasy"},
	}
	opts, filename, err := parseBoardQuery(q, 2026, 0)
	if err != nil {
		t.Fatalf("parseBoardQuery: %v", err)
	}
	wantPositions := []player.Position{player.PositionRB, player.PositionWR, player.PositionTE}
	if len(opts.Positions) != 3 {
		t.Fatalf("positions len: got %d, want 3", len(opts.Positions))
	}
	for i, p := range wantPositions {
		if opts.Positions[i] != p {
			t.Errorf("positions[%d] = %q, want %q", i, opts.Positions[i], p)
		}
	}
	if !strings.HasPrefix(filename, "fratasy-") {
		t.Errorf("scope not applied to filename: %q", filename)
	}
}

func TestParseBoardQuery_InvalidInputs(t *testing.T) {
	// bad max_rank
	if _, _, err := parseBoardQuery(map[string][]string{"max_rank": {"nope"}}, 2026, 0); err == nil {
		t.Errorf("bad max_rank should error")
	}
	// unknown sort
	if _, _, err := parseBoardQuery(map[string][]string{"sort": {"invalid"}}, 2026, 0); err == nil {
		t.Errorf("unknown sort should error")
	}
}

func TestWriteBoardCSV(t *testing.T) {
	pid := uuid.New()
	board := []*biz.AnnotatedView{
		{
			// Row with team grades populated (post-scout-enrichment case).
			View: &playerweekview.PlayerWeekView{
				PlayerID:            pid,
				RankECR:             12,
				PositionRank:        2,
				ADP:                 1.75,
				NumericTier:         2,
				ProjectedPoints:     369.88,
				ScoringFormat:       playerweekview.ScoringPPR,
				TeamOLGrade:         playerweekview.GradeAboveAverage, // +1
				TeamDefenseGrade:    playerweekview.GradeAverage,      // 0
				TeamFantasyEnvGrade: playerweekview.GradeElite,        // +2
			},
			Player: &player.Player{
				ID:           pid,
				FullName:     "Bijan Robinson",
				Position:     player.PositionRB,
				NFLTeam:      "ATL",
				ByeWeek:      5,
				InjuryStatus: player.InjuryHealthy,
			},
			ADPDelta:     -10.25,
			VOR:          105.5,
			TierBreak:    true,
			TierBreakPts: 42.5,
		},
		{
			// Row with team grades unpopulated (pre-enrichment case) —
			// should emit blank cells, not zeros.
			View: &playerweekview.PlayerWeekView{
				PlayerID:        uuid.New(),
				ADP:             10,
				ProjectedPoints: 100,
				ScoringFormat:   playerweekview.ScoringPPR,
			},
			Player: &player.Player{
				ID:       pid,
				FullName: "No Scout Yet",
				Position: player.PositionWR,
				NFLTeam:  "XXX",
			},
		},
	}
	var buf bytes.Buffer
	if err := writeBoardCSV(&buf, board); err != nil {
		t.Fatalf("writeBoardCSV: %v", err)
	}
	out := buf.String()

	// Header present + shape. projected_points_source sits next to
	// projected_points so a paper reader sees the value AND its
	// provenance in one glance. league_rank / league_position_rank
	// follow vor.
	wantHeader := "full_name,position,nfl_team,bye_week,injury_status," +
		"rank_ecr,position_rank,adp,adp_delta,numeric_tier," +
		"projected_points,projected_points_source,vor," +
		"league_rank,league_position_rank," +
		"tier_break,tier_break_pts," +
		"team_ol,team_defense,team_env,scout_tag\n"
	if !strings.HasPrefix(out, wantHeader) {
		t.Errorf("header mismatch, got: %q", out[:len(wantHeader)+50])
	}
	// Data row contains expected values.
	wants := []string{"Bijan Robinson", "RB", "ATL", "5", "healthy", "12.00", "2", "1.75", "-10.25", "2", "369.88", "105.50", "true", "42.50"}
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q in output:\n%s", w, out)
		}
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("row count: got %d lines, want 3 (header + 2 rows)", len(lines))
	}
	// Populated row: 21 fields. projected_points_source at index 11 is
	// empty (no LeagueScoping); league_rank at 13, league_position_rank
	// at 14 (both blank); team grades shift to 17, 18, 19; scout_tag at 20.
	fields := strings.Split(lines[1], ",")
	if len(fields) != 21 {
		t.Fatalf("populated row: got %d fields, want 21", len(fields))
	}
	if fields[11] != "" {
		t.Errorf("projected_points_source should be blank when no LeagueScoping: got %q", fields[11])
	}
	if fields[13] != "" || fields[14] != "" {
		t.Errorf("league_rank/league_position_rank should be blank when no LeagueScoping: got %q/%q", fields[13], fields[14])
	}
	if fields[17] != "1" || fields[18] != "0" || fields[19] != "2" {
		t.Errorf("team grade cells: got %q/%q/%q, want 1/0/2", fields[17], fields[18], fields[19])
	}
	if fields[20] != "" {
		t.Errorf("scout_tag should be empty, got %q", fields[20])
	}
	// Unpopulated row: source + ranks + team grades + scout_tag all blank.
	fields = strings.Split(lines[2], ",")
	for _, i := range []int{11, 13, 14, 17, 18, 19, 20} {
		if fields[i] != "" {
			t.Errorf("unpopulated row field %d should be blank, got %q", i, fields[i])
		}
	}
}
