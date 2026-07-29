package fantasypros

import (
	"context"
	"net/url"
	"strconv"
)

// ProjectionsResponse is the top-level envelope of the projections
// response.
type ProjectionsResponse struct {
	Season    string              `json:"season"`
	Week      string              `json:"week"`
	Count     string              `json:"count"`
	Positions string              `json:"positions"`
	Scoring   string              `json:"scoring"`
	Players   []ProjectionsPlayer `json:"players"`
}

// ProjectionsPlayer is one row of the projections response. Note the
// field names diverge from RankingsPlayer — `fpid` (FantasyPros native)
// and `mflid` (MyFantasyLeague native, not on any other endpoint) per
// ADR-012 §3 D7.
type ProjectionsPlayer struct {
	FPID       int    `json:"fpid"`
	MFLID      int    `json:"mflid"`
	Name       string `json:"name"`
	PositionID string `json:"position_id"`
	TeamID     string `json:"team_id"`
	Filename   string `json:"filename"`

	Stats ProjectionsStats `json:"stats"`
}

// ProjectionsStats is the flat stat-line + points block on a projections
// row. Every row carries all three format's points (`points`,
// `points_ppr`, `points_half`), so scoring format is a display concern
// the adapter picks — not a filter the endpoint applies (ADR-012 §3 D6).
//
// Field names cross-checked against actual fixtures 2026-07-29; the API
// uses `_ints` (plural) for interceptions, `def_pa_a` through `def_pa_g`
// as a 7-bucket points-allowed table, and per-position bonus flags
// (pass_yds_300/400, rush_yds_100/200, rec_yds_100/200).
type ProjectionsStats struct {
	// Projected fantasy points under three scoring formats.
	Points     float64 `json:"points"`
	PointsPPR  float64 `json:"points_ppr"`
	PointsHalf float64 `json:"points_half"`

	// Passing (populated on QB rows).
	PassAtt      float64 `json:"pass_att"`
	PassCmp      float64 `json:"pass_cmp"`
	PassYds      float64 `json:"pass_yds"`
	PassTds      float64 `json:"pass_tds"`
	PassInts     float64 `json:"pass_ints"`
	PassYds300   float64 `json:"pass_yds_300"`
	PassYds400   float64 `json:"pass_yds_400"`

	// Rushing.
	RushAtt          float64 `json:"rush_att"`
	RushYds          float64 `json:"rush_yds"`
	RushTds          float64 `json:"rush_tds"`
	RushYds100       float64 `json:"rush_yds_100"`
	RushYds200       float64 `json:"rush_yds_200"`
	ScrimageYards100 float64 `json:"scrimage_yards_100"`
	ScrimageYards200 float64 `json:"scrimage_yards_200"`

	// Receiving.
	RecRec    float64 `json:"rec_rec"`
	RecYds    float64 `json:"rec_yds"`
	RecTds    float64 `json:"rec_tds"`
	RecYds100 float64 `json:"rec_yds_100"`
	RecYds200 float64 `json:"rec_yds_200"`

	// Misc offense.
	Fumbles  float64 `json:"fumbles"`
	RetTds   float64 `json:"ret_tds"`
	TwoPtTds float64 `json:"2pt_tds"`

	// Kicking (populated on K rows).
	FG  float64 `json:"fg"`
	FGA float64 `json:"fga"`
	XPT float64 `json:"xpt"`

	// Defense / ST (populated on DST rows).
	DefSack   float64 `json:"def_sack"`
	DefInt    float64 `json:"def_int"`
	DefFR     float64 `json:"def_fr"`
	DefFF     float64 `json:"def_ff"`
	DefTD     float64 `json:"def_td"`
	DefRETD   float64 `json:"def_retd"`
	DefSafety float64 `json:"def_safety"`

	// Points-allowed brackets — 7 buckets encoding descending bonuses
	// as points allowed grows. FantasyPros doesn't publish which
	// threshold each bucket represents; the adapter or biz layer
	// interprets against league config.
	DefPAA float64 `json:"def_pa_a"`
	DefPAB float64 `json:"def_pa_b"`
	DefPAC float64 `json:"def_pa_c"`
	DefPAD float64 `json:"def_pa_d"`
	DefPAE float64 `json:"def_pa_e"`
	DefPAF float64 `json:"def_pa_f"`
	DefPAG float64 `json:"def_pa_g"`
}

// GetProjections fetches projected stat lines + points for one position
// slice at one (season, week, scoring). Callers fan out over positions.
// The scoring parameter is largely display — the response carries all
// three formats' points on every row (ADR-012 §3 D6).
//
// Endpoint: GET /{year}/projections?week=N&scoring=X&position=Z
func (c *Client) GetProjections(
	ctx context.Context,
	season int,
	week int,
	scoring ScoringFormat,
	position Position,
) (*ProjectionsResponse, error) {
	q := url.Values{}
	q.Set("week", strconv.Itoa(week))
	q.Set("scoring", string(scoring))
	q.Set("position", string(position))

	var resp ProjectionsResponse
	if err := c.get(ctx, "/"+strconv.Itoa(season)+"/projections", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
