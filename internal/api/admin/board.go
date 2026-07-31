package admin

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jessemolina/pigskin/internal/biz"
	filedata "github.com/jessemolina/pigskin/internal/data/file"
	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// boardHandler serves the printable draft-board CSV. Query params
// select the scoring format, position slice, sort mode, and rank cap.
// Roster shape is currently hardcoded to Fratasy; when a second league
// is scoped a `roster=` param will dispatch.
type boardHandler struct {
	reg       *biz.Registry
	log       *slog.Logger
	defSeason int
	defWeek   int
}

// NewBoardHandler wires the GET /admin/board.csv handler over the
// injected Registry.
func NewBoardHandler(reg *biz.Registry, log *slog.Logger, defSeason, defWeek int) gin.HandlerFunc {
	h := &boardHandler{reg: reg, log: log, defSeason: defSeason, defWeek: defWeek}
	return h.handle
}

func (h *boardHandler) handle(c *gin.Context) {
	opts, filename, err := parseBoardQuery(c.Request.URL.Query(), h.defSeason, h.defWeek)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Resolve a file-authored league scope (?scope=tacos|fratasy) to
	// the persisted League. Unknown scopes fall through as plain
	// filename tags — /admin/board.csv?scope=whatever still works,
	// just without league-aware compute.
	scope := c.Request.URL.Query().Get("scope")
	if lg, err := h.resolveScopeLeague(c.Request.Context(), scope); err != nil {
		h.log.Error("admin/board scope resolve failed",
			"scope", scope, "err", err,
		)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	} else if lg != nil {
		opts.LeagueScoping = lg
	}

	board, err := biz.BuildBoard(c.Request.Context(), h.reg, opts)
	if err != nil {
		h.log.Error("admin/board build failed", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)

	if err := writeBoardCSV(c.Writer, board); err != nil {
		h.log.Error("admin/board csv write failed", "err", err)
		return
	}

	logAttrs := []any{
		"rows", len(board),
		"format", string(opts.ScoringFormat),
		"positions", opts.Positions,
		"max_rank", opts.MaxRankECR,
		"include_undrafted", opts.IncludeUndrafted,
	}
	if opts.LeagueScoping != nil {
		logAttrs = append(logAttrs, "league", opts.LeagueScoping.Name)
	}
	h.log.Info("admin/board served", logAttrs...)
}

// resolveScopeLeague treats the ?scope= param as a file-source league
// key (tacos, fratasy, ...) and looks up the persisted League by its
// deterministic UUID. Non-league scopes return (nil, nil) so the
// handler falls through to a plain (Fratasy-default) render. Missing
// leagues (never synced) return an error so the operator learns to
// run /admin/sync/leagues first rather than getting silent defaults.
func (h *boardHandler) resolveScopeLeague(ctx context.Context, scope string) (*league.League, error) {
	if !isLeagueScope(scope) {
		return nil, nil
	}
	id := filedata.LeagueIDFor(scope)
	lg, err := h.reg.League.Get(ctx, id)
	if err != nil {
		if errors.Is(err, league.ErrNotFound) {
			return nil, fmt.Errorf("scope %q: league not synced — run POST /admin/sync/leagues first", scope)
		}
		return nil, fmt.Errorf("scope %q: %w", scope, err)
	}
	return lg, nil
}

// isLeagueScope reports whether the given scope maps to a known
// file-authored league. Kept as a tiny allow-list rather than a
// filesystem scan so unknown values don't accidentally reach the
// database — the handler stays deterministic.
func isLeagueScope(s string) bool {
	switch strings.ToLower(s) {
	case "tacos", "fratasy":
		return true
	default:
		return false
	}
}

// parseBoardQuery translates URL query params into BoardOptions and a
// suggested filename. Unknown params are ignored; defaults are safe.
func parseBoardQuery(q map[string][]string, defSeason, defWeek int) (biz.BoardOptions, string, error) {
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
			return biz.BoardOptions{}, "", fmt.Errorf("max_rank: %w", err)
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
		return biz.BoardOptions{}, "", fmt.Errorf("sort: unknown value %q", get("sort"))
	}

	includeUndrafted := get("include_undrafted") == "true"

	scope := get("scope")
	if scope == "" {
		scope = "board"
	}

	opts := biz.BoardOptions{
		SeasonID:         defSeason,
		Week:             defWeek,
		ScoringFormat:    playerweekview.ScoringFormat(format),
		Positions:        positions,
		MaxRankECR:       maxRank,
		Roster:           biz.FratasyRoster(),
		Sort:             sortFn,
		IncludeUndrafted: includeUndrafted,
	}

	filename := fmt.Sprintf("%s-%s.csv", scope, time.Now().Format("2006-01-02"))
	return opts, filename, nil
}

// writeBoardCSV streams the board as CSV to w. Columns match the
// legend in docs/draft/2026/fratasy/cheatsheet.md; a trailing
// scout_tag column is left blank for hand-annotation.
func writeBoardCSV(w io.Writer, board []*biz.AnnotatedView) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	header := []string{
		"full_name", "position", "nfl_team", "bye_week", "injury_status",
		"rank_ecr", "position_rank", "adp", "adp_delta", "numeric_tier",
		"projected_points", "projected_points_source", "vor",
		"league_rank", "league_position_rank",
		"tier_break", "tier_break_pts",
		"team_ol", "team_defense", "team_env",
		"scout_tag",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, v := range board {
		row := []string{
			v.Player.FullName,
			string(v.Player.Position),
			string(v.Player.NFLTeam),
			strconv.Itoa(v.Player.ByeWeek),
			string(v.Player.InjuryStatus),
			fmt.Sprintf("%.2f", v.View.RankECR),
			strconv.Itoa(v.View.PositionRank),
			fmt.Sprintf("%.2f", v.View.ADP),
			fmt.Sprintf("%.2f", v.ADPDelta),
			strconv.Itoa(v.View.NumericTier),
			fmt.Sprintf("%.2f", v.View.ProjectedPoints),
			string(v.ProjectedPointsSource),
			fmt.Sprintf("%.2f", v.VOR),
			leagueRankCell(v.LeagueRank),
			leagueRankCell(v.LeaguePositionRank),
			strconv.FormatBool(v.TierBreak),
			fmt.Sprintf("%.2f", v.TierBreakPts),
			gradeCell(v.View.TeamOLGrade),
			gradeCell(v.View.TeamDefenseGrade),
			gradeCell(v.View.TeamFantasyEnvGrade),
			"", // scout_tag — hand-annotated
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// leagueRankCell renders a LeagueRank / LeaguePositionRank value for CSV
// output. Zero is emitted as blank so the CSV reader can distinguish
// "no league scope in play" from a legitimate rank.
func leagueRankCell(rank int) string {
	if rank == 0 {
		return ""
	}
	return strconv.Itoa(rank)
}

// gradeCell renders a Grade for CSV output. Recognized grades emit
// their signed centered ordinal (-2..+2); the zero-valued Grade emits
// an empty cell so "no scout data yet" reads as blank on paper.
func gradeCell(g playerweekview.Grade) string {
	n, ok := g.Ordinal()
	if !ok {
		return ""
	}
	return strconv.Itoa(n)
}

