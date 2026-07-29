package fantasypros

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	wire "github.com/jessemolina/pigskin/pkg/fantasypros"
)

// PlayerWeekViewReader implements playerweekview.Upstream. It walks
// FantasyPros' consensus-rankings + projections endpoints and returns
// per-row partial *playerweekview.PlayerWeekView values with numeric
// fields populated from the two responses joined on canonical UUID.
//
// Narrative fields (Commentary, VerdictTag, IsBreakout, NarrativeTier,
// team grades) are left zero-valued — those come from scout adapters
// (Claude/ChatGPT) via biz merge per ADR-007 §5.
type PlayerWeekViewReader struct {
	client   *wire.Client
	resolver *Resolver

	// season and format scope the walk. week is derived from the domain
	// Filter — week=0 is the preseason snapshot; in-season weeks are
	// caller-driven (though v0.1.0 only ingests week=0).
	season  int
	format  wire.ScoringFormat
	viewFmt playerweekview.ScoringFormat
}

// NewPlayerWeekViewReader constructs a FantasyPros-backed upstream for
// the given season + scoring format.
func NewPlayerWeekViewReader(client *wire.Client, resolver *Resolver, season int, format wire.ScoringFormat) *PlayerWeekViewReader {
	return &PlayerWeekViewReader{
		client:   client,
		resolver: resolver,
		season:   season,
		format:   format,
		viewFmt:  translateScoringFormat(format),
	}
}

// Static conformance check.
var _ playerweekview.Upstream = (*PlayerWeekViewReader)(nil)

