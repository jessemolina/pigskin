package biz

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

const draftEps = 1e-6

// ---------------------------------------------------------------------
// Test helpers.
// ---------------------------------------------------------------------

// newAV constructs an AnnotatedView with just the fields draftprep
// tests exercise. RankECR mirrors position_rank for convenience.
func newAV(name string, pos player.Position, rank float64, adp float64, projected float64) *AnnotatedView {
	id := uuid.New()
	return &AnnotatedView{
		View: &playerweekview.PlayerWeekView{
			PlayerID:        id,
			RankECR:         rank,
			ADP:             adp,
			ProjectedPoints: projected,
			ScoringFormat:   playerweekview.ScoringPPR,
		},
		Player: &player.Player{
			ID:       id,
			FullName: name,
			Position: pos,
		},
	}
}

// namesInOrder extracts the FullName field so slice-order assertions
// read as a single line.
func namesInOrder(views []*AnnotatedView) []string {
	out := make([]string, len(views))
	for i, v := range views {
		out[i] = v.Player.FullName
	}
	return out
}

func mustEqualNames(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("length mismatch: got=%v want=%v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("index %d: got=%q want=%q\nfull got=%v\nfull want=%v", i, got[i], want[i], got, want)
			return
		}
	}
}

// approx compares two floats with tolerance draftEps.
func approx(a, b float64) bool {
	return math.Abs(a-b) < draftEps
}

// ---------------------------------------------------------------------
// Filters.
// ---------------------------------------------------------------------

func TestFilterByPositions(t *testing.T) {
	views := []*AnnotatedView{
		newAV("QB1", player.PositionQB, 1, 10, 300),
		newAV("RB1", player.PositionRB, 1, 1, 350),
		newAV("WR1", player.PositionWR, 1, 3, 330),
	}

	// Empty positions returns the input untouched.
	got := FilterByPositions(views)
	if len(got) != 3 {
		t.Errorf("no positions: got %d, want 3", len(got))
	}

	// Single position filter.
	got = FilterByPositions(views, player.PositionRB)
	mustEqualNames(t, namesInOrder(got), []string{"RB1"})

	// Multi-position filter.
	got = FilterByPositions(views, player.PositionRB, player.PositionWR)
	mustEqualNames(t, namesInOrder(got), []string{"RB1", "WR1"})

	// Nil-Player rows are dropped.
	views = append(views, &AnnotatedView{View: &playerweekview.PlayerWeekView{}})
	got = FilterByPositions(views, player.PositionQB)
	mustEqualNames(t, namesInOrder(got), []string{"QB1"})
}

func TestFilterDrafted(t *testing.T) {
	views := []*AnnotatedView{
		newAV("Drafted", player.PositionRB, 1, 1.25, 350),
		newAV("Undrafted", player.PositionWR, 500, 0, 20),
	}
	got := FilterDrafted(views)
	mustEqualNames(t, namesInOrder(got), []string{"Drafted"})
}

func TestFilterAvailable(t *testing.T) {
	rb := newAV("RB1", player.PositionRB, 1, 1, 350)
	wr := newAV("WR1", player.PositionWR, 2, 2, 330)
	views := []*AnnotatedView{rb, wr}

	// Empty exclude: unchanged.
	if got := FilterAvailable(views, nil); len(got) != 2 {
		t.Errorf("nil exclude: got %d, want 2", len(got))
	}

	// Exclude RB1 by ID.
	got := FilterAvailable(views, []uuid.UUID{rb.View.PlayerID})
	mustEqualNames(t, namesInOrder(got), []string{"WR1"})
}

// ---------------------------------------------------------------------
// Sorts.
// ---------------------------------------------------------------------

func TestSortedByADP(t *testing.T) {
	views := []*AnnotatedView{
		newAV("undrafted", player.PositionRB, 500, 0, 5),
		newAV("first", player.PositionRB, 1, 1.25, 350),
		newAV("second", player.PositionWR, 3, 3.25, 330),
		newAV("also-undrafted", player.PositionTE, 400, 0, 10),
	}
	got := SortedByADP(views)
	// Drafted first (ascending ADP), then undrafted trailing (order among
	// undrafted is unspecified — we only assert first and second).
	names := namesInOrder(got)
	if names[0] != "first" || names[1] != "second" {
		t.Errorf("drafted order: %v", names)
	}
	if names[2] != "undrafted" && names[2] != "also-undrafted" {
		t.Errorf("undrafted should sort last: %v", names)
	}

	// Input untouched (SortedByADP returns a NEW slice).
	if views[0].Player.FullName != "undrafted" {
		t.Errorf("mutated input: first was %q", views[0].Player.FullName)
	}
}

