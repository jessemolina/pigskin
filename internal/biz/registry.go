package biz

import (
	"github.com/jessemolina/pigskin/internal/domain/draft"
	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerlisting"
	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
	"github.com/jessemolina/pigskin/internal/domain/season"
)

// Registry holds one *Service per domain aggregate. It is the single
// composition seam that biz-layer orchestrators and future API handlers
// use to reach domain state.
//
// Construction happens in cmd/pigskin/main.go: postgres ReadWriters are
// created, wrapped in aggregate Services, and dropped on the Registry.
// A single Registry instance lives for the process lifetime.
type Registry struct {
	Season              *season.Service
	Player              *player.Service
	League              *league.Service
	PlayerListing       *playerlisting.Service
	Draft               *draft.Service
	PlayerWeekView      *playerweekview.Service
	PlayerWeekStat      *playerweekstat.Service
	ProjectedPlayerWeek *projectedplayerweek.Service
}

// NewRegistry constructs a Registry from the given aggregate Services.
// Callers construct the Services from postgres ReadWriters and pass
// them here; the Registry itself owns no lifecycle.
func NewRegistry(
	seasonSvc *season.Service,
	playerSvc *player.Service,
	leagueSvc *league.Service,
	playerListingSvc *playerlisting.Service,
	draftSvc *draft.Service,
	playerWeekViewSvc *playerweekview.Service,
	playerWeekStatSvc *playerweekstat.Service,
	projectedPlayerWeekSvc *projectedplayerweek.Service,
) *Registry {
	return &Registry{
		Season:              seasonSvc,
		Player:              playerSvc,
		League:              leagueSvc,
		PlayerListing:       playerListingSvc,
		Draft:               draftSvc,
		PlayerWeekView:      playerWeekViewSvc,
		PlayerWeekStat:      playerWeekStatSvc,
		ProjectedPlayerWeek: projectedPlayerWeekSvc,
	}
}
