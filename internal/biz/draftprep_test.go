package biz

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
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
		nil, nil,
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
		playerweekview.NewService(&readerViewFake{rows: views}), nil, nil,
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
		playerweekview.NewService(&readerViewFake{rows: views}), nil, nil,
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

// readerProjectedFake implements projectedplayerweek.ReadWriter for
// BuildBoard tests. Only List is exercised.
type readerProjectedFake struct {
	rows []*projectedplayerweek.ProjectedPlayerWeek
}

func (f *readerProjectedFake) Get(context.Context, projectedplayerweek.Key) (*projectedplayerweek.ProjectedPlayerWeek, error) {
	return nil, errors.New("readerProjectedFake: Get not used")
}
func (f *readerProjectedFake) List(context.Context, projectedplayerweek.Filter) ([]*projectedplayerweek.ProjectedPlayerWeek, error) {
	return f.rows, nil
}
func (f *readerProjectedFake) Save(context.Context, *projectedplayerweek.ProjectedPlayerWeek) error {
	return errors.New("readerProjectedFake: Save not used")
}
func (f *readerProjectedFake) SaveBatch(context.Context, []*projectedplayerweek.ProjectedPlayerWeek) error {
	return errors.New("readerProjectedFake: SaveBatch not used")
}

// TestBuildBoard_LeagueScopedOverride validates the #58 compute path:
// when opts.LeagueScoping is set, skill-position rows get
// ProjectedPoints recomputed via raw stats × league rules; K/DEF rows
// keep their upstream PPR value; LeagueRank / LeaguePositionRank are
// populated on every row from the resulting VOR ordering.
func TestBuildBoard_LeagueScopedOverride(t *testing.T) {
	rbID, wrID, qbID := uuid.New(), uuid.New(), uuid.New()
	players := []*player.Player{
		{ID: qbID, FullName: "Josh Allen", Position: player.PositionQB},
		{ID: rbID, FullName: "Bijan", Position: player.PositionRB},
		{ID: wrID, FullName: "Jefferson", Position: player.PositionWR},
	}
	// Seed PWVs with FantasyPros PPR projections. Under Tacos rules
	// (rushing 1/8, receiving 1/15) the values will diverge.
	views := []*playerweekview.PlayerWeekView{
		{PlayerID: qbID, RankECR: 5, ADP: 20, ProjectedPoints: 400, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: rbID, RankECR: 12, ADP: 2, ProjectedPoints: 300, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: wrID, RankECR: 4, ADP: 4, ProjectedPoints: 320, ScoringFormat: playerweekview.ScoringPPR},
	}
	// Raw projections tuned so Tacos-compute pushes RB up and WR down.
	// Bijan: 1500 rush + 6 rush TDs + 40 rec → 1500/8 + 6*6 + 40 = 263.5
	// Jefferson: pure-target WR — 100 rec + 1400 rec yds + 8 rec TDs
	//                              → 100 + 1400/15 + 48 ≈ 241.3
	// Allen: 4000 pass + 32 pass TDs + 550 rush + 12 rush TDs
	//        → 4000/25 + 32*6 + 550/8 + 12*6 = 160 + 192 + 68.75 + 72 = 492.75
	projs := []*projectedplayerweek.ProjectedPlayerWeek{
		{PlayerID: qbID, PassYards: 4000, PassTDs: 32, RushYards: 550, RushTDs: 12},
		{PlayerID: rbID, RushYards: 1500, RushTDs: 6, Receptions: 40, RecYards: 40},
		{PlayerID: wrID, Receptions: 100, RecYards: 1400, RecTDs: 8},
	}

	reg := NewRegistry(
		nil,
		player.NewService(&readerPlayerFake{rows: players}),
		nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}),
		nil,
		projectedplayerweek.NewService(&readerProjectedFake{rows: projs}),
	)

	scoring := tacosScoringForTest()
	lg := &league.League{Name: "Tacos", Settings: league.LeagueSettings{Scoring: *scoring}}

	board, err := BuildBoard(context.Background(), reg, BoardOptions{
		SeasonID:      2026,
		Week:          0,
		ScoringFormat: playerweekview.ScoringPPR,
		Roster:        FratasyRoster(),
		LeagueScoping: lg,
	})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 3 {
		t.Fatalf("board length = %d, want 3", len(board))
	}

	byName := map[string]*AnnotatedView{}
	for _, av := range board {
		byName[av.Player.FullName] = av
	}

	// ProjectedPoints came from the Tacos compute path (base + #60
	// explosive-play + #59 yardage-bonus approximation). Contributions
	// per position:
	//   Explosive (explosivePlayApprox × Tacos rates):
	//     QB: 12*1 + 4*3 + 3*2 + 1*3 = 33
	//     RB: 6*2 + 2*3               = 18
	//     WR: 8*1 + 3*3               = 17
	//   Yardage (positionYardageApprox scaled by player yds, interpolated
	//   to bracket, × 3 pts):
	//     QB (4000 pass yds, Tacos 400+ bracket, exact match at 400):
	//         4000 × 0.000125 = 0.5 games × 3 = 1.5
	//     RB (1500 rush yds, Tacos 125+ bracket, interp between 100/200):
	//         scaled = {100: 8.34, 200: 0.4995}; interp(125) = 6.379875 × 3
	//     WR (1400 rec yds, Tacos 145+ bracket, interp between 100/200):
	//         scaled = {100: 5.6, 200: 0.28}; interp(145) = 3.206 × 3
	// Compute yardage inline to avoid drift between test and impl rounding.
	yardageAllen := 4000.0 * 0.000125 * 3.0
	scaledBijan100 := 1500.0 * 0.00556
	scaledBijan200 := 1500.0 * 0.000333
	yardageBijan := (scaledBijan100 - 0.25*(scaledBijan100-scaledBijan200)) * 3.0
	scaledJeff100 := 1400.0 * 0.004
	scaledJeff200 := 1400.0 * 0.0002
	yardageJeff := (scaledJeff100 - 0.45*(scaledJeff100-scaledJeff200)) * 3.0
	wantAllen := 4000.0/25.0 + 32*6 + 550.0/8.0 + 12*6 + 33 + yardageAllen
	wantBijan := 1500.0/8.0 + 6*6 + 40 + 40.0/15.0 + 18 + yardageBijan
	wantJeff := 100 + 1400.0/15.0 + 8*6 + 17 + yardageJeff
	if !approx(byName["Josh Allen"].View.ProjectedPoints, wantAllen) {
		t.Errorf("Allen ProjectedPoints = %v, want ~%v", byName["Josh Allen"].View.ProjectedPoints, wantAllen)
	}
	if !approx(byName["Bijan"].View.ProjectedPoints, wantBijan) {
		t.Errorf("Bijan ProjectedPoints = %v, want ~%v", byName["Bijan"].View.ProjectedPoints, wantBijan)
	}
	if !approx(byName["Jefferson"].View.ProjectedPoints, wantJeff) {
		t.Errorf("Jefferson ProjectedPoints = %v, want ~%v", byName["Jefferson"].View.ProjectedPoints, wantJeff)
	}

	// Source flag = Estimated on every row because Tacos rules trigger
	// the #60 explosive-play approximation for skill positions.
	for _, av := range board {
		if av.ProjectedPointsSource != ProjectionSourceEstimated {
			t.Errorf("%s ProjectedPointsSource = %q, want %q",
				av.Player.FullName, av.ProjectedPointsSource, ProjectionSourceEstimated)
		}
	}

	// LeagueRank populated (1-indexed by VOR desc). With only one player
	// at each position, VOR = ProjectedPoints - self, which zeros out;
	// this test asserts that the annotations RAN (nonzero rank fields)
	// rather than asserting a specific overall ordering (which depends
	// on the smoothing math when the cohort is degenerate).
	for _, av := range board {
		if av.LeagueRank < 1 || av.LeagueRank > 3 {
			t.Errorf("%s LeagueRank = %d, want in 1..3", av.Player.FullName, av.LeagueRank)
		}
		if av.LeaguePositionRank != 1 {
			t.Errorf("%s LeaguePositionRank = %d, want 1 (sole player at position)", av.Player.FullName, av.LeaguePositionRank)
		}
	}
}