func TestSortedByRankECR(t *testing.T) {
	views := []*AnnotatedView{
		newAV("third", player.PositionRB, 3, 3, 300),
		newAV("first", player.PositionRB, 1, 1, 350),
		newAV("second", player.PositionRB, 2, 2, 325),
	}
	got := SortedByRankECR(views)
	mustEqualNames(t, namesInOrder(got), []string{"first", "second", "third"})
}

func TestSortedByProjectedPoints(t *testing.T) {
	views := []*AnnotatedView{
		newAV("low", player.PositionRB, 3, 3, 100),
		newAV("high", player.PositionRB, 1, 1, 350),
		newAV("mid", player.PositionRB, 2, 2, 200),
	}
	got := SortedByProjectedPoints(views)
	mustEqualNames(t, namesInOrder(got), []string{"high", "mid", "low"})
}

func TestSortedByVOR(t *testing.T) {
	a := newAV("a", player.PositionRB, 1, 1, 350)
	a.VOR = 10
	b := newAV("b", player.PositionRB, 2, 2, 300)
	b.VOR = 30
	c := newAV("c", player.PositionRB, 3, 3, 200)
	c.VOR = 20

	got := SortedByVOR([]*AnnotatedView{a, b, c})
	mustEqualNames(t, namesInOrder(got), []string{"b", "c", "a"})
}

// ---------------------------------------------------------------------
// Grouping.
// ---------------------------------------------------------------------

func TestGroupByPosition(t *testing.T) {
	views := []*AnnotatedView{
		newAV("QB1", player.PositionQB, 1, 10, 300),
		newAV("RB1", player.PositionRB, 1, 1, 350),
		newAV("RB2", player.PositionRB, 2, 2, 340),
		{View: &playerweekview.PlayerWeekView{}}, // nil Player — dropped
	}
	got := GroupByPosition(views)
	if len(got[player.PositionRB]) != 2 {
		t.Errorf("RB group: got %d, want 2", len(got[player.PositionRB]))
	}
	if len(got[player.PositionQB]) != 1 {
		t.Errorf("QB group: got %d, want 1", len(got[player.PositionQB]))
	}
	if len(got[player.PositionWR]) != 0 {
		t.Errorf("WR group: got %d, want 0", len(got[player.PositionWR]))
	}
}

// ---------------------------------------------------------------------
// Annotators.
// ---------------------------------------------------------------------

func TestAnnotateADPValue(t *testing.T) {
	// Positive delta = market lets player slide past their rank (value).
	// Negative delta = market drafts earlier than rank (reach).
	value := newAV("value", player.PositionRB, 10, 25, 300) // rank 10, ADP 25 → +15
	reach := newAV("reach", player.PositionWR, 30, 10, 250) // rank 30, ADP 10 → -20
	undraft := newAV("undraft", player.PositionTE, 500, 0, 5)

	views := []*AnnotatedView{value, reach, undraft}
	AnnotateADPValue(views)

	if !approx(value.ADPDelta, 15) {
		t.Errorf("value.ADPDelta = %v, want 15", value.ADPDelta)
	}
	if !approx(reach.ADPDelta, -20) {
		t.Errorf("reach.ADPDelta = %v, want -20", reach.ADPDelta)
	}
	if undraft.ADPDelta != 0 {
		t.Errorf("undraft.ADPDelta = %v, want 0 (undefined)", undraft.ADPDelta)
	}
}

func TestAnnotateVOR_SmoothedReplacement(t *testing.T) {
	// Simulate a 12-team QB pool with projected points descending in
	// nice round numbers. Replacement = QB12. Smoothed cohort =
	// QB10, QB11, QB12, QB13 (ranks 10..13 → indices 9..12 → 0-indexed).
	// pp[i] = 400 - i*10, i=0..14 → 400, 390, 380, ..., 260.
	views := make([]*AnnotatedView, 15)
	for i := range 15 {
		views[i] = newAV("QB"+string(rune('A'+i)), player.PositionQB, float64(i+1), float64(i+1), 400-float64(i)*10)
	}
	roster := RosterConfig{
		ReplacementByPosition: map[player.Position]int{player.PositionQB: 12},
	}

	AnnotateVOR(views, roster)

	// Expected replacement projection: mean of ranks 10,11,12,13 = mean of pp[9,10,11,12]
	// = mean(310, 300, 290, 280) = 295.
	// Top QB (pp=400): VOR = 400 - 295 = 105.
	// Sanity: QB #12 (pp=290): VOR = 290 - 295 = -5.
	if !approx(views[0].VOR, 105) {
		t.Errorf("QB1 VOR = %v, want 105", views[0].VOR)
	}
	if !approx(views[11].VOR, -5) {
		t.Errorf("QB12 VOR = %v, want -5", views[11].VOR)
	}
}

