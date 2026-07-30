package biz

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
	"github.com/jessemolina/pigskin/pkg/analytics"
)

// AnnotatedView is the draftprep-ready shape: a PlayerWeekView joined
// with its Player, decorated with derived numeric columns. Zero-valued
// derived fields mean "not yet computed" — each annotator populates
// one column.
type AnnotatedView struct {
	View   *playerweekview.PlayerWeekView
	Player *player.Player

	// Derived — populated by annotators.
	ADPDelta     float64 // ADP - RankECR; positive = value (market lets them slide past their rank)
	VOR          float64 // ProjectedPoints - replacement projection at this position
	TierBreak    bool    // true if a big drop in projected points follows this player in their position
	TierBreakPts float64 // magnitude of the drop (0 when TierBreak is false)

	// League-scoped ranks — populated when BoardOptions.LeagueScoping is
	// set. LeagueRank is 1-indexed overall by VOR (descending);
	// LeaguePositionRank is 1-indexed within Player.Position by VOR
	// (descending). Both stay zero when no league scope is in play so
	// consumers can distinguish "not applicable" from "rank 0."
	LeagueRank         int
	LeaguePositionRank int

	// ProjectedPointsSource labels how View.ProjectedPoints was derived
	// under the league-scoped compute path. Empty on the no-scope path
	// (the FantasyPros upstream value flows through unchanged).
	// [ProjectionSourceComputed] means exact multiplication; [ProjectionSourceEstimated]
	// means at least one bonus contribution came from approximation
	// (bracket interpolation per #59 or explosive-play averages per #60).
	ProjectedPointsSource ProjectionSource
}

// RosterConfig captures the fantasy-league shape draftprep needs to
// compute value-over-replacement. Hand-authored per league until this
// aggregate is also externalized to configs/scoring/*.yaml (parallel
// to what league.ScoringSettings already receives from the file
// Upstream). Kept in Go for now because RosterConfig here also carries
// derived replacement-rank guidance, which is analytics rather than
// pure config.
type RosterConfig struct {
	NumTeams           int
	StartersByPosition map[player.Position]int
	// ReplacementByPosition is the 1-indexed positional rank at which
	// the VOR baseline is taken. Accounts for flex-slot distribution
	// (RB and WR each pull ~40-45% of flex; TE takes the remainder).
	ReplacementByPosition map[player.Position]int
}

// FratasyRoster is the 12-team full-PPR ESPN "Fratasy" roster shape per
// docs/draft/2026/fratasy/strategy.md. 1QB / 2RB / 2WR / 1TE / 1FLEX /
// 1K / 1DEF; replacement levels account for the single flex slot's
// skew toward RB and WR.
func FratasyRoster() RosterConfig {
	return RosterConfig{
		NumTeams: 12,
		StartersByPosition: map[player.Position]int{
			player.PositionQB:  1,
			player.PositionRB:  2,
			player.PositionWR:  2,
			player.PositionTE:  1,
			player.PositionK:   1,
			player.PositionDEF: 1,
		},
		ReplacementByPosition: map[player.Position]int{
			player.PositionQB:  12,
			player.PositionRB:  30, // 24 starters + ~6 flex-share
			player.PositionWR:  30, // 24 starters + ~6 flex-share
			player.PositionTE:  15, // 12 starters + ~3 flex-share
			player.PositionK:   12,
			player.PositionDEF: 12,
		},
	}
}

// SortFunc orders a board slice. Implementations return a NEW slice
// (immutable-in style); the caller's original ordering is preserved
// so composition stages can layer sorts without disturbing upstream
// slices.
type SortFunc func(views []*AnnotatedView) []*AnnotatedView

// BoardOptions parameterizes a BuildBoard call.
type BoardOptions struct {
	SeasonID         int
	Week             int
	ScoringFormat    playerweekview.ScoringFormat
	Positions        []player.Position // empty = all positions
	MaxRankECR       float64           // 0 = no cap
	Roster           RosterConfig      // for VOR annotation
	Sort             SortFunc          // nil defaults to SortedByADP
	IncludeUndrafted bool              // if false, rows with ADP==0 are dropped
	// TierBreakThresholdPts sets the projected-points drop that flags a
	// positional tier cliff. Zero = defaultTierBreakThreshold (20 pts).
	TierBreakThresholdPts float64

	// LeagueScoping is the League whose scoring rules the board is
	// rendered under. When nil, the board uses PlayerWeekView's
	// upstream-computed ProjectedPoints as-is (the FantasyPros PPR
	// number). When non-nil, follow-up work will recompute
	// ProjectedPoints via biz.ComputeFantasyPoints over raw projected
	// stats × LeagueScoping.Settings.Scoring — see the tracking issue
	// filed with the "scoring config as Upstream" refactor for the
	// ProjectedPlayerWeek aggregate that unblocks it.
	//
	// Wired now so the composition seam is real (BuildBoard already
	// receives the target league); the recompute becomes an
	// annotator update on this same code path with no signature churn.
	LeagueScoping *league.League
}