// TestBuildBoard_NoLeagueScopingLeavesProjectionsUnchanged ensures the
// no-scope path (fratasy) preserves the FantasyPros PPR values byte-for-
// byte and skips the league-rank annotations.
func TestBuildBoard_NoLeagueScopingLeavesProjectionsUnchanged(t *testing.T) {
	rbID := uuid.New()
	players := []*player.Player{
		{ID: rbID, FullName: "Bijan", Position: player.PositionRB},
	}
	views := []*playerweekview.PlayerWeekView{
		{PlayerID: rbID, RankECR: 12, ADP: 1.75, ProjectedPoints: 369.88, ScoringFormat: playerweekview.ScoringPPR},
	}
	// Projections seeded but should NOT be consulted — no LeagueScoping.
	projs := []*projectedplayerweek.ProjectedPlayerWeek{
		{PlayerID: rbID, RushYards: 9999, RushTDs: 99},
	}
	reg := NewRegistry(
		nil,
		player.NewService(&readerPlayerFake{rows: players}),
		nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}),
		nil,
		projectedplayerweek.NewService(&readerProjectedFake{rows: projs}),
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
	if len(board) != 1 {
		t.Fatalf("board length = %d, want 1", len(board))
	}
	if !approx(board[0].View.ProjectedPoints, 369.88) {
		t.Errorf("no-scope path mutated ProjectedPoints: %v", board[0].View.ProjectedPoints)
	}
	if board[0].LeagueRank != 0 || board[0].LeaguePositionRank != 0 {
		t.Errorf("no-scope path populated LeagueRank/PositionRank: %d/%d", board[0].LeagueRank, board[0].LeaguePositionRank)
	}
	if board[0].ProjectedPointsSource != "" {
		t.Errorf("no-scope path populated ProjectedPointsSource: %q", board[0].ProjectedPointsSource)
	}
}

