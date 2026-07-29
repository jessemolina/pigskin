package fantasypros

import (
	"context"
	"fmt"

	"github.com/jessemolina/pigskin/internal/domain/player"
	wire "github.com/jessemolina/pigskin/pkg/fantasypros"
)

// PlayerReader implements player.Upstream by walking FantasyPros'
// consensus-rankings response (which carries identity + cross-source
// aliases per ADR-012 §4 D4). It is the identity-bootstrap seat — the
// first pass in the FantasyPros sync flow.
type PlayerReader struct {
	client   *wire.Client
	resolver *Resolver

	// season is fixed at construction — Filter has no field for it
	// and pigskin is single-season in v0.1.0.
	season int
	// scoring is the format used to fetch consensus-rankings. Doesn't
	// affect the Player fields (which are format-invariant), just the
	// rankings API's required query parameter.
	scoring wire.ScoringFormat
}

// NewPlayerReader constructs a FantasyPros-backed Player upstream for
// the given season + scoring format.
func NewPlayerReader(client *wire.Client, resolver *Resolver, season int, scoring wire.ScoringFormat) *PlayerReader {
	return &PlayerReader{
		client:   client,
		resolver: resolver,
		season:   season,
		scoring:  scoring,
	}
}

// Static conformance check.
var _ player.Upstream = (*PlayerReader)(nil)

// List walks the consensus-rankings response for the overall pool
// plus the K and DST slices, returning one *player.Player per row.
// Cross-source aliases (Yahoo, CBS, SportRadar) are bound in the
// same pass via r.resolver.BindAlias — that is the "free bootstrap"
// noted in ADR-012 §4.
//
// Filter is currently a signal-only: filter.Position narrows the walk
// to a single position slice (OP maps to QB+RB+WR+TE; K and DST are
// separate calls). Other Filter fields are ignored on this pass.
func (r *PlayerReader) List(ctx context.Context, filter player.Filter) ([]*player.Player, error) {
	slices := positionSlicesFor(filter.Position)

	var out []*player.Player
	seen := map[string]struct{}{} // dedupe by fantasypros source id
	for _, pos := range slices {
		resp, err := r.client.GetConsensusRankings(
			ctx,
			r.season, 0, // week=0 is the preseason snapshot; identity fields don't change with week
			r.scoring,
			pos,
			wire.RankingsRedraft,
		)
		if err != nil {
			return nil, fmt.Errorf("fantasypros player: rankings %s: %w", pos, err)
		}
		for i := range resp.Players {
			row := &resp.Players[i]
			fpID := fantasyProsIDString(row.PlayerID)
			if _, ok := seen[fpID]; ok {
				continue
			}
			seen[fpID] = struct{}{}

			p, err := r.translate(ctx, row)
			if err != nil {
				return nil, fmt.Errorf("fantasypros player %s: %w", row.PlayerName, err)
			}
			// Optional caller-side position filter (post-fetch) — respect
			// the domain filter even though it's not the endpoint's
			// filter shape.
			if filter.Position != "" && p.Position != filter.Position {
				continue
			}
			out = append(out, p)
		}
	}
	return out, nil
}

// translate converts one consensus-rankings row into a partial
// *player.Player and bootstraps cross-source aliases.
func (r *PlayerReader) translate(ctx context.Context, row *wire.RankingsPlayer) (*player.Player, error) {
	fpID := fantasyProsIDString(row.PlayerID)

	// Canonical UUID via FantasyPros primary alias.
	id, err := r.resolver.ResolvePlayerID(ctx, SourceFantasyPros, fpID)
	if err != nil {
		return nil, err
	}

	// Bootstrap cross-source aliases in the same pass. Missing values
	// short-circuit inside BindAlias.
	if err := r.resolver.BindAlias(ctx, id, SourceYahoo, row.PlayerYahooID); err != nil {
		return nil, err
	}
	if err := r.resolver.BindAlias(ctx, id, SourceCBS, row.CBSPlayerID); err != nil {
		return nil, err
	}
	if err := r.resolver.BindAlias(ctx, id, SourceSportsdata, row.SportsdataID); err != nil {
		return nil, err
	}

	return &player.Player{
		ID:       id,
		FullName: row.PlayerName,
		Position: translatePosition(row.PlayerPositionID),
		NFLTeam:  player.NFLTeam(row.PlayerTeamID),
		ByeWeek:  int(row.PlayerByeWeek),
		Active:   true,
		// FirstName / LastName not on consensus-rankings — populated
		// by the /players endpoint or Sleeper adapter when they run.
	}, nil
}

// positionSlicesFor returns the FantasyPros position slices to walk.
// An empty domain Position covers the whole roster (OP + K + DST); a
// single-position filter maps to the smallest slice that includes it.
func positionSlicesFor(pos player.Position) []wire.Position {
	switch pos {
	case "":
		return []wire.Position{wire.PositionOP, wire.PositionK, wire.PositionDST}
	case player.PositionK:
		return []wire.Position{wire.PositionK}
	case player.PositionDEF:
		return []wire.Position{wire.PositionDST}
	default:
		return []wire.Position{wire.PositionOP}
	}
}