// defaultTierBreakThreshold is the projected-points drop that marks a
// positional cliff. ~20 points across a full PPR season roughly maps
// to a 1-point-per-week drop — a meaningful floor gap.
const defaultTierBreakThreshold = 20.0

// ---------------------------------------------------------------------
// Filters — pure, return new slices.
// ---------------------------------------------------------------------

// FilterByPositions keeps only views whose Player.Position is in
// positions. Empty positions returns views unchanged. Views with a
// nil Player are dropped.
func FilterByPositions(views []*AnnotatedView, positions ...player.Position) []*AnnotatedView {
	if len(positions) == 0 {
		return views
	}
	keep := make(map[player.Position]struct{}, len(positions))
	for _, p := range positions {
		keep[p] = struct{}{}
	}
	out := make([]*AnnotatedView, 0, len(views))
	for _, v := range views {
		if v.Player == nil {
			continue
		}
		if _, ok := keep[v.Player.Position]; ok {
			out = append(out, v)
		}
	}
	return out
}

// FilterDrafted drops views with View.ADP <= 0 (undrafted deep bench).
// Used to trim the top-of-board view to players who actually go in
// drafts.
func FilterDrafted(views []*AnnotatedView) []*AnnotatedView {
	out := make([]*AnnotatedView, 0, len(views))
	for _, v := range views {
		if v.View != nil && v.View.ADP > 0 {
			out = append(out, v)
		}
	}
	return out
}

// FilterAvailable drops views whose PlayerID is in excludeIDs. Used at
// the draft table to hide already-drafted players from a live board.
func FilterAvailable(views []*AnnotatedView, excludeIDs []uuid.UUID) []*AnnotatedView {
	if len(excludeIDs) == 0 {
		return views
	}
	excl := make(map[uuid.UUID]struct{}, len(excludeIDs))
	for _, id := range excludeIDs {
		excl[id] = struct{}{}
	}
	out := make([]*AnnotatedView, 0, len(views))
	for _, v := range views {
		if v.View == nil {
			continue
		}
		if _, blocked := excl[v.View.PlayerID]; !blocked {
			out = append(out, v)
		}
	}
	return out
}

// ---------------------------------------------------------------------
// Sorts — return new slices.
// ---------------------------------------------------------------------

// SortedByADP returns views sorted ascending by ADP. Rows with ADP==0
// (undrafted) sort LAST.
func SortedByADP(views []*AnnotatedView) []*AnnotatedView {
	out := slices.Clone(views)
	slices.SortFunc(out, func(a, b *AnnotatedView) int {
		aADP, bADP := a.View.ADP, b.View.ADP
		aZero, bZero := aADP == 0, bADP == 0
		switch {
		case aZero && !bZero:
			return 1
		case !aZero && bZero:
			return -1
		case aADP < bADP:
			return -1
		case aADP > bADP:
			return 1
		}
		return 0
	})
	return out
}

// SortedByRankECR returns views sorted ascending by RankECR (1 = best).
func SortedByRankECR(views []*AnnotatedView) []*AnnotatedView {
	out := slices.Clone(views)
	slices.SortFunc(out, func(a, b *AnnotatedView) int {
		switch {
		case a.View.RankECR < b.View.RankECR:
			return -1
		case a.View.RankECR > b.View.RankECR:
			return 1
		}
		return 0
	})
	return out
}

// SortedByProjectedPoints returns views sorted DESCENDING by
// ProjectedPoints (higher = better).
func SortedByProjectedPoints(views []*AnnotatedView) []*AnnotatedView {
	out := slices.Clone(views)
	slices.SortFunc(out, func(a, b *AnnotatedView) int {
		switch {
		case a.View.ProjectedPoints > b.View.ProjectedPoints:
			return -1
		case a.View.ProjectedPoints < b.View.ProjectedPoints:
			return 1
		}
		return 0
	})
	return out
}

