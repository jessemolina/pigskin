package fantasypros

import "context"

// UniverseResponse is the top-level envelope of the /players response —
// the full FantasyPros player catalog with pre-computed ranks + ADP.
type UniverseResponse struct {
	Count            int              `json:"count"`
	Season           string           `json:"season"`
	Sport            string           `json:"sport"`
	Tier             string           `json:"tier"`
	Week             string           `json:"week"`
	PublicAPILimited bool             `json:"public_api_limited"`
	Players          []UniversePlayer `json:"players"`
}

// UniversePlayer is one row of the /players response. Note the field
// name drift vs RankingsPlayer: `sportsdata_player_id` (not
// `sportsdata_id`); `positions` is an array; no Yahoo/CBS aliases here
// (they only surface on consensus-rankings — ADR-012 §3 D4).
type UniversePlayer struct {
	PlayerID     int      `json:"player_id"`
	PlayerName   string   `json:"player_name"`
	ShortName    string   `json:"short_name"`
	FirstName    string   `json:"first_name"`
	LastName     string   `json:"last_name"`
	ReverseName  string   `json:"reverse_name"`
	PositionID   string   `json:"position_id"`
	Positions    []string `json:"positions"`
	TeamID       string   `json:"team_id"`
	Filename     string   `json:"filename"`
	SportsdataID string   `json:"sportsdata_player_id"`

	// Pre-computed ranks + ADP under each scoring format. Zero means
	// unranked at that format.
	RankECR     int `json:"rank_ecr"`
	RankADP     int `json:"rank_adp"`
	RankECRPPR  int `json:"rank_ecr_ppr"`
	RankADPPPR  int `json:"rank_adp_ppr"`
	RankECRHalf int `json:"rank_ecr_half"`

	Birthdate     string `json:"birthdate"`
	Birthdatetime string `json:"birthdatetime"`
}

// GetPlayers fetches the full FantasyPros player universe.
//
// Endpoint: GET /players
func (c *Client) GetPlayers(ctx context.Context) (*UniverseResponse, error) {
	var resp UniverseResponse
	if err := c.get(ctx, "/players", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
