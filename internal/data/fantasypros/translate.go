package fantasypros

import (
	"strconv"

	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	wire "github.com/jessemolina/pigskin/pkg/fantasypros"
)

// translatePosition maps FantasyPros' position codes to pigskin's
// domain Position value type. Empty string on unrecognized inputs so
// upstream partials fall back to the merge's zero-value handling.
func translatePosition(fp string) player.Position {
	switch fp {
	case "QB":
		return player.PositionQB
	case "RB":
		return player.PositionRB
	case "WR":
		return player.PositionWR
	case "TE":
		return player.PositionTE
	case "K":
		return player.PositionK
	case "DST", "DEF":
		return player.PositionDEF
	default:
		return ""
	}
}

// translateScoringFormat maps FantasyPros' uppercase scoring format
// enum (`PPR`, `HALF`, `STD`) to pigskin's lowercase domain enum.
// Returns empty on unrecognized inputs.
func translateScoringFormat(fp wire.ScoringFormat) playerweekview.ScoringFormat {
	switch fp {
	case wire.ScoringPPR:
		return playerweekview.ScoringPPR
	case wire.ScoringHalfPPR:
		return playerweekview.ScoringHalfPPR
	case wire.ScoringStandard:
		return playerweekview.ScoringStandard
	default:
		return ""
	}
}

// fantasyProsIDString renders a wire numeric player_id / fpid as the
// canonical string used in player_source_ids.source_id. Kept in one
// place so the adapter is consistent across rankings and projections
// endpoints (which use `player_id` vs. `fpid` respectively — both
// integers, both become the same string form).
func fantasyProsIDString(fpID int) string {
	return strconv.Itoa(fpID)
}
