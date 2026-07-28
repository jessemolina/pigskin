package yahoo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jessemolina/pigskin/internal/domain/league"
	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// LeagueReader satisfies league.Reader by fetching from Yahoo.
type LeagueReader struct {
	yc *wire.Client
}

// NewLeagueReader constructs a yahoo-backed League reader.
func NewLeagueReader(yc *wire.Client) *LeagueReader {
	return &LeagueReader{yc: yc}
}

// Get fetches a full League aggregate (metadata + Teams + Settings) in
// three yahoo calls. Yahoo has no single endpoint that returns all three
// projections; if this becomes a bottleneck, add a memoizing wrapper in
// internal/biz/.
func (r *LeagueReader) Get(ctx context.Context, id string) (*league.League, error) {
	meta, err := r.yc.GetLeague(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("yahoo league metadata: %w", err)
	}
	settings, err := r.yc.GetLeagueSettings(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("yahoo league settings: %w", err)
	}
	teams, err := r.yc.GetTeams(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("yahoo league teams: %w", err)
	}
	return translateLeague(meta, settings, teams)
}

// List is not supported by the yahoo league endpoint set (there is no
// "list all leagues" endpoint that doesn't require a user context). Sync
// fetches one league at a time via Get.
func (r *LeagueReader) List(ctx context.Context, seasonID int) ([]*league.League, error) {
	return nil, errors.New("yahoo league reader: List not supported; use Get with a known external key")
}

// translateLeague combines the three yahoo responses into one domain
// League aggregate.
func translateLeague(meta *wire.League, settings *wire.LeagueSettings, teams []wire.Team) (*league.League, error) {
	seasonID, err := strconv.Atoi(meta.Season)
	if err != nil {
		return nil, fmt.Errorf("yahoo league translate: parse season %q: %w", meta.Season, err)
	}

	lg := &league.League{
		ID:           meta.LeagueKey,
		SeasonID:     seasonID,
		Source:       league.SourceYahoo,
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

func translateSettings(s *wire.LeagueSettings) league.LeagueSettings {
	if s == nil {
		return league.LeagueSettings{}
	}
	modifiers := make(map[int]float64, len(s.StatModifiers))
	for _, m := range s.StatModifiers {
		modifiers[m.StatID] = m.Value
	}
	positions := make(map[string]int, len(s.RosterPositions))
	for _, rp := range s.RosterPositions {
		positions[rp.Position] = rp.Count
	}
	return league.LeagueSettings{
		Scoring: league.ScoringSettings{StatModifiers: modifiers},
		Roster:  league.RosterConfig{Positions: positions},
	}
}

func translateTeams(ts []wire.Team) []league.Team {
	out := make([]league.Team, 0, len(ts))
	for _, t := range ts {
		out = append(out, league.Team{
			ID:            t.TeamKey,
			Name:          t.Name,
			DraftPosition: t.DraftPosition,
		})
	}
	return out
}
