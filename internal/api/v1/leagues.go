package v1

import (
	"context"
	"log/slog"

	connectrpc "connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/jessemolina/pigskin/internal/biz"
	"github.com/jessemolina/pigskin/internal/domain/league"
	pb "github.com/jessemolina/pigskin/pkg/pigskinv1"
	"github.com/jessemolina/pigskin/pkg/pigskinv1/pigskinv1connect"
)

// LeaguesHandler implements pigskinv1connect.LeaguesServiceHandler over
// the biz Registry — reads flow through Registry.League.{List,Get}
// (postgres canonical store per ADR-013).
type LeaguesHandler struct {
	pigskinv1connect.UnimplementedLeaguesServiceHandler
	registry  *biz.Registry
	log       *slog.Logger
	defSeason int
}

func newLeaguesHandler(registry *biz.Registry, log *slog.Logger, defSeason int) *LeaguesHandler {
	return &LeaguesHandler{registry: registry, log: log, defSeason: defSeason}
}

// ListLeagues returns brief metadata for every league in the requested
// season. Zero season_id falls back to the operator default set at
// service startup (PIGSKIN_SYNC_SEASON).
func (h *LeaguesHandler) ListLeagues(
	ctx context.Context,
	req *connectrpc.Request[pb.ListLeaguesRequest],
) (*connectrpc.Response[pb.ListLeaguesResponse], error) {
	seasonID := int(req.Msg.SeasonId)
	if seasonID == 0 {
		seasonID = h.defSeason
	}

	leagues, err := h.registry.League.List(ctx, seasonID)
	if err != nil {
		h.log.Error("v1 ListLeagues failed", "season", seasonID, "err", err)
		return nil, mapError(err)
	}

	briefs := make([]*pb.LeagueBrief, 0, len(leagues))
	for _, lg := range leagues {
		briefs = append(briefs, toLeagueBrief(lg))
	}
	return connectrpc.NewResponse(&pb.ListLeaguesResponse{Leagues: briefs}), nil
}

// GetLeague returns one league with settings.scoring inline — the
// ADR-014 payoff surface.
func (h *LeaguesHandler) GetLeague(
	ctx context.Context,
	req *connectrpc.Request[pb.GetLeagueRequest],
) (*connectrpc.Response[pb.GetLeagueResponse], error) {
	id, err := uuid.Parse(req.Msg.Id)
	if err != nil {
		return nil, connectrpc.NewError(connectrpc.CodeInvalidArgument, err)
	}

	lg, err := h.registry.League.Get(ctx, id)
	if err != nil {
		if !isNotFound(err) {
			h.log.Error("v1 GetLeague failed", "id", id, "err", err)
		}
		return nil, mapError(err)
	}

	return connectrpc.NewResponse(&pb.GetLeagueResponse{
		League: toLeagueDetail(lg),
	}), nil
}

// isNotFound checks for the domain not-found error without unwrapping
// through mapError — keeps error-log noise focused on real failures.
func isNotFound(err error) bool {
	return connectrpc.CodeOf(mapError(err)) == connectrpc.CodeNotFound
}

// --- Translators — domain → proto ---

func toLeagueBrief(lg *league.League) *pb.LeagueBrief {
	return &pb.LeagueBrief{
		Id:           lg.ID.String(),
		Name:         lg.Name,
		SeasonId:     int32(lg.SeasonID),
		NumTeams:     int32(lg.NumTeams),
		CurrentWeek:  int32(lg.CurrentWeek),
		DraftStatus:  toDraftStatus(lg.DraftStatus),
		LastSyncedAt: timestamppb.New(lg.LastSyncedAt),
	}
}

func toLeagueDetail(lg *league.League) *pb.LeagueDetail {
	return &pb.LeagueDetail{
		Brief:    toLeagueBrief(lg),
		Settings: toLeagueSettings(lg.Settings),
	}
}

func toLeagueSettings(s league.LeagueSettings) *pb.LeagueSettings {
	roster := make(map[string]int32, len(s.Roster.Positions))
	for slot, count := range s.Roster.Positions {
		roster[slot] = int32(count)
	}
	return &pb.LeagueSettings{
		Scoring: toScoringSettings(s.Scoring),
		Roster:  roster,
	}
}

func toScoringSettings(s league.ScoringSettings) *pb.ScoringSettings {
	return &pb.ScoringSettings{
		Passing: &pb.PassingScoring{
			PerYard:        s.PointsPerPassYard,
			PerTd:          s.PointsPerPassTD,
			PerInt:         s.PointsPerInt,
			YardageBonuses: toBrackets(s.PointsPerPassBonus),
			Per_40YardTd:   s.Points40YardPassTD,
		},
		Rushing: &pb.RushingScoring{
			PerYard:        s.PointsPerRushYard,
			PerTd:          s.PointsPerRushTD,
			YardageBonuses: toBrackets(s.PointsPerRushBonus),
			Per_40YardTd:   s.Points40YardRushTD,
			Per_40YardPlay: s.Points40YardRush,
		},
		Receiving: &pb.ReceivingScoring{
			PerYard:        s.PointsPerRecYard,
			PerTd:          s.PointsPerRecTD,
			PerReception:   s.PointsPerReception,
			YardageBonuses: toBrackets(s.PointsPerRecBonus),
			Per_40YardTd:   s.Points40YardRecTD,
			Per_40YardPlay: s.Points40YardRec,
		},
		Misc: &pb.MiscScoring{
			PerFumbleLost:         s.PointsPerFumbleLost,
			PerTwoPointConversion: s.PointsPerTwoPointConversion,
		},
		Kicking: &pb.KickingScoring{
			PerXp:       s.PointsPerXP,
			PerFg_0_39:  s.PointsPerFGMade0to39,
			PerFg_40_49: s.PointsPerFGMade40to49,
			PerFg_50Plus: s.PointsPerFGMade50Plus,
		},
		Defense: &pb.DefenseScoring{
			PerSack:        s.PointsPerSack,
			PerInt:         s.PointsPerDefInt,
			PerFumRec:      s.PointsPerFumRec,
			PerDefensiveTd: s.PointsPerDefensiveTD,
			PerSafety:      s.PointsPerSafety,
			PointsAllowed:  toBrackets(s.PointsAllowedBrackets),
		},
	}
}

func toBrackets(bs []league.Bracket) []*pb.Bracket {
	out := make([]*pb.Bracket, 0, len(bs))
	for _, b := range bs {
		out = append(out, &pb.Bracket{Threshold: int32(b.Threshold), Points: b.Points})
	}
	return out
}

func toDraftStatus(s league.DraftStatus) pb.DraftStatus {
	switch s {
	case league.DraftPredraft:
		return pb.DraftStatus_DRAFT_STATUS_PREDRAFT
	case league.DraftInProgress:
		return pb.DraftStatus_DRAFT_STATUS_IN_PROGRESS
	case league.DraftComplete:
		return pb.DraftStatus_DRAFT_STATUS_COMPLETE
	default:
		return pb.DraftStatus_DRAFT_STATUS_UNSPECIFIED
	}
}
