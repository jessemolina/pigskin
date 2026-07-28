package yahoo

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/draft"
	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// DraftReader satisfies draft.Reader by combining three yahoo calls per
// Draft aggregate (League metadata for status, LeagueSettings for type,
// DraftResults for the picks). Bound to a Yahoo league key at
// construction — the domain identifiers on the Reader.Get calls are
// resolved via alias.
type DraftReader struct {
	yc              *wire.Client
	leagueSourceKey string
}

// NewDraftReader constructs a yahoo-backed Draft reader bound to the
// given Yahoo league key.
func NewDraftReader(yc *wire.Client, leagueSourceKey string) *DraftReader {
	return &DraftReader{yc: yc, leagueSourceKey: leagueSourceKey}
}

// Get fetches the Draft aggregate. In v0.1.0 Yahoo has a 1:1 league↔draft
// mapping, so the id and the league id resolve identically.
func (r *DraftReader) Get(ctx context.Context, id uuid.UUID) (*draft.Draft, error) {
	return r.fetch(ctx)
}

// GetByLeagueID fetches the Draft for the given league.
func (r *DraftReader) GetByLeagueID(ctx context.Context, leagueID uuid.UUID) (*draft.Draft, error) {
	return r.fetch(ctx)
}

func (r *DraftReader) fetch(ctx context.Context) (*draft.Draft, error) {
	if r.leagueSourceKey == "" {
		return nil, errors.New("yahoo draft reader: league source key not set")
	}
	meta, err := r.yc.GetLeague(ctx, r.leagueSourceKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo draft league metadata: %w", err)
	}
	settings, err := r.yc.GetLeagueSettings(ctx, r.leagueSourceKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo draft league settings: %w", err)
	}
	results, err := r.yc.GetDraftResults(ctx, r.leagueSourceKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo draft results: %w", err)
	}

	leagueUUID := resolveLeagueID(r.leagueSourceKey)
	d := &draft.Draft{
		// Draft.ID mirrors League.ID under Yahoo's 1:1 mapping; use the
		// league's canonical UUID as the draft identity for v0.1.0.
		ID:       leagueUUID,
		LeagueID: leagueUUID,
		Status:   translateDraftStatusToDomain(meta.DraftStatus),
		Type:     translateDraftType(settings),
		Picks:    make([]draft.Pick, 0, len(results)),
	}
	for _, rp := range results {
		d.Picks = append(d.Picks, draft.Pick{
			PickNumber: rp.Pick,
			Round:      rp.Round,
			TeamID:     resolveTeamID(rp.TeamKey),
			PlayerID:   resolvePlayerID(rp.PlayerKey),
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
	var f float64
	_, _ = fmt.Sscanf(s, "%f", &f)
	return f
}
