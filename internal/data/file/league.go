package file

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/jessemolina/pigskin/internal/domain/league"
)

// LeagueUpstream satisfies league.Upstream by reading YAML documents
// under a configured directory. Each *.yaml file is one league.
type LeagueUpstream struct {
	dir string
}

// NewLeagueUpstream constructs the file-backed League Upstream. dir is
// the directory scanned on each List call (typically configs/scoring).
func NewLeagueUpstream(dir string) *LeagueUpstream {
	return &LeagueUpstream{dir: dir}
}

// List implements league.Upstream. Reads every *.yaml file under dir,
// parses each into the file schema, translates to domain, and returns
// leagues matching seasonID. Files failing to parse fail the whole call
// — no silent skips for authored config.
func (u *LeagueUpstream) List(ctx context.Context, seasonID int) ([]*league.League, error) {
	entries, err := os.ReadDir(u.dir)
	if err != nil {
		return nil, fmt.Errorf("file league upstream: read dir %q: %w", u.dir, err)
	}

	var out []*league.League
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if filepath.Ext(name) != ".yaml" && filepath.Ext(name) != ".yml" {
			continue
		}
		path := filepath.Join(u.dir, name)
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("file league upstream: read %q: %w", path, err)
		}
		var cfg leagueConfig
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return nil, fmt.Errorf("file league upstream: parse %q: %w", path, err)
		}
		if cfg.Version != leagueConfigVersion {
			return nil, fmt.Errorf("file league upstream: %q: unsupported version %d (want %d)", path, cfg.Version, leagueConfigVersion)
		}
		if cfg.SeasonID != seasonID {
			continue
		}
		out = append(out, translateLeague(&cfg))
	}
	return out, nil
}

// leagueConfigVersion is the schema version this loader understands.
// Bumping it is a breaking change; add a new translator branch rather
// than editing the existing one so old configs stay valid until
// migrated.
const leagueConfigVersion = 1

// leagueConfig is the on-disk YAML shape — anti-corruption wire
// between the file format and the domain type. Kept private; the only
// public surface of this package is [LeagueUpstream].
type leagueConfig struct {
	Version    int             `yaml:"version"`
	LeagueKey  string          `yaml:"league_key"`
	Name       string          `yaml:"name"`
	SeasonID   int             `yaml:"season_id"`
	NumTeams   int             `yaml:"num_teams"`
	Provenance provenanceBlock `yaml:"provenance"`
	Scoring    scoringBlock    `yaml:"scoring"`
	Roster     map[string]int  `yaml:"roster"`
}

// provenanceBlock mirrors the scout-source provenance pattern — small
// metadata block for auditability. Not consumed by the domain today;
// preserved on the wire type for future use (log lines, admin listing).
type provenanceBlock struct {
	AuthoredBy string `yaml:"authored_by"`
	Source     string `yaml:"source"`
	VerifiedAt string `yaml:"verified_at"`
}

type scoringBlock struct {
	Passing   passingBlock   `yaml:"passing"`
	Rushing   rushingBlock   `yaml:"rushing"`
	Receiving receivingBlock `yaml:"receiving"`
	Misc      miscBlock      `yaml:"misc"`
	Kicking   kickingBlock   `yaml:"kicking"`
	Defense   defenseBlock   `yaml:"defense"`
}

type passingBlock struct {
	PerYard        float64        `yaml:"per_yard"`
	PerTD          float64        `yaml:"per_td"`
	PerInt         float64        `yaml:"per_int"`
	YardageBonuses []bracketBlock `yaml:"yardage_bonuses"`
	Per40YardTD    float64        `yaml:"per_40_yard_td"`
	// Per40YardPlay is the flat bonus per 40+ yard non-TD completion.
	// Yahoo Tacos uses +1; standard PPR/half/std leagues leave this at 0.
	Per40YardPlay float64 `yaml:"per_40_yard_play"`
}

type rushingBlock struct {
	PerYard        float64        `yaml:"per_yard"`
	PerTD          float64        `yaml:"per_td"`
	YardageBonuses []bracketBlock `yaml:"yardage_bonuses"`
	Per40YardTD    float64        `yaml:"per_40_yard_td"`
	Per40YardPlay  float64        `yaml:"per_40_yard_play"`
}

type receivingBlock struct {
	PerYard        float64        `yaml:"per_yard"`
	PerTD          float64        `yaml:"per_td"`
	PerReception   float64        `yaml:"per_reception"`
	YardageBonuses []bracketBlock `yaml:"yardage_bonuses"`
	Per40YardTD    float64        `yaml:"per_40_yard_td"`
	Per40YardPlay  float64        `yaml:"per_40_yard_play"`
}

