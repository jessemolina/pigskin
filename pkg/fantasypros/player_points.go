package fantasypros

import (
	"context"
	"net/url"
	"strconv"
)

// PointsResponse is the top-level envelope of the /player-points
// response.
//
// Per ADR-012 §6 (amending ADR-010), this endpoint returns computed
// fantasy points per week under one scoring format, NOT raw stats.
// PlayerWeekStat's raw-stats source is a v0.2 open question — this
// endpoint is defined for completeness but not called in v0.1.0.
type PointsResponse struct {
	Season           string          `json:"season"`
	Scoring          string          `json:"scoring"`
	Tier             string          `json:"tier"`
	PublicAPILimited bool            `json:"public_api_limited"`
	Players          []PointsPlayer  `json:"players"`
}

// PointsPlayer is one row of the /player-points response. The `weeks`
// map is keyed on week-number strings ("1", "2", ...) — not every week
// is populated (players who missed weeks show up with gaps).
type PointsPlayer struct {
	PlayerID   int    `json:"player_id"`
	PlayerName string `json:"player_name"`
	PositionID string `json:"position_id"`
	TeamID     string `json:"team_id"`
	Filename   string `json:"filename"`

	// Season aggregates.
	Games   int     `json:"games"`
	Points  float64 `json:"points"`
	Average float64 `json:"average"`

	// Per-week points; keys are week-number strings. Missing weeks
	// (bye + missed games) are absent from the map, not zero.
	Weeks map[string]float64 `json:"weeks"`
}

// GetPlayerPoints fetches computed fantasy points per week for one
// position slice. Defined for completeness; not called in v0.1.0 per
// ADR-012 §6.
//
// Endpoint: GET /{year}/player-points?week=N&scoring=X&position=Z
func (c *Client) GetPlayerPoints(
	ctx context.Context,
	season int,
	week int,
	scoring ScoringFormat,
	position Position,
) (*PointsResponse, error) {
	q := url.Values{}
	q.Set("week", strconv.Itoa(week))
	q.Set("scoring", string(scoring))
	q.Set("position", string(position))

	var resp PointsResponse
	if err := c.get(ctx, "/"+strconv.Itoa(season)+"/player-points", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
