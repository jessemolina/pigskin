package v1

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"

	connectrpc "connectrpc.com/connect"

	"github.com/jessemolina/pigskin/internal/biz"
	filedata "github.com/jessemolina/pigskin/internal/data/file"
	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	pb "github.com/jessemolina/pigskin/pkg/pigskinv1"
	"github.com/jessemolina/pigskin/pkg/pigskinv1/pigskinv1connect"
)

// round2 rounds a float to two decimal places at the wire boundary.
// Biz-layer arithmetic keeps full precision; the JSON response gets
// clean numbers so IEEE 754 tails do not leak to consumers.
func round2(f float64) float64 {
	return math.Round(f*100) / 100
}

// BoardsHandler implements pigskinv1connect.BoardsServiceHandler over
// biz.BuildBoard — the same composition path admin/board.csv uses,
// wrapped in Connect wire types.
type BoardsHandler struct {
	pigskinv1connect.UnimplementedBoardsServiceHandler
	registry  *biz.Registry
	log       *slog.Logger
	defSeason int
	defWeek   int
}

func newBoardsHandler(registry *biz.Registry, log *slog.Logger, defSeason, defWeek int) *BoardsHandler {
	return &BoardsHandler{registry: registry, log: log, defSeason: defSeason, defWeek: defWeek}
}

// GetBoard returns a ranked draft-decision board scoped to the given
// league. Known scopes (tacos, fratasy) resolve to a persisted League
// and populate meta.league; other scopes fall through as filename tags.
func (h *BoardsHandler) GetBoard(
	ctx context.Context,
	req *connectrpc.Request[pb.GetBoardRequest],
) (*connectrpc.Response[pb.GetBoardResponse], error) {
	scope := req.Msg.Scope
	if scope == "" {
		scope = "board"
	}

	opts, err := buildBoardOptions(req.Msg, h.defSeason, h.defWeek)
	if err != nil {
		return nil, connectrpc.NewError(connectrpc.CodeInvalidArgument, err)
	}

	var leagueBrief *pb.LeagueBrief
	if isLeagueScope(scope) {
		lg, lerr := h.registry.League.Get(ctx, filedata.LeagueIDFor(scope))
		if lerr != nil {
			if errors.Is(lerr, league.ErrNotFound) {
				return nil, connectrpc.NewError(
					connectrpc.CodeNotFound,
					fmt.Errorf("scope %q: league not synced — run POST /admin/sync/leagues first", scope),
				)
			}
			h.log.Error("v1 GetBoard league lookup failed", "scope", scope, "err", lerr)
			return nil, mapError(lerr)
		}
		opts.LeagueScoping = lg
		leagueBrief = toLeagueBrief(lg)
	}

	board, err := biz.BuildBoard(ctx, h.registry, opts)
	if err != nil {
		h.log.Error("v1 GetBoard build failed", "scope", scope, "err", err)
		return nil, mapError(err)
	}

	rows := make([]*pb.BoardRow, 0, len(board))
	for _, v := range board {
		rows = append(rows, toBoardRow(v))
	}

	logAttrs := []any{"scope", scope, "rows", len(rows), "format", string(opts.ScoringFormat)}
	if leagueBrief != nil {
		logAttrs = append(logAttrs, "league", leagueBrief.Name)
	}
	h.log.Info("v1 GetBoard served", logAttrs...)

	return connectrpc.NewResponse(&pb.GetBoardResponse{
		Meta: &pb.BoardMeta{
			Scope:    scope,
			SeasonId: int32(opts.SeasonID),
			Week:     int32(opts.Week),
			Format:   toScoringFormat(string(opts.ScoringFormat)),
			Rows:     int32(len(rows)),
			League:   leagueBrief,
		},
		Rows: rows,
	}), nil
}

// buildBoardOptions translates the wire request into biz.BoardOptions.
// Defaults propagate from operator config; the wire's zero-valued enums
// mean "default", not "invalid".
func buildBoardOptions(msg *pb.GetBoardRequest, defSeason, defWeek int) (biz.BoardOptions, error) {
	format := fromScoringFormat(msg.Format)
	if format == "" {
		format = "ppr"
	}

	positions := make([]player.Position, 0, len(msg.Positions))
	for _, p := range msg.Positions {
		trimmed := strings.ToUpper(strings.TrimSpace(p))
		if trimmed == "" {
			continue
		}
		positions = append(positions, player.Position(trimmed))
	}

	sortFn, err := fromSort(msg.Sort)
	if err != nil {
		return biz.BoardOptions{}, err
	}

	return biz.BoardOptions{
		SeasonID:         defSeason,
		Week:             defWeek,
		ScoringFormat:    playerweekview.ScoringFormat(format),
		Positions:        positions,
		MaxRankECR:       msg.MaxRank,
		Roster:           biz.FratasyRoster(),
		Sort:             sortFn,
		IncludeUndrafted: msg.IncludeUndrafted,
	}, nil
}

func toBoardRow(v *biz.AnnotatedView) *pb.BoardRow {
	row := &pb.BoardRow{
		FullName:              v.Player.FullName,
		Position:              string(v.Player.Position),
		NflTeam:               string(v.Player.NFLTeam),
		ByeWeek:               int32(v.Player.ByeWeek),
		InjuryStatus:          string(v.Player.InjuryStatus),
		RankEcr:               round2(v.View.RankECR),
		PositionRank:          int32(v.View.PositionRank),
		Adp:                   round2(v.View.ADP),
		AdpDelta:              round2(v.ADPDelta),
		NumericTier:           int32(v.View.NumericTier),
		ProjectedPoints:       round2(v.View.ProjectedPoints),
		Vor:                   round2(v.VOR),
		TierBreak:             v.TierBreak,
		TierBreakPts:          round2(v.TierBreakPts),
		LeagueRank:            int32(v.LeagueRank),
		LeaguePositionRank:    int32(v.LeaguePositionRank),
		ProjectedPointsSource: string(v.ProjectedPointsSource),
	}
	if v.Player != nil {
		row.PlayerId = v.View.PlayerID.String()
	}
	return row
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

// --- Enum translators ---

func toScoringFormat(s string) pb.ScoringFormat {
	switch strings.ToLower(s) {
	case "ppr":
		return pb.ScoringFormat_SCORING_FORMAT_PPR
	case "half":
		return pb.ScoringFormat_SCORING_FORMAT_HALF
	case "std", "standard":
		return pb.ScoringFormat_SCORING_FORMAT_STANDARD
	default:
		return pb.ScoringFormat_SCORING_FORMAT_UNSPECIFIED
	}
}

func fromScoringFormat(f pb.ScoringFormat) string {
	switch f {
	case pb.ScoringFormat_SCORING_FORMAT_PPR:
		return "ppr"
	case pb.ScoringFormat_SCORING_FORMAT_HALF:
		return "half"
	case pb.ScoringFormat_SCORING_FORMAT_STANDARD:
		return "std"
	default:
		return ""
	}
}

func fromSort(s pb.Sort) (biz.SortFunc, error) {
	switch s {
	case pb.Sort_SORT_UNSPECIFIED, pb.Sort_SORT_ADP:
		return biz.SortedByADP, nil
	case pb.Sort_SORT_RANK_ECR:
		return biz.SortedByRankECR, nil
	case pb.Sort_SORT_PROJECTED_POINTS:
		return biz.SortedByProjectedPoints, nil
	case pb.Sort_SORT_VOR:
		return biz.SortedByVOR, nil
	default:
		return nil, fmt.Errorf("sort: unknown value %v", s)
	}
}