func TestAnnotateVOR_FewerPlayersThanReplacementRank(t *testing.T) {
	// Only 3 QBs but replacement rank = 12. Fall-back baseline is the
	// last player's projection (last player VOR = 0; others positive).
	views := []*AnnotatedView{
		newAV("QB1", player.PositionQB, 1, 1, 300),
		newAV("QB2", player.PositionQB, 2, 2, 250),
		newAV("QB3", player.PositionQB, 3, 3, 200),
	}
	roster := RosterConfig{
		ReplacementByPosition: map[player.Position]int{player.PositionQB: 12},
	}
	AnnotateVOR(views, roster)

	if !approx(views[0].VOR, 100) { // 300 - 200
		t.Errorf("QB1 VOR = %v, want 100", views[0].VOR)
	}
	if !approx(views[2].VOR, 0) {
		t.Errorf("QB3 VOR = %v, want 0", views[2].VOR)
	}
}

func TestAnnotateVOR_MissingPositionEntry(t *testing.T) {
	// K has no replacement entry — VOR stays at zero.
	views := []*AnnotatedView{
		newAV("K1", player.PositionK, 1, 100, 150),
	}
	roster := RosterConfig{
		ReplacementByPosition: map[player.Position]int{player.PositionQB: 12},
	}
	AnnotateVOR(views, roster)

	if views[0].VOR != 0 {
		t.Errorf("K1 VOR = %v, want 0", views[0].VOR)
	}
}

func TestAnnotatePositionalTierBreaks(t *testing.T) {
	// Three RBs with a clear cliff between the second and third.
	views := []*AnnotatedView{
		newAV("Elite RB", player.PositionRB, 1, 1, 350),
		newAV("Solid RB", player.PositionRB, 2, 5, 340), // small drop, no break
		newAV("Falloff RB", player.PositionRB, 3, 25, 200), // big drop from Solid → this position
	}
	AnnotatePositionalTierBreaks(views, 30)

	// Sorted by ProjectedPoints DESC → [350, 340, 200].
	// Deltas → [-10, -140]. Threshold 30 catches |-140| = break at idx=1.
	// Sorted[1] is "Solid RB" (the LAST player before the drop).
	// Find it in the original slice.
	var solid *AnnotatedView
	for _, v := range views {
		if v.Player.FullName == "Solid RB" {
			solid = v
			break
		}
	}
	if !solid.TierBreak {
		t.Errorf("Solid RB should be flagged as tier break")
	}
	if !approx(solid.TierBreakPts, 140) {
		t.Errorf("Solid RB break magnitude = %v, want 140", solid.TierBreakPts)
	}

	// Elite RB has only a 10-point drop next — no break.
	var elite *AnnotatedView
	for _, v := range views {
		if v.Player.FullName == "Elite RB" {
			elite = v
			break
		}
	}
	if elite.TierBreak {
		t.Errorf("Elite RB should NOT be flagged (drop below threshold)")
	}
}

func TestAnnotatePositionalTierBreaks_ZeroThresholdIsNoOp(t *testing.T) {
	views := []*AnnotatedView{
		newAV("a", player.PositionRB, 1, 1, 350),
		newAV("b", player.PositionRB, 2, 5, 100),
	}
	AnnotatePositionalTierBreaks(views, 0)
	for _, v := range views {
		if v.TierBreak {
			t.Errorf("%s should not be flagged when threshold=0", v.Player.FullName)
		}
	}
}

// ---------------------------------------------------------------------
// BuildBoard — end-to-end composition against fake readers.
// ---------------------------------------------------------------------

// readerViewFake implements playerweekview.ReadWriter for BuildBoard
// tests. Only List is exercised; the other methods error to catch
// accidental use.
type readerViewFake struct {
	rows []*playerweekview.PlayerWeekView
}

func (f *readerViewFake) Get(context.Context, playerweekview.Key) (*playerweekview.PlayerWeekView, error) {
	return nil, errors.New("readerViewFake: Get not used")
}
func (f *readerViewFake) List(context.Context, playerweekview.Filter) ([]*playerweekview.PlayerWeekView, error) {
	return f.rows, nil
}
func (f *readerViewFake) Save(context.Context, *playerweekview.PlayerWeekView) error {
	return errors.New("readerViewFake: Save not used")
}
func (f *readerViewFake) SaveBatch(context.Context, []*playerweekview.PlayerWeekView) error {
	return errors.New("readerViewFake: SaveBatch not used")
}

// readerPlayerFake implements player.ReadWriter for BuildBoard tests.
type readerPlayerFake struct {
	rows []*player.Player
}

