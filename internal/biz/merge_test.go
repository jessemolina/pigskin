package biz

import (
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// fixed identity shared across every test partial — merge must accept
// them all as contributing to the same row.
var (
	testPlayerID  = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testOtherID   = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testWeek0PPR  = playerweekview.PlayerWeekView{
		SeasonID:      2026,
		Week:          0,
		PlayerID:      testPlayerID,
		ScoringFormat: playerweekview.ScoringPPR,
	}
)

func TestMergePlayerWeekView_SingleSource(t *testing.T) {
	// v0.1.0 shape: only FantasyPros contributes. Merge is a copy.
	fp := testWeek0PPR
	fp.RankECR = 12.5
	fp.ADP = 14.2
	fp.ProjectedPoints = 285.0

	got := MergePlayerWeekView(
		[]PartialPlayerWeekView{{Source: "fantasypros", View: &fp}},
		MergePriority{DefaultOrder: []string{"fantasypros"}},
	)

	if got == nil {
		t.Fatal("merge returned nil")
	}
	if got.RankECR != 12.5 || got.ADP != 14.2 || got.ProjectedPoints != 285.0 {
		t.Errorf("single-source copy failed: got %+v", got)
	}
	if got.SeasonID != 2026 || got.Week != 0 || got.PlayerID != testPlayerID || got.ScoringFormat != playerweekview.ScoringPPR {
		t.Errorf("identity lost: got %+v", got)
	}
}

func TestMergePlayerWeekView_NumericFromFantasyPros_NarrativeFromClaude(t *testing.T) {
	// The canonical v0.2 shape: FantasyPros owns the numbers, Claude
	// owns the prose. Each returns zero for fields the other populates.
	fp := testWeek0PPR
	fp.RankECR = 8.0
	fp.PositionRank = 4
	fp.ADP = 9.5
	fp.NumericTier = 2

	claude := testWeek0PPR
	claude.NarrativeTier = playerweekview.TierStarter1
	claude.Commentary = "Elite ceiling; injury risk on 40+ carries."
	claude.VerdictTag = "buy"
	claude.IsBreakout = true
	claude.TeamOLGrade = playerweekview.GradeAboveAverage

	got := MergePlayerWeekView(
		[]PartialPlayerWeekView{
			{Source: "fantasypros", View: &fp},
			{Source: "claude", View: &claude},
		},
		MergePriority{DefaultOrder: []string{"fantasypros", "claude"}},
	)

	if got.RankECR != 8.0 || got.PositionRank != 4 || got.ADP != 9.5 || got.NumericTier != 2 {
		t.Errorf("numeric fields not from fantasypros: got %+v", got)
	}
	if got.NarrativeTier != playerweekview.TierStarter1 || got.Commentary == "" || got.VerdictTag != "buy" || !got.IsBreakout {
		t.Errorf("narrative fields not from claude: got %+v", got)
	}
	if got.TeamOLGrade != playerweekview.GradeAboveAverage {
		t.Errorf("team grade lost: got %v", got.TeamOLGrade)
	}
}

func TestMergePlayerWeekView_PriorityOrder(t *testing.T) {
	// Two sources contribute overlapping fields. Priority order picks
	// the winner. Order the priority claude → fantasypros so Claude's
	// tier wins even though FantasyPros also set a numeric tier.
	fp := testWeek0PPR
	fp.RankECR = 15
	fp.NumericTier = 3

	claude := testWeek0PPR
	claude.RankECR = 9 // Claude's guess — should lose
	claude.NumericTier = 1

	got := MergePlayerWeekView(
		[]PartialPlayerWeekView{
			{Source: "fantasypros", View: &fp},
			{Source: "claude", View: &claude},
		},
		MergePriority{
			FieldOrder: map[string][]string{
				"rank_ecr":     {"fantasypros", "claude"}, // FP wins rank
				"numeric_tier": {"claude", "fantasypros"}, // Claude wins tier
			},
		},
	)

	if got.RankECR != 15 {
		t.Errorf("rank_ecr should be from fantasypros: got %v", got.RankECR)
	}
	if got.NumericTier != 1 {
		t.Errorf("numeric_tier should be from claude: got %v", got.NumericTier)
	}
}

func TestMergePlayerWeekView_FallbackOnZero(t *testing.T) {
	// FantasyPros has priority for RankECR but sent zero (source didn't
	// populate that field this run). Sleeper's contribution should win.
	fp := testWeek0PPR
	// leave RankECR = 0
	sleeper := testWeek0PPR
	sleeper.RankECR = 22.0

	got := MergePlayerWeekView(
		[]PartialPlayerWeekView{
			{Source: "fantasypros", View: &fp},
			{Source: "sleeper", View: &sleeper},
		},
		MergePriority{DefaultOrder: []string{"fantasypros", "sleeper"}},
	)

	if got.RankECR != 22.0 {
		t.Errorf("expected fallback to sleeper, got %v", got.RankECR)
	}
}

func TestMergePlayerWeekView_EmptyInput(t *testing.T) {
	if got := MergePlayerWeekView(nil, MergePriority{}); got != nil {
		t.Errorf("nil input: expected nil, got %+v", got)
	}
	if got := MergePlayerWeekView([]PartialPlayerWeekView{}, MergePriority{}); got != nil {
		t.Errorf("empty input: expected nil, got %+v", got)
	}
}

func TestMergePlayerWeekView_MismatchedIdentityDropped(t *testing.T) {
	// A partial for a different player must not contaminate the merge.
	fp := testWeek0PPR
	fp.RankECR = 10

	strayer := testWeek0PPR
	strayer.PlayerID = testOtherID
	strayer.RankECR = 99 // must not survive

	got := MergePlayerWeekView(
		[]PartialPlayerWeekView{
			{Source: "fantasypros", View: &fp},
			{Source: "claude", View: &strayer}, // dropped
		},
		MergePriority{DefaultOrder: []string{"claude", "fantasypros"}},
	)

	if got.RankECR != 10 {
		t.Errorf("mismatched identity contaminated merge: got %v", got.RankECR)
	}
	if got.PlayerID != testPlayerID {
		t.Errorf("identity switched: got %v", got.PlayerID)
	}
}

func TestMergePlayerWeekView_SourceNotInPriorityOrderDropped(t *testing.T) {
	// A partial whose source is absent from the priority list is
	// silently ignored — the merge only walks named sources.
	fp := testWeek0PPR
	fp.RankECR = 42

	got := MergePlayerWeekView(
		[]PartialPlayerWeekView{{Source: "unknown-source", View: &fp}},
		MergePriority{DefaultOrder: []string{"fantasypros"}},
	)

	// Identity still copied; field left at zero because the source
	// isn't in any priority list.
	if got == nil || got.PlayerID != testPlayerID {
		t.Fatalf("identity dropped: got %+v", got)
	}
	if got.RankECR != 0 {
		t.Errorf("expected 0 (unknown source ignored), got %v", got.RankECR)
	}
}
