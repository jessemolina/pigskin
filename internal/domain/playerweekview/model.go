package playerweekview

import (
	"time"

	"github.com/google/uuid"
)

// ScoringFormat identifies which league scoring variant a PlayerWeekView
// row is scoped to. Rankings, projections, and ADP differ across formats;
// narrative fields may repeat.
type ScoringFormat string

const (
	ScoringStandard ScoringFormat = "standard"
	ScoringPPR      ScoringFormat = "ppr"
	ScoringHalfPPR  ScoringFormat = "half_ppr"
)

// Tier is the narrative fantasy-value bucket assigned by LLM scouts or
// expert notes. Orthogonal to the numeric FantasyPros tier — a player
// can be numeric tier 2 and narrative tier "starter1".
type Tier string

const (
	TierElite     Tier = "elite"
	TierStarter1  Tier = "starter1"
	TierStarter2  Tier = "starter2"
	TierFlex      Tier = "flex"
	TierHandcuff  Tier = "handcuff"
	TierStreaming Tier = "streaming"
	TierAvoid     Tier = "avoid"
)

// Grade is the enum grade used across scout-authored team-context
// evaluations (OL, defense, fantasy environment). Kept as a string so the
// raw scout template value is always recoverable; numeric encoding lives
// on [Grade.Ordinal].
type Grade string

const (
	GradeElite        Grade = "Elite"
	GradeAboveAverage Grade = "Above Average"
	GradeAverage      Grade = "Average"
	GradeBelowAverage Grade = "Below Average"
	GradeWeak         Grade = "Weak"
)

// Ordinal returns the numeric encoding of a Grade on a signed centered
// scale, with 0 = Average (neutral / replacement-level environment),
// positive = advantage for the team's own offensive players, negative
// = drag: +2=Elite, +1=Above Average, 0=Average, -1=Below Average,
// -2=Weak. The second return value reports whether the Grade was
// recognized; the zero-valued Grade ("") returns (0, false) so
// "not populated" is distinguishable from a real Average grade.
//
// Signed centering makes composite arithmetic meaningful — sums and
// means of grades read as "net advantage/drag" rather than "sum of
// unrelated ranks." Ordinal is a computed view; the raw Grade string
// on [PlayerWeekView] stays authoritative.
func (g Grade) Ordinal() (int, bool) {
	switch g {
	case GradeElite:
		return 2, true
	case GradeAboveAverage:
		return 1, true
	case GradeAverage:
		return 0, true
	case GradeBelowAverage:
		return -1, true
	case GradeWeak:
		return -2, true
	default:
		return 0, false
	}
}

// PlayerWeekView is the aggregate root. Identity is composite:
// (SeasonID, Week, PlayerID, ScoringFormat). See package doc for the
// week=0/N unification and multi-source composition model.
type PlayerWeekView struct {
	SeasonID      int
	Week          int
	PlayerID      uuid.UUID
	ScoringFormat ScoringFormat

	// Ranking — universal across weeks.
	RankECR      float64
	RankMin      int
	RankMax      int
	RankStdDev   float64
	PositionRank int
	NumericTier  int // FantasyPros k-means tier (int); orthogonal to narrative Tier

	// Draft-only — populated at Week=0.
	ADP       float64
	ADPStdDev float64

	// Projections — weekly at Week=1..N, season-remaining at Week=0.
	ProjectedPoints float64

	// Analytical — LLM scouts + expert notes. Zero-valued unless a scout
	// adapter contributes them (deferred in v0.1.0).
	NarrativeTier Tier
	Commentary    string
	VerdictTag    string
	IsBreakout    bool

	// Ownership signal — cross-league fraction of rosters.
	OwnershipPct float64

	// Team context — denormalized from team-level scout analysis. Zero-
	// valued unless a scout adapter contributes them.
	TeamOLGrade         Grade
	TeamDefenseGrade    Grade
	TeamFantasyEnvGrade Grade

	LastSyncedAt time.Time
}

// Filter narrows a List query. Zero-valued fields are ignored. At least
// one of SeasonID or PlayerID SHOULD be set — an unfiltered list scans
// the whole aggregate.
type Filter struct {
	SeasonID      int
	Week          int
	PlayerID      uuid.UUID
	ScoringFormat ScoringFormat

	// Position restricts to a Player position (QB, RB, WR, TE, K, DEF).
	// Held as a plain string per the same convention as playerlisting.Filter
	// — value type lives on the player aggregate and callers convert.
	// Matched by joining against Player at query time.
	Position string

	// MaxRankECR filters to views with RankECR <= MaxRankECR. Zero = no
	// cap. Used to trim "top-100 by consensus rank" queries.
	MaxRankECR float64
}