type miscBlock struct {
	PerFumbleLost         float64 `yaml:"per_fumble_lost"`
	PerTwoPointConversion float64 `yaml:"per_two_point_conversion"`
}

type kickingBlock struct {
	PerXP       float64 `yaml:"per_xp"`
	PerFG0to39  float64 `yaml:"per_fg_0_39"`
	PerFG40to49 float64 `yaml:"per_fg_40_49"`
	PerFG50Plus float64 `yaml:"per_fg_50_plus"`
}

type defenseBlock struct {
	PerSack        float64        `yaml:"per_sack"`
	PerInt         float64        `yaml:"per_int"`
	PerFumRec      float64        `yaml:"per_fum_rec"`
	PerDefensiveTD float64        `yaml:"per_defensive_td"`
	PerSafety      float64        `yaml:"per_safety"`
	PointsAllowed  []bracketBlock `yaml:"points_allowed"`
}

// bracketBlock is the YAML shape for a scoring bracket. Mode is
// captured for forward compatibility; only "select-one" is honored
// today (biz.pickBracket semantics). "cumulative" mode is a future
// extension — validate + reject unknown modes to fail loud rather
// than silently misinterpret.
type bracketBlock struct {
	Threshold int     `yaml:"threshold"`
	Points    float64 `yaml:"points"`
	Mode      string  `yaml:"mode,omitempty"`
}

func translateLeague(c *leagueConfig) *league.League {
	return &league.League{
		ID:           resolveLeagueID(c.LeagueKey),
		SeasonID:     c.SeasonID,
		Name:         c.Name,
		NumTeams:     c.NumTeams,
		DraftStatus:  league.DraftPredraft,
		LastSyncedAt: time.Now(),
		Settings: league.LeagueSettings{
			Scoring: translateScoring(c.Scoring),
			Roster:  league.RosterConfig{Positions: c.Roster},
		},
	}
}

func translateScoring(s scoringBlock) league.ScoringSettings {
	return league.ScoringSettings{
		PointsPerPassYard:  s.Passing.PerYard,
		PointsPerPassTD:    s.Passing.PerTD,
		PointsPerInt:       s.Passing.PerInt,
		PointsPerPassBonus: translateBrackets(s.Passing.YardageBonuses),
		Points40YardPassTD: s.Passing.Per40YardTD,
		Points40YardPass:   s.Passing.Per40YardPlay,

		PointsPerRushYard:  s.Rushing.PerYard,
		PointsPerRushTD:    s.Rushing.PerTD,
		PointsPerRushBonus: translateBrackets(s.Rushing.YardageBonuses),
		Points40YardRushTD: s.Rushing.Per40YardTD,
		Points40YardRush:   s.Rushing.Per40YardPlay,

		PointsPerRecYard:   s.Receiving.PerYard,
		PointsPerRecTD:     s.Receiving.PerTD,
		PointsPerReception: s.Receiving.PerReception,
		PointsPerRecBonus:  translateBrackets(s.Receiving.YardageBonuses),
		Points40YardRecTD:  s.Receiving.Per40YardTD,
		Points40YardRec:    s.Receiving.Per40YardPlay,

		PointsPerFumbleLost:         s.Misc.PerFumbleLost,
		PointsPerTwoPointConversion: s.Misc.PerTwoPointConversion,

		PointsPerXP:           s.Kicking.PerXP,
		PointsPerFGMade0to39:  s.Kicking.PerFG0to39,
		PointsPerFGMade40to49: s.Kicking.PerFG40to49,
		PointsPerFGMade50Plus: s.Kicking.PerFG50Plus,

		PointsPerSack:         s.Defense.PerSack,
		PointsPerDefInt:       s.Defense.PerInt,
		PointsPerFumRec:       s.Defense.PerFumRec,
		PointsPerDefensiveTD:  s.Defense.PerDefensiveTD,
		PointsPerSafety:       s.Defense.PerSafety,
		PointsAllowedBrackets: translateBrackets(s.Defense.PointsAllowed),
	}
}

func translateBrackets(bs []bracketBlock) []league.Bracket {
	if len(bs) == 0 {
		return nil
	}
	out := make([]league.Bracket, 0, len(bs))
	for _, b := range bs {
		// Mode is captured on the wire but only select-one is honored
		// by biz.pickBracket today. Empty is treated as select-one.
		if b.Mode != "" && b.Mode != "select-one" {
			// Deliberate panic — misconfigured YAML must fail loud at
			// sync time, not silently apply wrong semantics.
			panic(fmt.Sprintf("file league upstream: bracket mode %q not supported (only select-one)", b.Mode))
		}
		out = append(out, league.Bracket{Threshold: b.Threshold, Points: b.Points})
	}
	return out
}