// List walks the consensus-rankings response for the position slices
// requested by the filter (OP + K + DST when filter.Position is empty),
// then walks the projections response for the same slices and merges
// the two on canonical UUID. Returns one partial per player found in
// rankings.
//
// filter.Week is honored; filter.PlayerID and filter.MaxRankECR are
// applied post-fetch. filter.ScoringFormat is ignored — the format is
// fixed at reader construction (biz builds one reader per format).
func (r *PlayerWeekViewReader) List(ctx context.Context, filter playerweekview.Filter) ([]*playerweekview.PlayerWeekView, error) {
	week := filter.Week
	slices := viewPositionSlicesFor(filter.Position)

	// Pass 1 — consensus-rankings across the requested slices.
	byID := map[uuid.UUID]*playerweekview.PlayerWeekView{}
	for _, pos := range slices {
		resp, err := r.client.GetConsensusRankings(ctx, r.season, week, r.format, pos, wire.RankingsRedraft)
		if err != nil {
			return nil, fmt.Errorf("fantasypros playerweekview: rankings %s: %w", pos, err)
		}
		for i := range resp.Players {
			row := &resp.Players[i]
			id, err := r.resolver.ResolvePlayerID(ctx, SourceFantasyPros, fantasyProsIDString(row.PlayerID))
			if err != nil {
				return nil, fmt.Errorf("fantasypros playerweekview: resolve %d: %w", row.PlayerID, err)
			}
			// Bootstrap cross-source aliases while we have the row.
			_ = r.resolver.BindAlias(ctx, id, SourceYahoo, row.PlayerYahooID)
			_ = r.resolver.BindAlias(ctx, id, SourceCBS, row.CBSPlayerID)
			_ = r.resolver.BindAlias(ctx, id, SourceSportsdata, row.SportsdataID)

			_, posRank := wire.ParsePosRank(row.PosRank)
			byID[id] = &playerweekview.PlayerWeekView{
				SeasonID:      r.season,
				Week:          week,
				PlayerID:      id,
				ScoringFormat: r.viewFmt,

				RankECR:      row.RankECR,
				RankMin:      int(row.RankMin),
				RankMax:      int(row.RankMax),
				RankStdDev:   float64(row.RankStd),
				PositionRank: posRank,
				NumericTier:  row.Tier,
				OwnershipPct: row.PlayerOwnedAvg,
			}
		}
	}

	// Pass 2 — projections across all six positions. Merge the
	// projected-points field onto the existing view rows (keyed on
	// canonical UUID). Rows the projections endpoint knows about but
	// rankings does not are skipped — rankings drives the universe.
	for _, pos := range projectionSlicesFor(filter.Position) {
		resp, err := r.client.GetProjections(ctx, r.season, week, r.format, pos)
		if err != nil {
			return nil, fmt.Errorf("fantasypros playerweekview: projections %s: %w", pos, err)
		}
		for i := range resp.Players {
			row := &resp.Players[i]
			id, err := r.resolver.ResolvePlayerID(ctx, SourceFantasyPros, fantasyProsIDString(row.FPID))
			if err != nil {
				return nil, fmt.Errorf("fantasypros playerweekview: resolve projection %d: %w", row.FPID, err)
			}
			view, ok := byID[id]
			if !ok {
				// Projections carries players not on the rankings board
				// (deep bench). Skip — rankings drives the universe.
				continue
			}
			view.ProjectedPoints = pointsForFormat(row.Stats, r.viewFmt)
		}
	}

	// Pass 3 — consensus-rankings?type=ADP&position=ALL for the ADP
	// enrichment. Draft-type rankings echo expert consensus rank; ADP-
	// type rankings echo the average draft position (decimal — 1.25 =
	// drafted 1st or 2nd overall on average) as rank_ave, with rank_std
	// carrying dispersion. Same wire type; position=ALL is required
	// because OP returns empty rows for type=ADP.
	adpResp, err := r.client.GetConsensusRankings(ctx, r.season, week, r.format, wire.PositionALL, wire.RankingsADP)
	if err != nil {
		return nil, fmt.Errorf("fantasypros playerweekview: adp: %w", err)
	}
	for i := range adpResp.Players {
		row := &adpResp.Players[i]
		id, err := r.resolver.ResolvePlayerID(ctx, SourceFantasyPros, fantasyProsIDString(row.PlayerID))
		if err != nil {
			return nil, fmt.Errorf("fantasypros playerweekview: resolve adp %d: %w", row.PlayerID, err)
		}
		view, ok := byID[id]
		if !ok {
			// ADP returns players beyond the draft board (deep bench).
			// Skip — rankings drives which players get a view row.
			continue
		}
		view.ADP = float64(row.RankAve)
		view.ADPStdDev = float64(row.RankStd)
	}

	// Assemble output; apply post-fetch filters.
	out := make([]*playerweekview.PlayerWeekView, 0, len(byID))
	for _, v := range byID {
		if filter.PlayerID != uuid.Nil && v.PlayerID != filter.PlayerID {
			continue
		}
		if filter.MaxRankECR > 0 && v.RankECR > filter.MaxRankECR {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}

// pointsForFormat picks the projected-points field matching the
// PlayerWeekView scoring format. FantasyPros returns all three
// per-format columns on every row (ADR-012 §3 D6), so this is just a
// selector — not a fetch.
func pointsForFormat(stats wire.ProjectionsStats, format playerweekview.ScoringFormat) float64 {
	switch format {
	case playerweekview.ScoringPPR:
		return stats.PointsPPR
	case playerweekview.ScoringHalfPPR:
		return stats.PointsHalf
	default:
		return stats.Points
	}
}

// viewPositionSlicesFor returns the FantasyPros position slices to fetch
// consensus-rankings from for a PlayerWeekView walk. Empty domain
// Position covers the whole roster.
func viewPositionSlicesFor(pos string) []wire.Position {
	switch pos {
	case "":
		return []wire.Position{wire.PositionOP, wire.PositionK, wire.PositionDST}
	case "K":
		return []wire.Position{wire.PositionK}
	case "DEF", "DST":
		return []wire.Position{wire.PositionDST}
	default:
		return []wire.Position{wire.PositionOP}
	}
}

// projectionSlicesFor returns the projections slices — one per position
// since the projections endpoint is one-call-per-position (ADR-012 §3 D6).
func projectionSlicesFor(pos string) []wire.Position {
	switch pos {
	case "":
		return []wire.Position{wire.PositionQB, wire.PositionRB, wire.PositionWR, wire.PositionTE, wire.PositionK, wire.PositionDST}
	case "K":
		return []wire.Position{wire.PositionK}
	case "DEF", "DST":
		return []wire.Position{wire.PositionDST}
	case "QB":
		return []wire.Position{wire.PositionQB}
	case "RB":
		return []wire.Position{wire.PositionRB}
	case "WR":
		return []wire.Position{wire.PositionWR}
	case "TE":
		return []wire.Position{wire.PositionTE}
	default:
		return []wire.Position{wire.PositionOP}
	}
}
