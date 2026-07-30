package v1

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/jessemolina/pigskin/internal/biz"
	filedata "github.com/jessemolina/pigskin/internal/data/file"
	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// round2 rounds a float to two decimal places at the wire boundary.
// Biz-layer arithmetic keeps full precision; the JSON response gets
// clean numbers so IEEE 754 tails like 93.04000000000002 do not leak
// to consumers. Matches the %.2f format used by admin/board.csv.
func round2(f float64) float64 {
	return math.Round(f*100) / 100
}

// --- Wire types ---

type boardResponse struct {
	Meta boardMeta   `json:"meta"`
	Rows []boardRow  `json:"rows"`
}

type boardMeta struct {
	Scope         string       `json:"scope"`
	SeasonID      int          `json:"season_id"`
	Week          int          `json:"week"`
	Format        string       `json:"format"`
	Rows          int          `json:"rows"`
	League        *leagueBrief `json:"league,omitempty"` // populated when scope resolves to a persisted league
}

type boardRow struct {
	PlayerID        string  `json:"player_id"`
	FullName        string  `json:"full_name"`
	Position        string  `json:"position"`
	NFLTeam         string  `json:"nfl_team"`
	ByeWeek         int     `json:"bye_week,omitempty"`
	InjuryStatus    string  `json:"injury_status,omitempty"`
	RankECR         float64 `json:"rank_ecr"`
	PositionRank    int     `json:"position_rank"`
	ADP             float64 `json:"adp"`
	ADPDelta        float64 `json:"adp_delta"`
	NumericTier     int     `json:"numeric_tier"`
	ProjectedPoints float64 `json:"projected_points"`
	VOR             float64 `json:"vor"`
	TierBreak       bool    `json:"tier_break"`
	TierBreakPts    float64 `json:"tier_break_pts,omitempty"`
}

// --- Handler ---

// NewBoardHandler returns GET /v1/boards/:scope — a JSON draft board
// under the given scope (tacos, fratasy, or the fallback "board").
// Mirrors the composition path of admin/board.csv but emits JSON.
//
// Query params:
//
//	format=ppr|half|std     — FantasyPros scoring format (default ppr)
//	positions=RB,WR         — comma-separated position filter (default all)
//	max_rank=N              — cap on rank_ecr (default no cap)
//	sort=adp|rank|proj|vor  — sort order (default adp)
//	include_undrafted=true  — include rows with ADP==0 (default false)
func NewBoardHandler(reg *biz.Registry, log *slog.Logger, defSeason, defWeek int) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope := c.Param("scope")
		if scope == "" {
			scope = "board"
		}

		opts, err := parseBoardOpts(c.Request.URL.Query(), defSeason, defWeek)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var leagueBriefP *leagueBrief
		if isLeagueScope(scope) {
			lg, err := reg.League.Get(c.Request.Context(), filedata.LeagueIDFor(scope))
			if err != nil {
				if errors.Is(err, league.ErrNotFound) {
					c.JSON(http.StatusNotFound, gin.H{
						"error": fmt.Sprintf("scope %q: league not synced — run POST /admin/sync/leagues first", scope),
					})
					return
				}
				log.Error("v1/boards league lookup failed", "scope", scope, "err", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			opts.LeagueScoping = lg
			b := toLeagueBrief(lg)
			leagueBriefP = &b
		}

		board, err := biz.BuildBoard(c.Request.Context(), reg, opts)
		if err != nil {
			log.Error("v1/boards build failed", "scope", scope, "err", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		rows := make([]boardRow, 0, len(board))
		for _, v := range board {
			rows = append(rows, toBoardRow(v))
		}

		logAttrs := []any{"scope", scope, "rows", len(rows), "format", string(opts.ScoringFormat)}
		if leagueBriefP != nil {
			logAttrs = append(logAttrs, "league", leagueBriefP.Name)
		}
		log.Info("v1/boards served", logAttrs...)

		c.JSON(http.StatusOK, boardResponse{
			Meta: boardMeta{
				Scope:    scope,
				SeasonID: opts.SeasonID,
				Week:     opts.Week,
				Format:   string(opts.ScoringFormat),
				Rows:     len(rows),
				League:   leagueBriefP,
			},
			Rows: rows,
		})
	}
}

// --- Helpers ---

func parseBoardOpts(q map[string][]string, defSeason, defWeek int) (biz.BoardOptions, error) {
	get := func(k string) string {
		if v, ok := q[k]; ok && len(v) > 0 {
			return v[0]
		}
		return ""
	}

	format := strings.ToLower(get("format"))
	if format == "" {
		format = "ppr"
	}

	var positions []player.Position
	if raw := get("positions"); raw != "" {
		for s := range strings.SplitSeq(raw, ",") {
			p := strings.ToUpper(strings.TrimSpace(s))
			if p == "" {
				continue
			}
			positions = append(positions, player.Position(p))
		}
	}

	var maxRank float64
	if v := get("max_rank"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return biz.BoardOptions{}, fmt.Errorf("max_rank: %w", err)
		}
		maxRank = f
	}

	sortFn := biz.SortedByADP
	switch strings.ToLower(get("sort")) {
	case "", "adp":
		sortFn = biz.SortedByADP
	case "rank", "ecr", "rank_ecr":
		sortFn = biz.SortedByRankECR
	case "proj", "projected", "projected_points":
		sortFn = biz.SortedByProjectedPoints
	case "vor":
		sortFn = biz.SortedByVOR
	default:
		return biz.BoardOptions{}, fmt.Errorf("sort: unknown value %q", get("sort"))
	}

	return biz.BoardOptions{
		SeasonID:         defSeason,
		Week:             defWeek,
		ScoringFormat:    playerweekview.ScoringFormat(format),
		Positions:        positions,
		MaxRankECR:       maxRank,
		Roster:           biz.FratasyRoster(),
		Sort:             sortFn,
		IncludeUndrafted: get("include_undrafted") == "true",
	}, nil
}

func toBoardRow(v *biz.AnnotatedView) boardRow {
	row := boardRow{
		FullName:        v.Player.FullName,
		Position:        string(v.Player.Position),
		NFLTeam:         string(v.Player.NFLTeam),
		ByeWeek:         v.Player.ByeWeek,
		InjuryStatus:    string(v.Player.InjuryStatus),
		RankECR:         round2(v.View.RankECR),
		PositionRank:    v.View.PositionRank,
		ADP:             round2(v.View.ADP),
		ADPDelta:        round2(v.ADPDelta),
		NumericTier:     v.View.NumericTier,
		ProjectedPoints: round2(v.View.ProjectedPoints),
		VOR:             round2(v.VOR),
		TierBreak:       v.TierBreak,
		TierBreakPts:    round2(v.TierBreakPts),
	}
	if v.Player != nil {
		row.PlayerID = v.View.PlayerID.String()
	}
	return row
}

// isLeagueScope mirrors admin.isLeagueScope — kept private per package
// to avoid a cross-package coupling for a two-item allow-list.
func isLeagueScope(s string) bool {
	switch strings.ToLower(s) {
	case "tacos", "fratasy":
		return true
	default:
		return false
	}
}