// SortedByVOR returns views sorted DESCENDING by VOR (higher = more
// points above replacement). Requires AnnotateVOR to have run.
func SortedByVOR(views []*AnnotatedView) []*AnnotatedView {
	out := slices.Clone(views)
	slices.SortFunc(out, func(a, b *AnnotatedView) int {
		switch {
		case a.VOR > b.VOR:
			return -1
		case a.VOR < b.VOR:
			return 1
		}
		return 0
	})
	return out
}

// ---------------------------------------------------------------------
// Grouping.
// ---------------------------------------------------------------------

// GroupByPosition partitions views by Player.Position. Views with a
// nil Player are dropped.
func GroupByPosition(views []*AnnotatedView) map[player.Position][]*AnnotatedView {
	out := make(map[player.Position][]*AnnotatedView)
	for _, v := range views {
		if v.Player == nil {
			continue
		}
		out[v.Player.Position] = append(out[v.Player.Position], v)
	}
	return out
}

// ---------------------------------------------------------------------
// Annotators — mutate in place (decorate the AnnotatedView struct).
// ---------------------------------------------------------------------

// AnnotateADPValue sets ADPDelta = ADP - RankECR on each view.
// Positive delta = the market lets the player slide past their expert
// rank (a "value pick"); negative = market drafts them earlier than
// their rank (a "reach"). Rows with ADP==0 leave ADPDelta at 0
// (undefined for undrafted players).
func AnnotateADPValue(views []*AnnotatedView) {
	for _, v := range views {
		if v.View == nil || v.View.ADP <= 0 {
			continue
		}
		v.ADPDelta = v.View.ADP - v.View.RankECR
	}
}

// AnnotateVOR sets VOR on each view = ProjectedPoints - replacement
// projection for that position. Replacement projection is smoothed
// as the mean of ProjectedPoints at positional ranks (N-2)..(N+1),
// clamped to the available range, where N is
// roster.ReplacementByPosition[pos]. Positions without a replacement
// entry get VOR=0. Callers are responsible for sorting the returned
// slice by VOR if that's the desired order.
func AnnotateVOR(views []*AnnotatedView, roster RosterConfig) {
	for pos, group := range GroupByPosition(views) {
		replRank, ok := roster.ReplacementByPosition[pos]
		if !ok || replRank <= 0 {
			continue
		}
		sorted := SortedByProjectedPoints(group)
		n := len(sorted)
		if n == 0 {
			continue
		}
		lo, hi := replRank-2, replRank+1 // 1-indexed, inclusive both sides
		if lo < 1 {
			lo = 1
		}
		if hi > n {
			hi = n
		}
		var repl float64
		if lo > n {
			// Fewer players than the replacement rank — fall back to the
			// last player as the baseline.
			repl = sorted[n-1].View.ProjectedPoints
		} else {
			cohort := make([]float64, 0, hi-lo+1)
			for i := lo - 1; i < hi; i++ { // 1-indexed → 0-indexed
				cohort = append(cohort, sorted[i].View.ProjectedPoints)
			}
			repl = analytics.Mean(cohort)
		}
		for _, av := range group {
			if av.View != nil {
				av.VOR = av.View.ProjectedPoints - repl
			}
		}
	}
}

// AnnotatePositionalTierBreaks flags players who sit at the top of a
// tier cliff — a "big drop" in projected points to the next player
// within the same position, exceeding thresholdPts.
//
// Sets TierBreak=true and TierBreakPts=(drop magnitude) on the player
// at the top of each drop. Zero or negative thresholdPts is a no-op.
func AnnotatePositionalTierBreaks(views []*AnnotatedView, thresholdPts float64) {
	if thresholdPts <= 0 {
		return
	}
	for _, group := range GroupByPosition(views) {
		sorted := SortedByProjectedPoints(group)
		pp := make([]float64, len(sorted))
		for i, v := range sorted {
			pp[i] = v.View.ProjectedPoints
		}
		// DESC-sorted → deltas are negative on drops. Breaks() is
		// sign-agnostic; threshold catches |drop|.
		deltas := analytics.Deltas(pp)
		for _, idx := range analytics.Breaks(deltas, thresholdPts) {
			sorted[idx].TierBreak = true
			sorted[idx].TierBreakPts = -deltas[idx] // positive magnitude
		}
	}
}

// ---------------------------------------------------------------------
// Composition entry point.
// ---------------------------------------------------------------------