// TestBuildBoard_LeagueScoped_DropsSkillWithoutPPW validates the deeper
// architectural fix: under a league scope, skill-position rows that
// exist in PlayerWeekView but have no matching ProjectedPlayerWeek get
// dropped from the board. Rationale: the authoritative row set for a
// league-scoped view is "players we can score under this league's
// rules." PWV-only skill rows would fall back to a PPR value, producing
// a mixed-scoring board. K/DEF are unaffected because they never had
// PPW coverage.
func TestBuildBoard_LeagueScoped_DropsSkillWithoutPPW(t *testing.T) {
	scored, unscored := uuid.New(), uuid.New()
	players := []*player.Player{
		{ID: scored, FullName: "Scored RB", Position: player.PositionRB},
		{ID: unscored, FullName: "Unscored RB", Position: player.PositionRB},
	}
	views := []*playerweekview.PlayerWeekView{
		// Both RBs appear in PWV with ADP + rank.
		{PlayerID: scored, RankECR: 10, ADP: 1.5, ProjectedPoints: 300, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: unscored, RankECR: 25, ADP: 5.0, ProjectedPoints: 200, ScoringFormat: playerweekview.ScoringPPR},
	}
	// Only the scored RB has a PPW — the unscored one falls off the
	// tacos board because we can't compute Tacos points for them.
	projs := []*projectedplayerweek.ProjectedPlayerWeek{
		{PlayerID: scored, RushYards: 1200, RushTDs: 8},
	}
	reg := NewRegistry(
		nil,
		player.NewService(&readerPlayerFake{rows: players}),
		nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}),
		nil,
		projectedplayerweek.NewService(&readerProjectedFake{rows: projs}),
	)

	scoring := tacosScoringForTest()
	lg := &league.League{Name: "Tacos", Settings: league.LeagueSettings{Scoring: *scoring}}

	board, err := BuildBoard(context.Background(), reg, BoardOptions{
		SeasonID:      2026,
		Week:          0,
		ScoringFormat: playerweekview.ScoringPPR,
		Roster:        FratasyRoster(),
		LeagueScoping: lg,
	})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 1 {
		t.Fatalf("board length = %d, want 1 (unscored RB should be dropped)", len(board))
	}
	if board[0].Player.FullName != "Scored RB" {
		t.Errorf("board[0] = %q, want Scored RB", board[0].Player.FullName)
	}
	if board[0].ProjectedPointsSource != ProjectionSourceEstimated {
		t.Errorf("scored RB source: got %q, want %q", board[0].ProjectedPointsSource, ProjectionSourceEstimated)
	}
}

