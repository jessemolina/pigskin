package biz

import (
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// PartialPlayerWeekView is a single source's contribution to a
// PlayerWeekView row. The View pointer holds only the fields that
// source knows about — every other field is left zero-valued.
//
// This is the Level-1 shape per
// .claude/memory/notes/multi-source-composition.md: convention rather
// than type-enforcement. Adapters return partials, biz merges, postgres
// persists the merged whole. If accidental direct-Writer calls become a
// bug source, upgrade to a `Populated` bitset per the note.
type PartialPlayerWeekView struct {
	// Source is the adapter's short name — "fantasypros", "sleeper",
	// "claude", "chatgpt", ... — the key that MergePriority indexes on.
	Source string

	// View is the partial contribution. Its composite identity
	// (SeasonID, Week, PlayerID, ScoringFormat) must match every other
	// partial being merged; MergePlayerWeekView asserts this and drops
	// mismatched partials.
	View *playerweekview.PlayerWeekView
}

// MergePriority names, per field, the ordered list of sources whose
// contribution wins. First non-zero value wins for that field. Fields
// absent from the map fall back to the DefaultOrder.
//
// A minimal preset for v0.1.0's single-source-per-field shape:
//
//	MergePriority{
//	    DefaultOrder: []string{"fantasypros", "sleeper", "claude"},
//	}
//
// A richer per-field preset for when scouts contribute narrative:
//
//	MergePriority{
//	    FieldOrder: map[string][]string{
//	        "rank_ecr":        {"fantasypros"},
//	        "adp":             {"fantasypros"},
//	        "narrative_tier":  {"claude", "chatgpt"},
//	        "commentary":      {"claude", "chatgpt"},
//	    },
//	    DefaultOrder: []string{"fantasypros", "sleeper", "claude", "chatgpt"},
//	}
type MergePriority struct {
	FieldOrder   map[string][]string
	DefaultOrder []string
}

func (p MergePriority) orderFor(field string) []string {
	if p.FieldOrder != nil {
		if o, ok := p.FieldOrder[field]; ok {
			return o
		}
	}
	return p.DefaultOrder
}

// MergePlayerWeekView folds a slice of partial contributions into a
// single canonical PlayerWeekView. For each field, the merge walks the
// priority order and takes the first partial whose source-labelled
// contribution is non-zero.
//
// Empty input returns nil. All non-nil partials must share the same
// composite identity — mismatched partials are silently skipped; the
// caller is responsible for feeding one row's worth of partials at a
// time.
func MergePlayerWeekView(partials []PartialPlayerWeekView, priority MergePriority) *playerweekview.PlayerWeekView {
	// Index partials by source for O(1) lookup during field walks.
	bySource := make(map[string]*playerweekview.PlayerWeekView, len(partials))
	var identity *playerweekview.PlayerWeekView
	for _, p := range partials {
		if p.View == nil {
			continue
		}
		if identity == nil {
			identity = p.View
		} else if !sameIdentity(identity, p.View) {
			continue
		}
		bySource[p.Source] = p.View
	}
	if identity == nil {
		return nil
	}

	out := &playerweekview.PlayerWeekView{
		SeasonID:      identity.SeasonID,
		Week:          identity.Week,
		PlayerID:      identity.PlayerID,
		ScoringFormat: identity.ScoringFormat,
	}

	// Walk each field. The extractors close over bySource so the
	// per-field logic stays declarative — one line per field.
	pickFloat := func(field string, extract func(*playerweekview.PlayerWeekView) float64) float64 {
		for _, src := range priority.orderFor(field) {
			if v, ok := bySource[src]; ok {
				if x := extract(v); x != 0 {
					return x
				}
			}
		}
		return 0
	}
	pickInt := func(field string, extract func(*playerweekview.PlayerWeekView) int) int {
		for _, src := range priority.orderFor(field) {
			if v, ok := bySource[src]; ok {
				if x := extract(v); x != 0 {
					return x
				}
			}
		}
		return 0
	}
	pickString := func(field string, extract func(*playerweekview.PlayerWeekView) string) string {
		for _, src := range priority.orderFor(field) {
			if v, ok := bySource[src]; ok {
				if x := extract(v); x != "" {
					return x
				}
			}
		}
		return ""
	}
	pickBool := func(field string, extract func(*playerweekview.PlayerWeekView) bool) bool {
		for _, src := range priority.orderFor(field) {
			if v, ok := bySource[src]; ok {
				if extract(v) {
					return true
				}
			}
		}
		return false
	}

	// Numeric ranking.
	out.RankECR = pickFloat("rank_ecr", func(v *playerweekview.PlayerWeekView) float64 { return v.RankECR })
	out.RankMin = pickInt("rank_min", func(v *playerweekview.PlayerWeekView) int { return v.RankMin })
	out.RankMax = pickInt("rank_max", func(v *playerweekview.PlayerWeekView) int { return v.RankMax })
	out.RankStdDev = pickFloat("rank_stddev", func(v *playerweekview.PlayerWeekView) float64 { return v.RankStdDev })
	out.PositionRank = pickInt("position_rank", func(v *playerweekview.PlayerWeekView) int { return v.PositionRank })
	out.NumericTier = pickInt("numeric_tier", func(v *playerweekview.PlayerWeekView) int { return v.NumericTier })

	// Draft-only fields.
	out.ADP = pickFloat("adp", func(v *playerweekview.PlayerWeekView) float64 { return v.ADP })
	out.ADPStdDev = pickFloat("adp_stddev", func(v *playerweekview.PlayerWeekView) float64 { return v.ADPStdDev })

	// Projections.
	out.ProjectedPoints = pickFloat("projected_points", func(v *playerweekview.PlayerWeekView) float64 { return v.ProjectedPoints })

	// Analytical — scout territory.
	out.NarrativeTier = playerweekview.Tier(pickString("narrative_tier", func(v *playerweekview.PlayerWeekView) string { return string(v.NarrativeTier) }))
	out.Commentary = pickString("commentary", func(v *playerweekview.PlayerWeekView) string { return v.Commentary })
	out.VerdictTag = pickString("verdict_tag", func(v *playerweekview.PlayerWeekView) string { return v.VerdictTag })
	out.IsBreakout = pickBool("is_breakout", func(v *playerweekview.PlayerWeekView) bool { return v.IsBreakout })

	// Ownership signal.
	out.OwnershipPct = pickFloat("ownership_pct", func(v *playerweekview.PlayerWeekView) float64 { return v.OwnershipPct })

	// Team-context grades.
	out.TeamOLGrade = playerweekview.Grade(pickString("team_ol_grade", func(v *playerweekview.PlayerWeekView) string { return string(v.TeamOLGrade) }))
	out.TeamDefenseGrade = playerweekview.Grade(pickString("team_defense_grade", func(v *playerweekview.PlayerWeekView) string { return string(v.TeamDefenseGrade) }))
	out.TeamFantasyEnvGrade = playerweekview.Grade(pickString("team_fantasy_env_grade", func(v *playerweekview.PlayerWeekView) string { return string(v.TeamFantasyEnvGrade) }))

	// last_synced_at is set by the Writer (now()); nothing to merge.

	return out
}

func sameIdentity(a, b *playerweekview.PlayerWeekView) bool {
	return a.SeasonID == b.SeasonID &&
		a.Week == b.Week &&
		a.PlayerID == b.PlayerID &&
		a.ScoringFormat == b.ScoringFormat
}
