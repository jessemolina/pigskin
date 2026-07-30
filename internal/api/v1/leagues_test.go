package v1

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/league"
	pb "github.com/jessemolina/pigskin/pkg/pigskinv1"
)

// TestToLeagueDetail_ScoringInline covers the ADR-014 payoff surface —
// the full ScoringSettings must render inline in the response so a
// frontend needs one round-trip to display a league's rules.
func TestToLeagueDetail_ScoringInline(t *testing.T) {
	lg := &league.League{
		ID:           uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		SeasonID:     2026,
		Name:         "Tacos & Cerveza",
		NumTeams:     12,
		CurrentWeek:  0,
		DraftStatus:  league.DraftPredraft,
		LastSyncedAt: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC),
		Settings: league.LeagueSettings{
			Scoring: league.ScoringSettings{
				PointsPerPassYard: 0.04,
				PointsPerPassTD:   6,
				PointsPerRushYard: 0.125,
				PointsPerRushBonus: []league.Bracket{
					{Threshold: 125, Points: 3},
				},
				PointsPerReception: 1,
				PointsAllowedBrackets: []league.Bracket{
					{Threshold: 0, Points: 18},
					{Threshold: 1, Points: 15},
				},
			},
			Roster: league.RosterConfig{Positions: map[string]int{"QB": 1, "RB": 2}},
		},
	}

	got := toLeagueDetail(lg)

	if got.Brief.Id != "00000000-0000-0000-0000-000000000001" {
		t.Errorf("id: got %q", got.Brief.Id)
	}
	if got.Brief.Name != "Tacos & Cerveza" {
		t.Errorf("name: got %q", got.Brief.Name)
	}
	if got.Brief.DraftStatus != pb.DraftStatus_DRAFT_STATUS_PREDRAFT {
		t.Errorf("draft_status: got %v", got.Brief.DraftStatus)
	}
	if got.Settings.Scoring.Passing.PerTd != 6 {
		t.Errorf("pass td: got %v, want 6", got.Settings.Scoring.Passing.PerTd)
	}
	if got.Settings.Scoring.Rushing.PerYard != 0.125 {
		t.Errorf("rush yd: got %v, want 0.125", got.Settings.Scoring.Rushing.PerYard)
	}
	if len(got.Settings.Scoring.Rushing.YardageBonuses) != 1 || got.Settings.Scoring.Rushing.YardageBonuses[0].Threshold != 125 {
		t.Errorf("rush bonus: got %+v", got.Settings.Scoring.Rushing.YardageBonuses)
	}
	if got.Settings.Scoring.Receiving.PerReception != 1 {
		t.Errorf("reception: got %v, want 1", got.Settings.Scoring.Receiving.PerReception)
	}
	if len(got.Settings.Scoring.Defense.PointsAllowed) != 2 {
		t.Errorf("points allowed: got %d brackets, want 2", len(got.Settings.Scoring.Defense.PointsAllowed))
	}
	if got.Settings.Roster["QB"] != 1 {
		t.Errorf("roster: got %+v", got.Settings.Roster)
	}
	if got.Brief.LastSyncedAt.AsTime().UTC().Format(time.RFC3339) != "2026-07-30T12:00:00Z" {
		t.Errorf("last_synced_at: got %v", got.Brief.LastSyncedAt.AsTime())
	}
}

// TestToLeagueBrief_MinimalShape confirms the list endpoint's brief —
// no settings, just the fields a frontend picker needs.
func TestToLeagueBrief_MinimalShape(t *testing.T) {
	lg := &league.League{
		ID:          uuid.MustParse("00000000-0000-0000-0000-000000000002"),
		SeasonID:    2026,
		Name:        "Fratasy League",
		NumTeams:    12,
		DraftStatus: league.DraftPredraft,
	}
	got := toLeagueBrief(lg)
	if got.Name != "Fratasy League" || got.SeasonId != 2026 || got.NumTeams != 12 {
		t.Errorf("brief: %+v", got)
	}
	if got.DraftStatus != pb.DraftStatus_DRAFT_STATUS_PREDRAFT {
		t.Errorf("draft status: got %v", got.DraftStatus)
	}
}