// BuildBoard is the composition entry. Returns the ordered draft-decision
// board as a []*AnnotatedView after fetch, filter, annotate, and sort.
//
// Two data-flow variants share the annotator + sort tail:
//
//   - No-scope (opts.LeagueScoping == nil): [buildNoScopeBoard] fetches
//     PlayerWeekView as the primary row set. ProjectedPoints comes from
//     the FantasyPros PPR precomputed value (mirror-only shape per
//     ADR-006). Every position uses the same source.
//
//   - League-scoped (opts.LeagueScoping != nil): [buildLeagueBoard]
//     splits the fetch by position. Skill positions (QB/RB/WR/TE) come
//     from [projectedplayerweek.Service] — the scoreable universe under
//     the target league's rules — and are enriched with PWV market data
//     (ADP, rank_ecr, numeric_tier). Rows without matching PWV get a
//     synthesized minimal PWV so downstream annotators stay uniform.
//     Kickers and defenses come from PWV directly (pigskin doesn't
//     mirror distance-split FG projections or single-integer
//     points-allowed values yet — see #58 caveats), retaining FP PPR.
//
// The split reflects a design principle: for league-scoped views, the
// authoritative row set is "players we can score under this league's
// rules." Skill-position rows in PWV without a matching PPW would
// present as PPR values on a Tacos board — dishonest ranking. This
// architecture keeps those rows off league-scoped boards; they remain
// on the no-scope board where they were always PPR-scored.
func BuildBoard(ctx context.Context, reg *Registry, opts BoardOptions) ([]*AnnotatedView, error) {
	var (
		views []*AnnotatedView
		err   error
	)
	if opts.LeagueScoping != nil && reg.ProjectedPlayerWeek != nil {
		views, err = buildLeagueBoard(ctx, reg, opts)
	} else {
		views, err = buildNoScopeBoard(ctx, reg, opts)
	}
	if err != nil {
		return nil, err
	}

	if len(opts.Positions) > 0 {
		views = FilterByPositions(views, opts.Positions...)
	}
	if !opts.IncludeUndrafted {
		views = FilterDrafted(views)
	}

	AnnotateADPValue(views)
	AnnotateVOR(views, opts.Roster)

	threshold := opts.TierBreakThresholdPts
	if threshold == 0 {
		threshold = defaultTierBreakThreshold
	}
	AnnotatePositionalTierBreaks(views, threshold)

	// Rank annotations — only meaningful under a league scope, where
	// ProjectedPoints (and therefore VOR) actually reflect the league's
	// rules. Fills LeagueRank / LeaguePositionRank based on VOR ordering.
	if opts.LeagueScoping != nil {
		AnnotateLeagueRanks(views)
	}

	sortFn := opts.Sort
	if sortFn == nil {
		sortFn = SortedByADP
	}
	return sortFn(views), nil
}

// buildNoScopeBoard fetches PWV as the primary row set (current shape).
// PWV rows without a matching Player are dropped.
func buildNoScopeBoard(ctx context.Context, reg *Registry, opts BoardOptions) ([]*AnnotatedView, error) {
	pwvs, err := reg.PlayerWeekView.List(ctx, playerweekview.Filter{
		SeasonID:      opts.SeasonID,
		Week:          opts.Week,
		ScoringFormat: opts.ScoringFormat,
		MaxRankECR:    opts.MaxRankECR,
	})
	if err != nil {
		return nil, fmt.Errorf("build board: fetch views: %w", err)
	}

	players, err := reg.Player.List(ctx, player.Filter{})
	if err != nil {
		return nil, fmt.Errorf("build board: fetch players: %w", err)
	}
	byID := make(map[uuid.UUID]*player.Player, len(players))
	for _, p := range players {
		byID[p.ID] = p
	}

	views := make([]*AnnotatedView, 0, len(pwvs))
	for _, pwv := range pwvs {
		p, ok := byID[pwv.PlayerID]
		if !ok {
			continue
		}
		views = append(views, &AnnotatedView{View: pwv, Player: p})
	}
	return views, nil
}

