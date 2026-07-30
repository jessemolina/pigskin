package yahoo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/league"
	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// LeagueReader satisfies league.Reader by fetching from Yahoo. Bound to a
// single Yahoo league key at construction; the domain Reader.Get takes
// the canonical UUID which is asserted against the constructor's key via
// the alias resolver.
type LeagueReader struct {
	yc              *wire.Client
	leagueSourceKey string
}

// NewLeagueReader constructs a yahoo-backed League reader bound to the
// given Yahoo league key (e.g., "449.l.12345").
func NewLeagueReader(yc *wire.Client, leagueSourceKey string) *LeagueReader {
	return &LeagueReader{yc: yc, leagueSourceKey: leagueSourceKey}
}

// Get fetches a full League aggregate (metadata + Teams + Settings) in
// three yahoo calls. Yahoo has no single endpoint that returns all three
// projections; if this becomes a bottleneck, add a memoizing wrapper in
// internal/biz/.
func (r *LeagueReader) Get(ctx context.Context, id uuid.UUID) (*league.League, error) {
	if r.leagueSourceKey == "" {
		return nil, errors.New("yahoo league reader: league source key not set")
	}
	meta, err := r.yc.GetLeague(ctx, r.leagueSourceKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo league metadata: %w", err)
	}
	settings, err := r.yc.GetLeagueSettings(ctx, r.leagueSourceKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo league settings: %w", err)
	}
	teams, err := r.yc.GetTeams(ctx, r.leagueSourceKey)
	if err != nil {
		return nil, fmt.Errorf("yahoo league teams: %w", err)
	}
	return translateLeague(meta, settings, teams)
}

// List is not supported by the yahoo league endpoint set (there is no
// "list all leagues" endpoint that doesn't require a user context). Sync
// fetches one league at a time via Get.
func (r *LeagueReader) List(ctx context.Context, seasonID int) ([]*league.League, error) {
	return nil, errors.New("yahoo league reader: List not supported; use Get with a known league")
}

// translateLeague combines the three yahoo responses into one domain
// League aggregate.
func translateLeague(meta *wire.League, settings *wire.LeagueSettings, teams []wire.Team) (*league.League, error) {
	seasonID, err := strconv.Atoi(meta.Season)
	if err != nil {
		return nil, fmt.Errorf("yahoo league translate: parse season %q: %w", meta.Season, err)
	}

	lg := &league.League{
		ID:           resolveLeagueID(meta.LeagueKey),
		SeasonID:     seasonID,
		Name:         meta.Name,
		NumTeams:     meta.NumTeams,
		DraftStatus:  translateDraftStatus(meta.DraftStatus),
		LastSyncedAt: time.Now(),
	}
	if w, err := strconv.Atoi(meta.CurrentWeek); err == nil {
		lg.CurrentWeek = w
	}

	lg.Settings = translateSettings(settings)
	lg.Teams = translateTeams(teams)

	return lg, nil
}

func translateDraftStatus(s string) league.DraftStatus {
	switch s {
	case "predraft":
		return league.DraftPredraft
	case "postdraft", "complete":
		return league.DraftComplete
	case "in_progress", "inprogress", "midseason":
		return league.DraftInProgress
	default:
		return league.DraftPredraft
	}
}

// translateSettings converts Yahoo's league settings into the domain
// shape. Roster translates 1:1. Scoring is deliberately left empty —
// mapping Yahoo's stat_modifiers (opaque stat IDs like 4 = passing
// yards, 5 = pass TDs, ...) into league.ScoringSettings' structured
// fields requires a Yahoo-side stat-ID catalog that is not yet
// codified. When ADR-008 unblocks Yahoo access, extend this function
// with the stat-ID → field mapping. Until then, Yahoo-synced leagues
// carry roster only, and biz callers see zero scoring points.
func translateSettings(s *wire.LeagueSettings) league.LeagueSettings {
	if s == nil {
		return league.LeagueSettings{}
	}
	positions := make(map[string]int, len(s.RosterPositions))
	for _, rp := range s.RosterPositions {
		positions[rp.Position] = rp.Count
	}
	return league.LeagueSettings{
		Roster: league.RosterConfig{Positions: positions},
	}
}

func translateTeams(ts []wire.Team) []league.Team {
	out := make([]league.Team, 0, len(ts))
	for _, t := range ts {
		out = append(out, league.Team{
			ID:            resolveTeamID(t.TeamKey),
			Name:          t.Name,
			DraftPosition: t.DraftPosition,
		})
	}
	return out
}
