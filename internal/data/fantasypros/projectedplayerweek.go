package fantasypros

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
	wire "github.com/jessemolina/pigskin/pkg/fantasypros"
)

// ProjectedPlayerWeekReader implements projectedplayerweek.Upstream. It
// fans out over positions on FantasyPros' /projections endpoint and
// returns per-row partial *ProjectedPlayerWeek values populated with the
// raw stat categories the source publishes.
//
// Projected points (points, points_ppr, points_half) from the wire are
// intentionally NOT persisted here — pigskin's compute path multiplies
// this raw stat line against a league's ScoringSettings to derive
// per-league projected points via biz.ComputeProjectedFantasyPoints
// (ADR-010, ADR-014). Persisting a source-computed points column would
// re-introduce the coupling ADR-014 dissolved.
type ProjectedPlayerWeekReader struct {
	client   *wire.Client
	resolver *Resolver

	// season and format scope the walk. Format is passed to the wire
	// call as a display concern only — every projection row carries all
	// three formats' points and the raw stat line the compute path
	// consumes; the raw line is format-independent.
	season int
	format wire.ScoringFormat
}

// NewProjectedPlayerWeekReader constructs a FantasyPros-backed upstream
// for the given season + scoring format. Format is a display concern
// for the wire call (see the type doc for why).
func NewProjectedPlayerWeekReader(client *wire.Client, resolver *Resolver, season int, format wire.ScoringFormat) *ProjectedPlayerWeekReader {
	return &ProjectedPlayerWeekReader{
		client:   client,
		resolver: resolver,
		season:   season,
		format:   format,
	}
}

// Static conformance check.
var _ projectedplayerweek.Upstream = (*ProjectedPlayerWeekReader)(nil)

// List walks the projections response across every position slice
// (one call per position — ADR-012 §3 D6) and returns one partial per
// unique (canonical PlayerID) found. filter.PlayerID is applied
// post-fetch.
func (r *ProjectedPlayerWeekReader) List(ctx context.Context, filter projectedplayerweek.Filter) ([]*projectedplayerweek.ProjectedPlayerWeek, error) {
	week := filter.Week

	byID := map[uuid.UUID]*projectedplayerweek.ProjectedPlayerWeek{}
	for _, pos := range projectionSlicesFor("") {
		resp, err := r.client.GetProjections(ctx, r.season, week, r.format, pos)
		if err != nil {
			return nil, fmt.Errorf("fantasypros projectedplayerweek: projections %s: %w", pos, err)
		}
		for i := range resp.Players {
			row := &resp.Players[i]
			id, err := r.resolver.ResolvePlayerID(ctx, SourceFantasyPros, fantasyProsIDString(row.FPID))
			if err != nil {
				return nil, fmt.Errorf("fantasypros projectedplayerweek: resolve %d: %w", row.FPID, err)
			}
			// One (season, week, player) row per player — if the same
			// player shows up on multiple position slices (rare — usually
			// only for OP joins), the last write wins. In practice each
			// player lives in exactly one position slice.
			byID[id] = &projectedplayerweek.ProjectedPlayerWeek{
				SeasonID: r.season,
				Week:     week,
				PlayerID: id,

				PassAttempts:    row.Stats.PassAtt,
				PassCompletions: row.Stats.PassCmp,
				PassYards:       row.Stats.PassYds,
				PassTDs:         row.Stats.PassTds,
				PassInts:        row.Stats.PassInts,

				RushAttempts: row.Stats.RushAtt,
				RushYards:    row.Stats.RushYds,
				RushTDs:      row.Stats.RushTds,

				// Targets are not on the projections payload — FantasyPros
				// publishes receptions but not target volume. Left at 0.
				Receptions: row.Stats.RecRec,
				RecYards:   row.Stats.RecYds,
				RecTDs:     row.Stats.RecTds,

				// Fumbles from the wire is total projected fumbles — biz
				// treats it as the fumbles-lost approximation per the
				// domain aggregate doc.
				Fumbles:             row.Stats.Fumbles,
				TwoPointConversions: row.Stats.TwoPtTds,

				FGMade:     row.Stats.FG,
				FGAttempts: row.Stats.FGA,
				XPMade:     row.Stats.XPT,

				Sacks:        row.Stats.DefSack,
				Ints:         row.Stats.DefInt,
				FumRec:       row.Stats.DefFR,
				DefensiveTDs: row.Stats.DefTD,
				Safeties:     row.Stats.DefSafety,
			}
		}
	}

	out := make([]*projectedplayerweek.ProjectedPlayerWeek, 0, len(byID))
	for _, v := range byID {
		if filter.PlayerID != uuid.Nil && v.PlayerID != filter.PlayerID {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}
