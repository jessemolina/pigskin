package yahoo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/player"
	wire "github.com/jessemolina/pigskin/pkg/yahoo"
)

// PlayerReader satisfies player.Reader by fetching from Yahoo Fantasy
// Sports. Yahoo's player endpoint is league-scoped, so the reader is
// bound to a single league at construction; the domain Filter no longer
// carries source-shaped fields per ADR-007.
type PlayerReader struct {
	yc              *wire.Client
	leagueSourceKey string
}

// NewPlayerReader constructs a yahoo-backed Player reader bound to the
// given Yahoo league key (e.g., "449.l.12345").
func NewPlayerReader(yc *wire.Client, leagueSourceKey string) *PlayerReader {
	return &PlayerReader{yc: yc, leagueSourceKey: leagueSourceKey}
}

// Get is not supported by the yahoo player endpoint (which is league-scoped
// and returns lists). Callers should use List. Present to satisfy the
// interface.
func (r *PlayerReader) Get(ctx context.Context, id uuid.UUID) (*player.Player, error) {
	return nil, errors.New("yahoo player reader: Get not supported; use List")
}

// List paginates through Yahoo's league player pool and translates each
// wire.Player into a domain player.Player.
func (r *PlayerReader) List(ctx context.Context, filter player.Filter) ([]*player.Player, error) {
	if r.leagueSourceKey == "" {
		return nil, errors.New("yahoo player reader: league source key not set")
	}

	wireFilter := wire.PlayerFilter{
		Position: string(filter.Position),
	}
	if filter.InjuryStatus != "" {
		wireFilter.Status = translateStatusToYahoo(filter.InjuryStatus)
	}

	var out []*player.Player
	err := wire.Paginate(ctx, func(page wire.Page) (bool, error) {
		batch, err := r.yc.GetPlayers(ctx, r.leagueSourceKey, wireFilter, page)
		if err != nil {
			return false, fmt.Errorf("yahoo player list page: %w", err)
		}
		for _, wp := range batch {
			out = append(out, translatePlayer(wp))
		}
		return len(batch) == wire.PageSize, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// translatePlayer maps a wire.Player to a domain player.Player. Unknown
// enum values fall back to conservative defaults so a single quirky
// response doesn't crash a full sync.
func translatePlayer(y wire.Player) *player.Player {
	p := &player.Player{
		ID:           resolvePlayerID(y.PlayerKey),
		FullName:     y.Name.Full,
		FirstName:    y.Name.First,
		LastName:     y.Name.Last,
		Position:     player.Position(y.DisplayPosition),
		NFLTeam:      player.NFLTeam(y.EditorialTeamAbbr),
		InjuryStatus: translateStatus(y.Status),
		LastSyncedAt: time.Now(),
	}
	if y.ByeWeeks != nil && y.ByeWeeks.Week != "" {
		if w, err := strconv.Atoi(y.ByeWeeks.Week); err == nil {
			p.ByeWeek = w
		}
	}
	return p
}

// translateStatus maps Yahoo's short injury codes to domain InjuryStatus.
// Yahoo uses letters ("Q", "D", "O", "IR"); empty string means healthy.
func translateStatus(s string) player.InjuryStatus {
	switch strings.ToUpper(s) {
	case "":
		return player.InjuryHealthy
	case "Q":
		return player.InjuryQuestionable
	case "D":
		return player.InjuryDoubtful
	case "O", "OUT":
		return player.InjuryOut
	case "IR", "IR-R":
		return player.InjuryIR
	default:
		return player.InjuryHealthy
	}
}

// translateStatusToYahoo is the inverse — used when translating a domain
// filter into a yahoo-shaped query parameter.
func translateStatusToYahoo(s player.InjuryStatus) string {
	switch s {
	case player.InjuryQuestionable:
		return "Q"
	case player.InjuryDoubtful:
		return "D"
	case player.InjuryOut:
		return "O"
	case player.InjuryIR:
		return "IR"
	default:
		return ""
	}
}