// TestBuildBoard_LeagueScoped_KeepsKickerAndDefFromPWV validates that
// K/DEF rows still populate the league-scoped board even though they
// have no PPW analog. Their ProjectedPoints stays at the upstream PPR
// value; source flag stays blank (the signal that they're not
// league-scored).
func TestBuildBoard_LeagueScoped_KeepsKickerAndDefFromPWV(t *testing.T) {
	rbID, kID, defID := uuid.New(), uuid.New(), uuid.New()
	players := []*player.Player{
		{ID: rbID, FullName: "RB1", Position: player.PositionRB},
		{ID: kID, FullName: "K1", Position: player.PositionK},
		{ID: defID, FullName: "DEF1", Position: player.PositionDEF},
	}
	views := []*playerweekview.PlayerWeekView{
		{PlayerID: rbID, RankECR: 10, ADP: 1.5, ProjectedPoints: 300, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: kID, RankECR: 100, ADP: 15.0, ProjectedPoints: 140, ScoringFormat: playerweekview.ScoringPPR},
		{PlayerID: defID, RankECR: 120, ADP: 16.0, ProjectedPoints: 130, ScoringFormat: playerweekview.ScoringPPR},
	}
	projs := []*projectedplayerweek.ProjectedPlayerWeek{
		{PlayerID: rbID, RushYards: 1200, RushTDs: 8},
	}
	reg := NewRegistry(
		nil,
		player.NewService(&readerPlayerFake{rows: players}),
		nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}),
		nil,
		projectedplayerweek.NewService(&readerProjectedFake{rows: projs}),
	)

	scoring := tacosScoringForTest()
	lg := &league.League{Name: "Tacos", Settings: league.LeagueSettings{Scoring: *scoring}}

	board, err := BuildBoard(context.Background(), reg, BoardOptions{
		SeasonID:      2026,
		Week:          0,
		ScoringFormat: playerweekview.ScoringPPR,
		Roster:        FratasyRoster(),
		LeagueScoping: lg,
	})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 3 {
		t.Fatalf("board length = %d, want 3 (RB + K + DEF)", len(board))
	}
	byName := map[string]*AnnotatedView{}
	for _, av := range board {
		byName[av.Player.FullName] = av
	}
	if byName["K1"].ProjectedPointsSource != "" {
		t.Errorf("K1 source: got %q, want blank (K/DEF stay PPR)", byName["K1"].ProjectedPointsSource)
	}
	if !approx(byName["K1"].View.ProjectedPoints, 140) {
		t.Errorf("K1 ProjectedPoints: got %v, want 140 (PPR unchanged)", byName["K1"].View.ProjectedPoints)
	}
	if byName["DEF1"].ProjectedPointsSource != "" {
		t.Errorf("DEF1 source: got %q, want blank", byName["DEF1"].ProjectedPointsSource)
	}
	if byName["RB1"].ProjectedPointsSource != ProjectionSourceEstimated {
		t.Errorf("RB1 source: got %q, want %q", byName["RB1"].ProjectedPointsSource, ProjectionSourceEstimated)
	}
}

// TestBuildBoard_LeagueScoped_SynthesizesViewForPPWOnlySkill validates
// that a skill-position row with a ProjectedPlayerWeek but no
// PlayerWeekView still appears on the league-scoped board — with a
// synthesized minimal View so downstream annotators find non-nil
// pointers. Rare in practice (would be a player projections publishes
// but rankings doesn't), but the code path stays honest.
func TestBuildBoard_LeagueScoped_SynthesizesViewForPPWOnlySkill(t *testing.T) {
	skillID := uuid.New()
	players := []*player.Player{
		{ID: skillID, FullName: "PPW-only WR", Position: player.PositionWR},
	}
	// No PWV row for this player.
	var views []*playerweekview.PlayerWeekView
	projs := []*projectedplayerweek.ProjectedPlayerWeek{
		{PlayerID: skillID, Receptions: 80, RecYards: 1100, RecTDs: 7},
	}
	reg := NewRegistry(
		nil,
		player.NewService(&readerPlayerFake{rows: players}),
		nil, nil, nil,
		playerweekview.NewService(&readerViewFake{rows: views}),
		nil,
		projectedplayerweek.NewService(&readerProjectedFake{rows: projs}),
	)

	scoring := tacosScoringForTest()
	lg := &league.League{Name: "Tacos", Settings: league.LeagueSettings{Scoring: *scoring}}

	// IncludeUndrafted=true — the synthesized View has ADP=0, which
	// FilterDrafted would otherwise drop.
	board, err := BuildBoard(context.Background(), reg, BoardOptions{
		SeasonID:         2026,
		Week:             0,
		ScoringFormat:    playerweekview.ScoringPPR,
		Roster:           FratasyRoster(),
		LeagueScoping:    lg,
		IncludeUndrafted: true,
	})
	if err != nil {
		t.Fatalf("BuildBoard: %v", err)
	}
	if len(board) != 1 {
		t.Fatalf("board length = %d, want 1", len(board))
	}
	if board[0].View == nil {
		t.Fatal("synthesized View is nil")
	}
	if board[0].View.PlayerID != skillID {
		t.Errorf("synthesized View.PlayerID mismatch")
	}
	if board[0].View.ProjectedPoints == 0 {
		t.Errorf("expected non-zero ProjectedPoints from Tacos compute; got 0")
	}
	if board[0].ProjectedPointsSource != ProjectionSourceEstimated {
		t.Errorf("source: got %q, want %q", board[0].ProjectedPointsSource, ProjectionSourceEstimated)
	}
}
