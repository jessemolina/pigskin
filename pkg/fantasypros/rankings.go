package fantasypros

import (
	"context"
	"net/url"
	"strconv"
)

// ScoringFormat is a FantasyPros-recognized scoring rules label.
// FantasyPros uses uppercase enum strings (`PPR`, `HALF`, `STD`); pigskin's
// domain uses lowercase (`ppr`, `half_ppr`, `standard`). Translation
// happens in the adapter, not here.
type ScoringFormat string

const (
	ScoringPPR      ScoringFormat = "PPR"
	ScoringHalfPPR  ScoringFormat = "HALF"
	ScoringStandard ScoringFormat = "STD"
)

// RankingsType is the FantasyPros `type` query parameter for the
// consensus-rankings endpoint. Phase 4b D2 observed that the response
// echoes it back as a compound string (e.g. `"Draft PPR"`) rather than
// round-tripping.
type RankingsType string

const (
	RankingsRedraft RankingsType = "Redraft"
	RankingsDynasty RankingsType = "Dynasty"
	// RankingsRoS is rest-of-season rankings, populated during the
	// in-season weeks (not week=0).
	RankingsRoS RankingsType = "RoS"
	// RankingsADP returns players ranked by Average Draft Position.
	// The rank_ecr field is the ADP-order rank; rank_ave carries the
	// decimal ADP (e.g. 1.25 = drafted 1st or 2nd overall on average);
	// rank_std carries ADP dispersion. Position=ALL is required — the
	// endpoint returns empty rows for position=OP.
	RankingsADP RankingsType = "ADP"
)

// Position is a FantasyPros-recognized position slice. `OP` returns the
// overall pool (QB+RB+WR+TE); `K` and `DST` are separate calls per
// ADR-012 §4. `IDP` is available for leagues that require it.
type Position string

const (
	PositionOP  Position = "OP"
	// PositionALL is the "all positions" cross-slice — used with
	// type=ADP where OP returns empty. On draft-type rankings, OP is
	// the preferred cross-slice (returns the ordered draft board).
	PositionALL Position = "ALL"
	PositionQB  Position = "QB"
	PositionRB  Position = "RB"
	PositionWR  Position = "WR"
	PositionTE  Position = "TE"
	PositionK   Position = "K"
	PositionDST Position = "DST"
	PositionIDP Position = "IDP"
)

// RankingsResponse is the top-level envelope of the consensus-rankings
// response.
type RankingsResponse struct {
	Sport           string           `json:"sport"`
	Type            string           `json:"type"`
	RankingTypeName string           `json:"ranking_type_name"`
	Year            string           `json:"year"`
	Week            string           `json:"week"`
	PositionID      string           `json:"position_id"`
	Scoring         string           `json:"scoring"`
	Filters         string           `json:"filters"`
	Count           int              `json:"count"`
	TotalExperts    int              `json:"total_experts"`
	LastUpdated     string           `json:"last_updated"`
	Players         []RankingsPlayer `json:"players"`
}

// RankingsPlayer is one row of the consensus-rankings response. Contains
// identity + cross-source aliases (Yahoo, CBS, SportRadar per Phase 4b
// D4) + numeric ranking + ownership + tier.
type RankingsPlayer struct {
	// Identity — FantasyPros native + cross-source aliases.
	PlayerID       int    `json:"player_id"`
	PlayerName     string `json:"player_name"`
	PlayerShort    string `json:"player_short_name"`
	SportsdataID   string `json:"sportsdata_id"`
	PlayerYahooID  string `json:"player_yahoo_id"`
	CBSPlayerID    string `json:"cbs_player_id"`
	PlayerFilename string `json:"player_filename"`
	PlayerPageURL  string `json:"player_page_url"`

	// Position + team.
	PlayerTeamID          string `json:"player_team_id"`
	PlayerPositionID      string `json:"player_position_id"`
	PlayerPositions       string `json:"player_positions"`
	PlayerEligibility     string `json:"player_eligibility"`
	PlayerYahooPositions  string `json:"player_yahoo_positions"`

	// Season attrs.
	PlayerByeWeek StringInt `json:"player_bye_week"`

	// Ownership signal — cross-platform fraction of rosters.
	PlayerOwnedAvg   float64 `json:"player_owned_avg"`
	PlayerOwnedESPN  float64 `json:"player_owned_espn"`
	PlayerOwnedYahoo float64 `json:"player_owned_yahoo"`

	// Consensus ranking — some numeric, some string-shaped per D3.
	PlayerECRDelta *float64    `json:"player_ecr_delta"`
	RankECR        float64     `json:"rank_ecr"`
	RankMin        StringInt   `json:"rank_min"`
	RankMax        StringInt   `json:"rank_max"`
	RankAve        StringFloat `json:"rank_ave"`
	RankStd        StringFloat `json:"rank_std"`

	// Compound: "QB1", "WR12", "DST3". Adapter splits via ParsePosRank.
	PosRank string `json:"pos_rank"`

	// Numeric tier (FantasyPros k-means bucket).
	Tier int `json:"tier"`
}

// GetConsensusRankings fetches the ranked draft board for one position
// slice at one (season, week, scoring, type). Callers fan out over
// positions when they need the overall pool (OP returns QB+RB+WR+TE;
// K and DST are separate calls per ADR-012 §4).
//
// Endpoint: GET /{year}/consensus-rankings?week=N&scoring=X&type=Y&position=Z
func (c *Client) GetConsensusRankings(
	ctx context.Context,
	season int,
	week int,
	scoring ScoringFormat,
	position Position,
	rankingsType RankingsType,
) (*RankingsResponse, error) {
	q := url.Values{}
	q.Set("week", strconv.Itoa(week))
	q.Set("scoring", string(scoring))
	q.Set("type", string(rankingsType))
	q.Set("position", string(position))

	var resp RankingsResponse
	if err := c.get(ctx, "/"+strconv.Itoa(season)+"/consensus-rankings", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
