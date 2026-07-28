package yahoo

import (
	"context"
	"fmt"

	"github.com/jessemolina/pigskin/internal/domain/draft"
	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// DraftReader satisfies draft.Reader by combining three yahoo calls per
// Draft aggregate (League metadata for status, LeagueSettings for type,
// DraftResults for the picks).
type DraftReader struct {
	yc *wire.Client
}

// NewDraftReader constructs a yahoo-backed Draft reader.
func NewDraftReader(yc *wire.Client) *DraftReader {
	return &DraftReader{yc: yc}
}

// Get fetches the Draft aggregate for a given leagueKey (which is also
// Draft.ID for v0.1.0 per Yahoo's 1:1 league↔draft mapping).
func (r *DraftReader) Get(ctx context.Context, leagueKey string) (*draft.Draft, error) {
	return r.GetByLeagueID(ctx, leagueKey)
}

// GetByLeagueID fetches the Draft for the given league. Draft.ID equals
// LeagueID in v0.1.0.
func (r *DraftReader) GetByLeagueID(ctx context.Context, leagueKey string) (*draft.Draft, error) {
	meta, err := r.yc.GetLeague(ctx, leagueKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo draft league metadata: %w", err)
	}
	settings, err := r.yc.GetLeagueSettings(ctx, leagueKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo draft league settings: %w", err)
	}
	results, err := r.yc.GetDraftResults(ctx, leagueKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo draft results: %w", err)
	}

	d := &draft.Draft{
		ID:       leagueKey,
		LeagueID: leagueKey,
		Status:   translateDraftStatusToDomain(meta.DraftStatus),
		Type:     translateDraftType(settings),
		Picks:    make([]draft.Pick, 0, len(results)),
	}
	for _, rp := range results {
		d.Picks = append(d.Picks, draft.Pick{
			PickNumber: rp.Pick,
			Round:      rp.Round,
			TeamID:     rp.TeamKey,
			PlayerID:   rp.PlayerKey,
			// Cost is a string in wire.DraftResult; parse if present.
			Cost: parseCost(rp.Cost),
		})
	}
	return d, nil
}

// translateDraftStatusToDomain maps Yahoo's status string to draft.Status.
// Duplicates translateDraftStatus in league.go because that one returns
// league.DraftStatus and this returns draft.Status (different types).
func translateDraftStatusToDomain(s string) draft.Status {
	switch s {
	case "predraft":
		return draft.StatusPredraft
	case "postdraft", "complete":
		return draft.StatusComplete
	case "in_progress", "inprogress":
		return draft.StatusInProgress
	default:
		return draft.StatusPredraft
	}
}

func translateDraftType(s *wire.LeagueSettings) draft.Type {
	if s == nil {
		return draft.TypeSnake
	}
	// Yahoo returns is_auction_draft as "1" for auction, "0" for snake.
	if s.IsAuctionDraft == "1" {
		return draft.TypeAuction
	}
	// draft_type is authoritative when present.
	switch s.DraftType {
	case "auction":
		return draft.TypeAuction
	case "snake", "":
		return draft.TypeSnake
	}
	return draft.TypeSnake
}

func parseCost(s string) float64 {
	if s == "" {
		return 0
	}
	// Cost is a string in wire.DraftResult; caller may pass "" for snake.
	var f float64
	_, _ = fmt.Sscanf(s, "%f", &f)
	return f
}
