package v1

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/biz"
	"github.com/jessemolina/pigskin/internal/domain/league"
)

// --- Wire types ---
//
// v1 wire shapes are separate from domain types so JSON field naming
// (snake_case) is stable across future domain refactors. Kept in this
// file — one wire schema per handler pair, no shared response types.

type leagueBrief struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	SeasonID     int    `json:"season_id"`
	NumTeams     int    `json:"num_teams"`
	CurrentWeek  int    `json:"current_week"`
	DraftStatus  string `json:"draft_status"`
	LastSyncedAt string `json:"last_synced_at"`
}

type leagueDetail struct {
	leagueBrief
	Settings leagueSettingsWire `json:"settings"`
}

type leagueSettingsWire struct {
	Scoring scoringWire       `json:"scoring"`
	Roster  map[string]int    `json:"roster"`
}

type scoringWire struct {
	Passing   passingWire   `json:"passing"`
	Rushing   rushingWire   `json:"rushing"`
	Receiving receivingWire `json:"receiving"`
	Misc      miscWire      `json:"misc"`
	Kicking   kickingWire   `json:"kicking"`
	Defense   defenseWire   `json:"defense"`
}

type passingWire struct {
	PerYard        float64        `json:"per_yard"`
	PerTD          float64        `json:"per_td"`
	PerInt         float64        `json:"per_int"`
	YardageBonuses []bracketWire  `json:"yardage_bonuses"`
	Per40YardTD    float64        `json:"per_40_yard_td"`
}

type rushingWire struct {
	PerYard        float64        `json:"per_yard"`
	PerTD          float64        `json:"per_td"`
	YardageBonuses []bracketWire  `json:"yardage_bonuses"`
	Per40YardTD    float64        `json:"per_40_yard_td"`
	Per40YardPlay  float64        `json:"per_40_yard_play"`
}

type receivingWire struct {
	PerYard        float64        `json:"per_yard"`
	PerTD          float64        `json:"per_td"`
	PerReception   float64        `json:"per_reception"`
	YardageBonuses []bracketWire  `json:"yardage_bonuses"`
	Per40YardTD    float64        `json:"per_40_yard_td"`
	Per40YardPlay  float64        `json:"per_40_yard_play"`
}

type miscWire struct {
	PerFumbleLost         float64 `json:"per_fumble_lost"`
	PerTwoPointConversion float64 `json:"per_two_point_conversion"`
}

type kickingWire struct {
	PerXP       float64 `json:"per_xp"`
	PerFG0to39  float64 `json:"per_fg_0_39"`
	PerFG40to49 float64 `json:"per_fg_40_49"`
	PerFG50Plus float64 `json:"per_fg_50_plus"`
}

type defenseWire struct {
	PerSack        float64       `json:"per_sack"`
	PerInt         float64       `json:"per_int"`
	PerFumRec      float64       `json:"per_fum_rec"`
	PerDefensiveTD float64       `json:"per_defensive_td"`
	PerSafety      float64       `json:"per_safety"`
	PointsAllowed  []bracketWire `json:"points_allowed"`
}

type bracketWire struct {
	Threshold int     `json:"threshold"`
	Points    float64 `json:"points"`
}

// --- Handlers ---

// NewLeaguesListHandler returns GET /v1/leagues — the League list for
// the active season. Wraps Registry.League.List and marshals to the
// wire type. Empty result returns an empty array rather than null.
func NewLeaguesListHandler(reg *biz.Registry, log *slog.Logger, defSeason int) gin.HandlerFunc {
	return func(c *gin.Context) {
		leagues, err := reg.League.List(c.Request.Context(), defSeason)
		if err != nil {
			log.Error("v1/leagues list failed", "season", defSeason, "err", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		out := make([]leagueBrief, 0, len(leagues))
		for _, lg := range leagues {
			out = append(out, toLeagueBrief(lg))
		}
		c.JSON(http.StatusOK, gin.H{"leagues": out})
	}
}

// NewLeagueGetHandler returns GET /v1/leagues/:id — one League with
// Settings.Scoring inline. This is the ADR-014 payoff surface: a
// frontend can render "what are the Tacos rules?" without any
// additional round-trips or biz-layer translation.
func NewLeagueGetHandler(reg *biz.Registry, log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id: invalid uuid"})
			return
		}
		lg, err := reg.League.Get(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, league.ErrNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "league not found"})
				return
			}
			log.Error("v1/leagues get failed", "id", id, "err", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, toLeagueDetail(lg))
	}
}

// --- Translators ---

func toLeagueBrief(lg *league.League) leagueBrief {
	return leagueBrief{
		ID:           lg.ID.String(),
		Name:         lg.Name,
		SeasonID:     lg.SeasonID,
		NumTeams:     lg.NumTeams,
		CurrentWeek:  lg.CurrentWeek,
		DraftStatus:  string(lg.DraftStatus),
		LastSyncedAt: lg.LastSyncedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

func toLeagueDetail(lg *league.League) leagueDetail {
	return leagueDetail{
		leagueBrief: toLeagueBrief(lg),
		Settings: leagueSettingsWire{
			Scoring: toScoringWire(lg.Settings.Scoring),
			Roster:  lg.Settings.Roster.Positions,
		},
	}
}

func toScoringWire(s league.ScoringSettings) scoringWire {
	return scoringWire{
		Passing: passingWire{
			PerYard:        s.PointsPerPassYard,
			PerTD:          s.PointsPerPassTD,
			PerInt:         s.PointsPerInt,
			YardageBonuses: toBracketsWire(s.PointsPerPassBonus),
			Per40YardTD:    s.Points40YardPassTD,
		},
		Rushing: rushingWire{
			PerYard:        s.PointsPerRushYard,
			PerTD:          s.PointsPerRushTD,
			YardageBonuses: toBracketsWire(s.PointsPerRushBonus),
			Per40YardTD:    s.Points40YardRushTD,
			Per40YardPlay:  s.Points40YardRush,
		},
		Receiving: receivingWire{
			PerYard:        s.PointsPerRecYard,
			PerTD:          s.PointsPerRecTD,
			PerReception:   s.PointsPerReception,
			YardageBonuses: toBracketsWire(s.PointsPerRecBonus),
			Per40YardTD:    s.Points40YardRecTD,
			Per40YardPlay:  s.Points40YardRec,
		},
		Misc: miscWire{
			PerFumbleLost:         s.PointsPerFumbleLost,
			PerTwoPointConversion: s.PointsPerTwoPointConversion,
		},
		Kicking: kickingWire{
			PerXP:       s.PointsPerXP,
			PerFG0to39:  s.PointsPerFGMade0to39,
			PerFG40to49: s.PointsPerFGMade40to49,
			PerFG50Plus: s.PointsPerFGMade50Plus,
		},
		Defense: defenseWire{
			PerSack:        s.PointsPerSack,
			PerInt:         s.PointsPerDefInt,
			PerFumRec:      s.PointsPerFumRec,
			PerDefensiveTD: s.PointsPerDefensiveTD,
			PerSafety:      s.PointsPerSafety,
			PointsAllowed:  toBracketsWire(s.PointsAllowedBrackets),
		},
	}
}

func toBracketsWire(bs []league.Bracket) []bracketWire {
	out := make([]bracketWire, 0, len(bs))
	for _, b := range bs {
		out = append(out, bracketWire{Threshold: b.Threshold, Points: b.Points})
	}
	return out
}
