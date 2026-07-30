package biz

import (
	"context"
	"fmt"
	"time"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
)

// SyncService orchestrates ingest from source-integration adapters into
// the canonical postgres store. Constructor-injected with:
//   - The Registry — for canonical-store writes via aggregate Services
//   - One Upstream per aggregate that has sources — for wire-shaped reads
//
// Per ADR-013 the source dependencies are typed as Upstream (List-only),
// making the sync flow's direction explicit: source → biz → canonical
// store. Biz never asks a source for a specific canonical UUID.
type SyncService struct {
	registry *Registry
	leagueUp league.Upstream
	playerUp player.Upstream
	viewUp   playerweekview.Upstream
	projUp   projectedplayerweek.Upstream
}

// NewSyncService constructs a SyncService against the given Registry
// and source Upstreams. In v0.1.0 leagueUp is the file adapter and
// playerUp/viewUp/projUp come from internal/data/fantasypros/. leagueUp
// may be nil; SyncLeagues becomes a no-op in that mode. projUp may also
// be nil; SyncProjectedPlayerWeek becomes a no-op so the pipeline stays
// runnable while wiring is in flight.
func NewSyncService(r *Registry, leagueUp league.Upstream, playerUp player.Upstream, viewUp playerweekview.Upstream, projUp projectedplayerweek.Upstream) *SyncService {
	return &SyncService{registry: r, leagueUp: leagueUp, playerUp: playerUp, viewUp: viewUp, projUp: projUp}
}

// SyncResult reports the counts and duration of a SyncAll pass. Emitted
// to the operator via the /admin/sync endpoint and to structured logs.
type SyncResult struct {
	Leagues              int           `json:"leagues"`
	Players              int           `json:"players"`
	PlayerWeekViews      int           `json:"player_week_views"`
	ProjectedPlayerWeeks int           `json:"projected_player_weeks"`
	Duration             time.Duration `json:"duration_ns"`
}

// SyncAll runs the whole cross-league ingest in dependency order:
// Leagues (scoring/roster config) first, then Player identity, then
// PlayerWeekView. Season and scoring format are fixed at Upstream
// construction; the sync operates against whatever the Upstreams were
// built for.
func (s *SyncService) SyncAll(ctx context.Context, seasonID, week int) (SyncResult, error) {
	start := time.Now()
	r := SyncResult{}

	n, err := s.SyncLeagues(ctx, seasonID)
	if err != nil {
		return r, fmt.Errorf("sync leagues: %w", err)
	}
	r.Leagues = n

	n, err = s.SyncPlayer(ctx)
	if err != nil {
		return r, fmt.Errorf("sync players: %w", err)
	}
	r.Players = n

	n, err = s.SyncPlayerWeekView(ctx, seasonID, week)
	if err != nil {
		return r, fmt.Errorf("sync player_week_views: %w", err)
	}
	r.PlayerWeekViews = n

	n, err = s.SyncProjectedPlayerWeek(ctx, seasonID, week)
	if err != nil {
		return r, fmt.Errorf("sync projected_player_weeks: %w", err)
	}
	r.ProjectedPlayerWeeks = n

	r.Duration = time.Since(start)
	return r, nil
}

// SyncLeagues walks the League Upstream for the given season and
// persists the returned aggregates through the canonical League
// Service. Nil Upstream returns (0, nil) so a v0.1.0 deployment
// without a wired file adapter still works.
//
// Single-source in v0.1.0 — merge is degenerate. When a second
// source lands (Yahoo per ADR-008), fold in MergePriority alongside
// the PlayerWeekView pattern.
func (s *SyncService) SyncLeagues(ctx context.Context, seasonID int) (int, error) {
	if s.leagueUp == nil {
		return 0, nil
	}
	leagues, err := s.leagueUp.List(ctx, seasonID)
	if err != nil {
		return 0, fmt.Errorf("upstream list: %w", err)
	}
	if len(leagues) == 0 {
		return 0, nil
	}
	if err := s.registry.League.SaveBatch(ctx, leagues); err != nil {
		return 0, fmt.Errorf("save batch: %w", err)
	}
	return len(leagues), nil
}

// SyncPlayer walks the FantasyPros Player Upstream, receives partial
// *Player values with canonical UUIDs resolved via the alias table, and
// upserts them into postgres.
//
// v0.1.0 is single-source per aggregate — no merge is required. The
// shape stays honest for the v0.2 multi-source case (Sleeper adds
// injury + depth-chart fields).
func (s *SyncService) SyncPlayer(ctx context.Context) (int, error) {
	partials, err := s.playerUp.List(ctx, player.Filter{})
	if err != nil {
		return 0, fmt.Errorf("upstream list: %w", err)
	}
	if len(partials) == 0 {
		return 0, nil
	}
	if err := s.registry.Player.SaveBatch(ctx, partials); err != nil {
		return 0, fmt.Errorf("save batch: %w", err)
	}
	return len(partials), nil
}

// SyncPlayerWeekView walks the FantasyPros PlayerWeekView Upstream for
// the given (season, week), wraps each partial as a
// PartialPlayerWeekView, feeds it through MergePlayerWeekView (single-
// source in v0.1.0 — the merge is degenerate), and persists via
// playerweekview.Service.Save.
//
// The merge shape stays even though it's degenerate: it locks in the
// v0.2 pattern where FantasyPros contributes numeric fields and
// Claude/ChatGPT scouts contribute narrative fields.
func (s *SyncService) SyncPlayerWeekView(ctx context.Context, seasonID, week int) (int, error) {
	partials, err := s.viewUp.List(ctx, playerweekview.Filter{SeasonID: seasonID, Week: week})
	if err != nil {
		return 0, fmt.Errorf("upstream list: %w", err)
	}
	if len(partials) == 0 {
		return 0, nil
	}

	priority := MergePriority{DefaultOrder: []string{"fantasypros"}}
	views := make([]*playerweekview.PlayerWeekView, 0, len(partials))
	for _, v := range partials {
		merged := MergePlayerWeekView(
			[]PartialPlayerWeekView{{Source: "fantasypros", View: v}},
			priority,
		)
		if merged != nil {
			views = append(views, merged)
		}
	}
	if err := s.registry.PlayerWeekView.SaveBatch(ctx, views); err != nil {
		return 0, fmt.Errorf("save batch: %w", err)
	}
	return len(views), nil
}

// SyncProjectedPlayerWeek walks the FantasyPros ProjectedPlayerWeek
// Upstream for the given (season, week), and persists via
// projectedplayerweek.Service.SaveBatch. Nil Upstream returns (0, nil)
// so a v0.1.0 deployment without the projection wiring still boots and
// serves the non-league-scoped board.
//
// Single-source in v0.1.0 — no merge is required. When a second
// projection source lands, fold in the PartialProjectedPlayerWeek /
// MergePriority pattern PlayerWeekView already uses.
func (s *SyncService) SyncProjectedPlayerWeek(ctx context.Context, seasonID, week int) (int, error) {
	if s.projUp == nil {
		return 0, nil
	}
	partials, err := s.projUp.List(ctx, projectedplayerweek.Filter{SeasonID: seasonID, Week: week})
	if err != nil {
		return 0, fmt.Errorf("upstream list: %w", err)
	}
	if len(partials) == 0 {
		return 0, nil
	}
	if err := s.registry.ProjectedPlayerWeek.SaveBatch(ctx, partials); err != nil {
		return 0, fmt.Errorf("save batch: %w", err)
	}
	return len(partials), nil
}
