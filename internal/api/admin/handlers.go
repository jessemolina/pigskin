package admin

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jessemolina/pigskin/internal/biz"
)

// syncRequest is the (optional) JSON body carried on POST /admin/sync.
// Season and Week override the operator defaults if non-zero. In v0.1.0
// season is single-active and week is 0 (preseason snapshot); the body
// is accepted for forward-compatibility but v0.1.0 callers can send an
// empty body.
type syncRequest struct {
	Season int `json:"season,omitempty"`
	Week   int `json:"week,omitempty"`
}

// syncHandler wires an [http.HandlerFunc]-shaped Gin handler onto the
// operator-injected SyncService.
type syncHandler struct {
	svc        *biz.SyncService
	log        *slog.Logger
	defSeason  int
	defWeek    int
}

// NewSyncHandler constructs a handler that fires SyncService.SyncAll on
// each request. defSeason and defWeek supply values when the request
// body is empty.
func NewSyncHandler(svc *biz.SyncService, log *slog.Logger, defSeason, defWeek int) gin.HandlerFunc {
	h := &syncHandler{svc: svc, log: log, defSeason: defSeason, defWeek: defWeek}
	return h.handle
}

func (h *syncHandler) handle(c *gin.Context) {
	var req syncRequest
	// Empty body is fine — the operator can POST with no payload.
	_ = c.ShouldBindJSON(&req)
	if req.Season == 0 {
		req.Season = h.defSeason
	}

	h.log.Info("admin/sync starting", "season", req.Season, "week", req.Week)

	res, err := h.svc.SyncAll(c.Request.Context(), req.Season, req.Week)
	if err != nil {
		h.log.Error("admin/sync failed",
			"season", req.Season, "week", req.Week,
			"leagues", res.Leagues,
			"players", res.Players,
			"player_week_views", res.PlayerWeekViews,
			"projected_player_weeks", res.ProjectedPlayerWeeks,
			"err", err.Error(),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":                      err.Error(),
			"partial_leagues":            res.Leagues,
			"partial_players":            res.Players,
			"partial_week_views":         res.PlayerWeekViews,
			"partial_projected_weeks":    res.ProjectedPlayerWeeks,
		})
		return
	}

	h.log.Info("admin/sync complete",
		"season", req.Season, "week", req.Week,
		"leagues", res.Leagues,
		"players", res.Players,
		"player_week_views", res.PlayerWeekViews,
		"projected_player_weeks", res.ProjectedPlayerWeeks,
		"duration_ms", res.Duration.Milliseconds(),
	)
	c.JSON(http.StatusOK, gin.H{
		"season":                 req.Season,
		"week":                   req.Week,
		"leagues":                res.Leagues,
		"players":                res.Players,
		"player_week_views":      res.PlayerWeekViews,
		"projected_player_weeks": res.ProjectedPlayerWeeks,
		"duration_ms":            res.Duration.Milliseconds(),
	})
}

// syncLeaguesHandler wires POST /admin/sync/leagues. Runs the
// League Upstream → canonical store pass in isolation — useful when
// iterating on configs/scoring/*.yaml without paying the full
// FantasyPros sync cost.
type syncLeaguesHandler struct {
	svc       *biz.SyncService
	log       *slog.Logger
	defSeason int
}

// NewSyncLeaguesHandler returns a Gin handler for POST /admin/sync/leagues.
func NewSyncLeaguesHandler(svc *biz.SyncService, log *slog.Logger, defSeason int) gin.HandlerFunc {
	h := &syncLeaguesHandler{svc: svc, log: log, defSeason: defSeason}
	return h.handle
}

func (h *syncLeaguesHandler) handle(c *gin.Context) {
	var req syncRequest
	_ = c.ShouldBindJSON(&req)
	if req.Season == 0 {
		req.Season = h.defSeason
	}

	h.log.Info("admin/sync/leagues starting", "season", req.Season)

	n, err := h.svc.SyncLeagues(c.Request.Context(), req.Season)
	if err != nil {
		h.log.Error("admin/sync/leagues failed", "season", req.Season, "err", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.log.Info("admin/sync/leagues complete", "season", req.Season, "leagues", n)
	c.JSON(http.StatusOK, gin.H{
		"season":  req.Season,
		"leagues": n,
	})
}
