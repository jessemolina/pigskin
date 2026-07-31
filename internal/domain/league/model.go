package league

import (
	"time"

	"github.com/google/uuid"
)

// DraftStatus is the lifecycle of the league's draft.
type DraftStatus string

const (
	DraftPredraft   DraftStatus = "predraft"
	DraftInProgress DraftStatus = "in_progress"
	DraftComplete   DraftStatus = "complete"
)

// League is the aggregate root.
type League struct {
	// ID is pigskin's canonical synthetic UUID per ADR-007. Source-native
	// external keys live in the league_source_ids alias table; the domain
	// carries no source vocabulary.
	ID uuid.UUID

	SeasonID    int
	Name        string
	NumTeams    int
	CurrentWeek int
	DraftStatus DraftStatus

	Settings LeagueSettings
	Teams    []Team

	LastSyncedAt time.Time
}

// LeagueSettings is an entity within the League aggregate — one per league,
// no independent identity.
type LeagueSettings struct {
	Scoring ScoringSettings
	Roster  RosterConfig
}

// ScoringSettings is the source-neutral scoring configuration for a
// league. Every field is a rate, a flat bonus, or a bracket table. A
// zero-valued field contributes zero — an ESPN-shaped ruleset simply
// leaves the explosive-play and yardage-bonus tables empty.
//
// Sources (file YAML, Yahoo API, ESPN API) each translate their native
// vocabulary into this shape in internal/data/{source}/league.go; the
// domain carries no source concept. Biz consumes this shape directly
// (arithmetic lives in biz.ComputeFantasyPoints).
type ScoringSettings struct {
	// Passing.
	PointsPerPassYard  float64
	PointsPerPassTD    float64
	PointsPerInt       float64
	PointsPerPassBonus []Bracket // yardage-thresholds (e.g., Yahoo 400+).
	Points40YardPassTD float64   // explosive-play flat bonus per 40+ yd pass TD.
	Points40YardPass   float64   // Yahoo Tacos: +1 per 40-yard completion (non-TD).

	// Rushing.
	PointsPerRushYard  float64
	PointsPerRushTD    float64
	PointsPerRushBonus []Bracket // yardage-thresholds (e.g., Yahoo 125+).
	Points40YardRushTD float64
	Points40YardRush   float64 // Yahoo: +2 per 40-yard run (non-TD).

	// Receiving.
	PointsPerRecYard   float64
	PointsPerRecTD     float64
	PointsPerReception float64 // 1.0 = PPR, 0.5 = half PPR, 0 = standard.
	PointsPerRecBonus  []Bracket
	Points40YardRecTD  float64
	Points40YardRec    float64

	// Misc offense.
	PointsPerFumbleLost         float64
	PointsPerTwoPointConversion float64

	// Kicking — bracket-based per distance.
	PointsPerXP           float64
	PointsPerFGMade0to39  float64
	PointsPerFGMade40to49 float64
	PointsPerFGMade50Plus float64

	// Defense / Special Teams.
	PointsPerSack         float64
	PointsPerDefInt       float64
	PointsPerFumRec       float64
	PointsPerDefensiveTD  float64
	PointsPerSafety       float64
	PointsAllowedBrackets []Bracket // e.g., Yahoo: 0→18, 1-6→15, ..., 35+→2.
}

// Bracket is a threshold-driven flat bonus, part of ScoringSettings.
// Applied when the observed value is >= Threshold. Selection semantics
// (single-select vs cumulative) live with the arithmetic in biz.
type Bracket struct {
	Threshold int
	Points    float64
}

// RosterConfig is the required position mix for a team's roster
// (e.g., "QB": 1, "RB": 2, "WR": 2, "FLEX": 1, "BN": 6).
type RosterConfig struct {
	Positions map[string]int
}

// Team is an entity within the League aggregate. Referenced from
// PlayerListing.OnTeamID and DraftPick.TeamID by canonical UUID.
type Team struct {
	// ID is pigskin's canonical synthetic UUID per ADR-007.
	ID uuid.UUID

	Name          string
	ManagerName   string
	Wins          int
	Losses        int
	PointsFor     float64
	PointsAgainst float64
	PlayoffSeed   int
	DraftPosition int
}