func (f *readerPlayerFake) Get(context.Context, uuid.UUID) (*player.Player, error) {
	return nil, errors.New("readerPlayerFake: Get not used")
}
func (f *readerPlayerFake) List(context.Context, player.Filter) ([]*player.Player, error) {
	return f.rows, nil
}
func (f *readerPlayerFake) Save(context.Context, *player.Player) error {
	return errors.New("readerPlayerFake: Save not used")
}
func (f *readerPlayerFake) SaveBatch(context.Context, []*player.Player) error {
	return errors.New("readerPlayerFake: SaveBatch not used")
}

func TestBuildBoard_HappyPath(t *testing.T) {
	// Two players, two PWV rows. BuildBoard should join, annotate,
	// filter (drop undrafted), and sort by ADP.
	rbID, wrID := uuid.New(), uuid.New()
	players := []*player.Player{
		{ID: rbID, FullName: "Bijan", Position: player.PositionRB},
		{ID: wrID, FullName: "Puka", Position: player.PositionWR},
	}
	views := []*playerweekview.PlayerWeekView{
		{PlayerID: rbID, RankECR: 12, ADP: 1.75, ProjectedPoints: 369.88, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: wrID, RankECR: 8, ADP: 3.75, ProjectedPoints: 339.8, ScoringFormat: playerweekview.ScoringPPR},
	}
	reg := NewRegistry(
		nil,
		player.NewService(&readerPlayerFake{rows: players}),
		nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}),
		nil,
	)

	board, err := BuildBoard(context.Background(), reg, BoardOptions{
		SeasonID:      2026,
		Week:          0,
		ScoringFormat: playerweekview.ScoringPPR,
		Roster:        FratasyRoster(),
	})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 2 {
		t.Fatalf("board length = %d, want 2", len(board))
	}
	// SortedByADP: Bijan (1.75) before Puka (3.75).
	if board[0].Player.FullName != "Bijan" || board[1].Player.FullName != "Puka" {
		t.Errorf("order = %v, want [Bijan, Puka]", namesInOrder(board))
	}
	// ADPDelta populated: Bijan = ADP(1.75) - RankECR(12) = -10.25
	// (market drafts her earlier than her flex-composite rank).
	if !approx(board[0].ADPDelta, -10.25) {
		t.Errorf("Bijan ADPDelta = %v, want -10.25", board[0].ADPDelta)
	}
}

func TestBuildBoard_DropsUnmatchedViews(t *testing.T) {
	// One PWV row references a player that isn't in the Player set →
	// should be dropped silently.
	ghostID := uuid.New()
	realID := uuid.New()
	players := []*player.Player{{ID: realID, FullName: "Real", Position: player.PositionRB}}
	views := []*playerweekview.PlayerWeekView{
		{PlayerID: realID, ADP: 1, ProjectedPoints: 300, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: ghostID, ADP: 2, ProjectedPoints: 250, ScoringFormat: playerweekview.ScoringPPR},
	}
	reg := NewRegistry(nil,
		player.NewService(&readerPlayerFake{rows: players}), nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}), nil,
	)

	board, err := BuildBoard(context.Background(), reg, BoardOptions{Roster: FratasyRoster()})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 1 || board[0].Player.FullName != "Real" {
		t.Errorf("orphan view should be dropped: got %v", namesInOrder(board))
	}
}

func TestBuildBoard_UndraftedFilteredByDefault(t *testing.T) {
	realID, undraftedID := uuid.New(), uuid.New()
	players := []*player.Player{
		{ID: realID, FullName: "Drafted", Position: player.PositionRB},
		{ID: undraftedID, FullName: "Undrafted", Position: player.PositionRB},
	}
	views := []*playerweekview.PlayerWeekView{
		{PlayerID: realID, ADP: 5, ProjectedPoints: 300, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: undraftedID, ADP: 0, ProjectedPoints: 100, ScoringFormat: playerweekview.ScoringPPR},
	}
	reg := NewRegistry(nil,
		player.NewService(&readerPlayerFake{rows: players}), nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}), nil,
	)

	// Default: IncludeUndrafted=false → undrafted row dropped.
	board, err := BuildBoard(context.Background(), reg, BoardOptions{Roster: FratasyRoster()})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 1 || board[0].Player.FullName != "Drafted" {
		t.Errorf("default should drop undrafted: %v", namesInOrder(board))
	}

	// IncludeUndrafted=true → both included.
	board, err = BuildBoard(context.Background(), reg, BoardOptions{
		Roster:           FratasyRoster(),
		IncludeUndrafted: true,
	})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 2 {
		t.Errorf("include undrafted: len=%d, want 2", len(board))
	}
}