// buildLeagueBoard fetches ProjectedPlayerWeek as the primary row set
// for skill positions and PlayerWeekView for K/DEF, joining Player onto
// both. Skill-position PPW rows without a matching Player are dropped;
// PPW rows without a matching PWV get a synthesized minimal View so
// downstream annotators find a non-nil pointer.
//
// MaxRankECR filter: skill positions get an implicit filter via the
// smaller PPW universe; K/DEF get the explicit filter here since PWV
// is fetched without it (needed for market enrichment of arbitrary
// skill rows).
func buildLeagueBoard(ctx context.Context, reg *Registry, opts BoardOptions) ([]*AnnotatedView, error) {
	ppws, err := reg.ProjectedPlayerWeek.List(ctx, projectedplayerweek.Filter{
		SeasonID: opts.SeasonID,
		Week:     opts.Week,
	})
	if err != nil {
		return nil, fmt.Errorf("build board: fetch projections: %w", err)
	}

	pwvs, err := reg.PlayerWeekView.List(ctx, playerweekview.Filter{
		SeasonID:      opts.SeasonID,
		Week:          opts.Week,
		ScoringFormat: opts.ScoringFormat,
		// MaxRankECR intentionally omitted — applied post-join to K/DEF
		// only, since skill positions come from PPW.
	})
	if err != nil {
		return nil, fmt.Errorf("build board: fetch views: %w", err)
	}
	pwvByPlayer := make(map[uuid.UUID]*playerweekview.PlayerWeekView, len(pwvs))
	for _, v := range pwvs {
		pwvByPlayer[v.PlayerID] = v
	}

	players, err := reg.Player.List(ctx, player.Filter{})
	if err != nil {
		return nil, fmt.Errorf("build board: fetch players: %w", err)
	}
	playersByID := make(map[uuid.UUID]*player.Player, len(players))
	for _, p := range players {
		playersByID[p.ID] = p
	}

	scoring := &opts.LeagueScoping.Settings.Scoring
	views := make([]*AnnotatedView, 0, len(ppws)+len(pwvs)/8)

	// Skill positions — PPW is authoritative.
	for _, ppw := range ppws {
		p, ok := playersByID[ppw.PlayerID]
		if !ok {
			continue
		}
		if !isSkillPosition(p.Position) {
			continue
		}
		pwv := pwvByPlayer[ppw.PlayerID]
		if pwv == nil {
			// PPW row without PWV — synthesize the identity so annotators
			// downstream don't nil-panic. ADP/rank_ecr/tier all zero,
			// which downstream filters treat as "not present."
			pwv = &playerweekview.PlayerWeekView{
				SeasonID:      opts.SeasonID,
				Week:          opts.Week,
				PlayerID:      ppw.PlayerID,
				ScoringFormat: opts.ScoringFormat,
			}
		}
		pts, source := ComputeProjectedFantasyPoints(ppw, p.Position, scoring)
		pwv.ProjectedPoints = pts
		views = append(views, &AnnotatedView{
			View:                  pwv,
			Player:                p,
			ProjectedPointsSource: source,
		})
	}

	// K/DEF — no PPW available for these positions today; retain PWV's
	// FantasyPros PPR value. Source flag stays empty as the signal to
	// board readers that these rows are NOT league-scored.
	for _, pwv := range pwvs {
		p, ok := playersByID[pwv.PlayerID]
		if !ok {
			continue
		}
		if p.Position != player.PositionK && p.Position != player.PositionDEF {
			continue
		}
		if opts.MaxRankECR > 0 && pwv.RankECR > opts.MaxRankECR {
			continue
		}
		views = append(views, &AnnotatedView{View: pwv, Player: p})
	}

	return views, nil
}

// isSkillPosition reports whether a position is one of the offensive
// skill slots (QB/RB/WR/TE). Kickers and defenses use different upstream
// shapes (distance-split FGs, points-allowed bucket distributions) that
// pigskin does not mirror today; they stay on FantasyPros' PPR
// precomputed points until those wire shapes land.
func isSkillPosition(p player.Position) bool {
	switch p {
	case player.PositionQB, player.PositionRB, player.PositionWR, player.PositionTE:
		return true
	default:
		return false
	}
}

// AnnotateLeagueRanks sets LeagueRank (1-indexed overall by VOR
// descending) and LeaguePositionRank (1-indexed within position by VOR
// descending). Assumes AnnotateVOR has already run.
func AnnotateLeagueRanks(views []*AnnotatedView) {
	// Overall rank by VOR.
	overall := SortedByVOR(views)
	for i, av := range overall {
		av.LeagueRank = i + 1
	}
	// Positional rank by VOR within each Position group.
	for _, group := range GroupByPosition(views) {
		sorted := SortedByVOR(group)
		for i, av := range sorted {
			av.LeaguePositionRank = i + 1
		}
	}
}
