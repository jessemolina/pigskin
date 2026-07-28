package yahoo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/playerlisting"
	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// PlayerListingReader satisfies playerlisting.Reader by fetching from
// Yahoo's player endpoint with sub-resources for ranks + draft analysis.
// Bound to a single Yahoo league key at construction.
type PlayerListingReader struct {
	yc              *wire.Client
	leagueSourceKey string
}

// NewPlayerListingReader constructs a yahoo-backed PlayerListing reader
// bound to the given Yahoo league key.
func NewPlayerListingReader(yc *wire.Client, leagueSourceKey string) *PlayerListingReader {
	return &PlayerListingReader{yc: yc, leagueSourceKey: leagueSourceKey}
}

// List paginates through Yahoo's league player pool and projects each
// wire.Player into a domain PlayerListing (identity via LeagueID +
// PlayerID; source-provided ranking / ADP / availability).
func (r *PlayerListingReader) List(ctx context.Context, filter playerlisting.Filter) ([]*playerlisting.PlayerListing, error) {
	if r.leagueSourceKey == "" {
		return nil, errors.New("yahoo playerlisting reader: league source key not set")
	}
	if filter.LeagueID == uuid.Nil {
		return nil, errors.New("yahoo playerlisting reader: filter.LeagueID is required")
	}

	wireFilter := wire.PlayerFilter{
		Position: filter.Position,
	}
	if filter.Availability != "" {
		wireFilter.Status = availabilityToYahoo(filter.Availability)
	}

	var out []*playerlisting.PlayerListing
	err := wire.Paginate(ctx, func(page wire.Page) (bool, error) {
		batch, err := r.yc.GetPlayers(ctx, r.leagueSourceKey, wireFilter, page)
		if err != nil {
			return false, fmt.Errorf("yahoo playerlisting list page: %w", err)
		}
		for _, wp := range batch {
			out = append(out, translatePlayerListing(filter.LeagueID, wp))
		}
		return len(batch) == wire.PageSize, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// translatePlayerListing extracts the per-league projection (ranks + draft
// analysis + availability) from a wire.Player into a domain PlayerListing.
func translatePlayerListing(leagueID uuid.UUID, y wire.Player) *playerlisting.PlayerListing {
	pl := &playerlisting.PlayerListing{
		LeagueID:     leagueID,
		PlayerID:     resolvePlayerID(y.PlayerKey),
		Availability: playerlisting.AvailabilityAvailable,
		LastSyncedAt: time.Now(),
	}

	// Yahoo returns ADP + percent_drafted as strings under draft_analysis.
	if y.DraftAnalysis != nil {
		if v, err := strconv.ParseFloat(y.DraftAnalysis.AveragePick, 64); err == nil {
			pl.ADP = v
		}
		if v, err := strconv.ParseFloat(y.DraftAnalysis.PercentDrafted, 64); err == nil {
			pl.OwnershipPct = v
		}
	}

	// Yahoo's player_ranks carries multiple rank flavors — take the
	// overall rank ("OR") and position rank ("PR") when present.
	for _, r := range y.PlayerRanks {
		v, err := strconv.Atoi(r.PlayerRank.RankValue)
		if err != nil {
			continue
		}
		switch r.PlayerRank.RankType {
		case "OR", "S":
			pl.Ranking = v
		case "PR":
			pl.PositionRank = v
		}
	}

	return pl
}

// availabilityToYahoo maps domain availability to Yahoo's status query.
// Yahoo uses "A" for available, "T" for taken (rostered), "W" for waivers.
func availabilityToYahoo(a playerlisting.Availability) string {
	switch a {
	case playerlisting.AvailabilityAvailable:
		return "A"
	case playerlisting.AvailabilityDrafted:
		return "T"
	case playerlisting.AvailabilityOnWaivers:
		return "W"
	default:
		return ""
	}
}
