package yahoo

// Wire types mirror Yahoo Fantasy Sports API v2 JSON shapes. Translation to
// pigskin domain aggregates happens in internal/data/yahoo (anti-corruption
// seam per ADR-002).
//
// Fields present here are the minimum needed for v0.1.0 draft planning
// (identity + rankings + ADP + availability). Additional fields are added
// as data/yahoo Readers require them.

// League is the metadata for a Yahoo fantasy league returned from
// GET /league/{league_key}.
type League struct {
	LeagueKey             string `json:"league_key"`
	LeagueID              string `json:"league_id"`
	Name                  string `json:"name"`
	URL                   string `json:"url"`
	DraftStatus           string `json:"draft_status"`
	NumTeams              int    `json:"num_teams"`
	ScoringType           string `json:"scoring_type"`
	LeagueType            string `json:"league_type"`
	CurrentWeek           string `json:"current_week"`
	StartWeek             string `json:"start_week"`
	StartDate             string `json:"start_date"`
	EndWeek               string `json:"end_week"`
	EndDate               string `json:"end_date"`
	GameCode              string `json:"game_code"`
	Season                string `json:"season"`
	LeagueUpdateTimestamp string `json:"league_update_timestamp"`
}

// LeagueSettings is the roster + scoring configuration for a league,
// returned from GET /league/{league_key}/settings.
type LeagueSettings struct {
	DraftType         string             `json:"draft_type"`
	IsAuctionDraft    string             `json:"is_auction_draft"`
	ScoringType       string             `json:"scoring_type"`
	UsesPlayoff       string             `json:"uses_playoff"`
	PlayoffStartWeek  string             `json:"playoff_start_week"`
	NumPlayoffTeams   string             `json:"num_playoff_teams"`
	RosterPositions   []RosterPosition   `json:"roster_positions"`
	StatCategories    []StatCategory     `json:"stat_categories,omitempty"`
	StatModifiers     []StatModifier     `json:"stat_modifiers,omitempty"`
}

// RosterPosition describes one slot in a team's roster (starter or bench).
type RosterPosition struct {
	Position     string `json:"position"`
	Count        int    `json:"count"`
	PositionType string `json:"position_type,omitempty"`
}

// StatCategory is one scoring stat (e.g. passing yards, receptions).
type StatCategory struct {
	StatID       int    `json:"stat_id"`
	Name         string `json:"name"`
	DisplayName  string `json:"display_name"`
	PositionType string `json:"position_type,omitempty"`
	Enabled      string `json:"enabled,omitempty"`
}

// StatModifier assigns a point value to a StatCategory.
type StatModifier struct {
	StatID int     `json:"stat_id"`
	Value  float64 `json:"value"`
}

// Team is a fantasy team within a league.
type Team struct {
	TeamKey        string `json:"team_key"`
	TeamID         string `json:"team_id"`
	Name           string `json:"name"`
	URL            string `json:"url,omitempty"`
	WaiverPriority int    `json:"waiver_priority,omitempty"`
	DraftPosition  int    `json:"draft_position,omitempty"`
	NumberOfMoves  string `json:"number_of_moves,omitempty"`
}

// Player is an NFL player as represented by Yahoo. Field naming mirrors
// Yahoo's JSON exactly; use internal/data/yahoo for domain translation.
type Player struct {
	PlayerKey             string             `json:"player_key"`
	PlayerID              string             `json:"player_id"`
	Name                  PlayerName         `json:"name"`
	EditorialPlayerKey    string             `json:"editorial_player_key,omitempty"`
	EditorialTeamKey      string             `json:"editorial_team_key,omitempty"`
	EditorialTeamFullName string             `json:"editorial_team_full_name,omitempty"`
	EditorialTeamAbbr     string             `json:"editorial_team_abbr,omitempty"`
	ByeWeeks              *PlayerByeWeeks    `json:"bye_weeks,omitempty"`
	UniformNumber         string             `json:"uniform_number,omitempty"`
	DisplayPosition       string             `json:"display_position,omitempty"`
	PositionType          string             `json:"position_type,omitempty"`
	EligiblePositions     []PlayerPosition   `json:"eligible_positions,omitempty"`
	Status                string             `json:"status,omitempty"`
	StatusFull            string             `json:"status_full,omitempty"`
	InjuryNote            string             `json:"injury_note,omitempty"`
	DraftAnalysis         *PlayerDraftStats  `json:"draft_analysis,omitempty"`
	PlayerRanks           []PlayerRank       `json:"player_ranks,omitempty"`
}

// PlayerName is Yahoo's split-name structure.
type PlayerName struct {
	Full  string `json:"full"`
	First string `json:"first"`
	Last  string `json:"last"`
}

// PlayerByeWeeks holds the player's bye week for the current season.
type PlayerByeWeeks struct {
	Week string `json:"week"`
}

// PlayerPosition wraps a position string (Yahoo uses a nested object).
type PlayerPosition struct {
	Position string `json:"position"`
}

// PlayerDraftStats aggregates Yahoo's draft-relevant metrics.
type PlayerDraftStats struct {
	AveragePick   string `json:"average_pick,omitempty"`
	AverageRound  string `json:"average_round,omitempty"`
	AverageCost   string `json:"average_cost,omitempty"`
	PercentDrafted string `json:"percent_drafted,omitempty"`
}

// PlayerRank wraps Yahoo's nested rank shape. Yahoo returns each rank
// entry as {"player_rank": {rank_type, rank_value, ...}}, so the outer
// struct exists to strip that wrapper cleanly at Unmarshal time.
type PlayerRank struct {
	PlayerRank PlayerRankInner `json:"player_rank"`
}

// PlayerRankInner is the actual rank value + type.
type PlayerRankInner struct {
	RankType   string `json:"rank_type"`
	RankValue  string `json:"rank_value"`
	RankSeason string `json:"rank_season,omitempty"`
}

// DraftResult is one pick in a completed or in-progress draft.
type DraftResult struct {
	Pick      int    `json:"pick"`
	Round     int    `json:"round"`
	TeamKey   string `json:"team_key"`
	PlayerKey string `json:"player_key"`
	Cost      string `json:"cost,omitempty"` // auction drafts only
}
