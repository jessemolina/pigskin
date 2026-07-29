package biz

import (
	"testing"

	"github.com/google/uuid"
	"github.com/mentaurolabs/go-check"

	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// mergeInput wraps the two-arg call to MergePlayerWeekView so a single
// input value fits go-check's homogeneous-input table shape.
type mergeInput struct {
	partials []PartialPlayerWeekView
	priority MergePriority
}

// fixed identity shared across every test partial — merge must accept
// them all as contributing to the same row.
var (
	testPlayerID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	testOtherID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	testWeek0PPR = playerweekview.PlayerWeekView{
		SeasonID:      2026,
		Week:          0,
		PlayerID:      testPlayerID,
		ScoringFormat: playerweekview.ScoringPPR,
	}
)

func TestMergePlayerWeekView(t *testing.T) {
	// Common builder — each case mutates a copy so identity stays intact.
	base := func() playerweekview.PlayerWeekView { return testWeek0PPR }

	// Case 1: single-source v0.1.0 shape (only FantasyPros contributes).
	fp1 := base()
	fp1.RankECR = 12.5
	fp1.ADP = 14.2
	fp1.ProjectedPoints = 285.0

	// Case 2: numeric-from-FantasyPros + narrative-from-Claude split.
	fp2 := base()
	fp2.RankECR = 8.0
	fp2.PositionRank = 4
	fp2.ADP = 9.5
	fp2.NumericTier = 2

	claude2 := base()
	claude2.NarrativeTier = playerweekview.TierStarter1
	claude2.Commentary = "Elite ceiling; injury risk on 40+ carries."
	claude2.VerdictTag = "buy"
	claude2.IsBreakout = true
	claude2.TeamOLGrade = playerweekview.GradeAboveAverage

	// Case 3: priority-order override — Claude wins tier, FP wins rank.
	fp3 := base()
	fp3.RankECR = 15
	fp3.NumericTier = 3

	claude3 := base()
	claude3.RankECR = 9 // loses (FP has priority for rank)
	claude3.NumericTier = 1

	// Case 4: FantasyPros has priority but sent zero for RankECR — Sleeper's
	// non-zero value takes over.
	fp4 := base()

	sleeper4 := base()
	sleeper4.RankECR = 22.0

	// Case 6: mismatched identity must be dropped.
	fp6 := base()
	fp6.RankECR = 10
	strayer6 := base()
	strayer6.PlayerID = testOtherID
	strayer6.RankECR = 99 // must not survive

	// Case 7: source not in priority order is ignored.
	fp7 := base()
	fp7.RankECR = 42

	table := check.NewTable[mergeInput, *playerweekview.PlayerWeekView](
		check.WithPureFunc[mergeInput, *playerweekview.PlayerWeekView](func(in mergeInput) *playerweekview.PlayerWeekView {
			return MergePlayerWeekView(in.partials, in.priority)
		}),
		check.WithEvaluator[mergeInput, *playerweekview.PlayerWeekView](
			check.DeepEqual[*playerweekview.PlayerWeekView]()),
	)

	table.Add(
		check.NewCase("single-source copy",
			mergeInput{
				partials: []PartialPlayerWeekView{{Source: "fantasypros", View: &fp1}},
				priority: MergePriority{DefaultOrder: []string{"fantasypros"}},
			},
			&playerweekview.PlayerWeekView{
				SeasonID: 2026, Week: 0, PlayerID: testPlayerID, ScoringFormat: playerweekview.ScoringPPR,
				RankECR: 12.5, ADP: 14.2, ProjectedPoints: 285.0,
			}),

		check.NewCase("numeric from fantasypros, narrative from claude",
			mergeInput{
				partials: []PartialPlayerWeekView{
					{Source: "fantasypros", View: &fp2},
					{Source: "claude", View: &claude2},
				},
				priority: MergePriority{DefaultOrder: []string{"fantasypros", "claude"}},
			},
			&playerweekview.PlayerWeekView{
				SeasonID: 2026, Week: 0, PlayerID: testPlayerID, ScoringFormat: playerweekview.ScoringPPR,
				RankECR: 8.0, PositionRank: 4, ADP: 9.5, NumericTier: 2,
				NarrativeTier: playerweekview.TierStarter1,
				Commentary:    "Elite ceiling; injury risk on 40+ carries.",
				VerdictTag:    "buy",
				IsBreakout:    true,
				TeamOLGrade:   playerweekview.GradeAboveAverage,
			}),

		check.NewCase("priority order override",
			mergeInput{
				partials: []PartialPlayerWeekView{
					{Source: "fantasypros", View: &fp3},
					{Source: "claude", View: &claude3},
				},
				priority: MergePriority{
					FieldOrder: map[string][]string{
						"rank_ecr":     {"fantasypros", "claude"},
						"numeric_tier": {"claude", "fantasypros"},
					},
				},
			},
			&playerweekview.PlayerWeekView{
				SeasonID: 2026, Week: 0, PlayerID: testPlayerID, ScoringFormat: playerweekview.ScoringPPR,
				RankECR: 15, NumericTier: 1,
			}),

		check.NewCase("fallback on zero",
			mergeInput{
				partials: []PartialPlayerWeekView{
					{Source: "fantasypros", View: &fp4},
					{Source: "sleeper", View: &sleeper4},
				},
				priority: MergePriority{DefaultOrder: []string{"fantasypros", "sleeper"}},
			},
			&playerweekview.PlayerWeekView{
				SeasonID: 2026, Week: 0, PlayerID: testPlayerID, ScoringFormat: playerweekview.ScoringPPR,
				RankECR: 22.0,
			}),

		check.NewCase("empty input yields nil",
			mergeInput{partials: nil, priority: MergePriority{}},
			(*playerweekview.PlayerWeekView)(nil)),

		check.NewCase("mismatched identity dropped",
			mergeInput{
				partials: []PartialPlayerWeekView{
					{Source: "fantasypros", View: &fp6},
					{Source: "claude", View: &strayer6},
				},
				priority: MergePriority{DefaultOrder: []string{"claude", "fantasypros"}},
			},
			&playerweekview.PlayerWeekView{
				SeasonID: 2026, Week: 0, PlayerID: testPlayerID, ScoringFormat: playerweekview.ScoringPPR,
				RankECR: 10,
			}),

		check.NewCase("unknown source ignored",
			mergeInput{
				partials: []PartialPlayerWeekView{{Source: "unknown-source", View: &fp7}},
				priority: MergePriority{DefaultOrder: []string{"fantasypros"}},
			},
			&playerweekview.PlayerWeekView{
				SeasonID: 2026, Week: 0, PlayerID: testPlayerID, ScoringFormat: playerweekview.ScoringPPR,
				// RankECR left zero — the source isn't in any priority list.
			}),
	)
	table.Run(t)
}
