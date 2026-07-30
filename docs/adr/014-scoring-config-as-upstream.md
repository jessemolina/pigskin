# ADR-014: Scoring config as source-agnostic Upstream; file adapter as seed source

**Status:** Accepted
**Date:** 2026-07-30
**Deciders:** @Jesse Molina
**Amends:** ADR-006 (mirror-only scope), ADR-013 (Upstream vs Reader split)

## Context

Prior to this ADR, biz owned two hand-authored scoring literals —
`biz.TacosAndCervezaRules()` and `biz.FratasyRules()` — that returned
`*biz.ScoringRules` values for the two known leagues. The domain
aggregate `league.LeagueSettings.Scoring` existed but was an opaque
`map[int]float64` of source-provided stat IDs, unpopulated by any
adapter and unread by biz. The doc comment on `biz.ScoringRules`
already declared the target shape: "derived from
`league.LeagueSettings.Scoring` at compose time; the domain
aggregate never carries this shape directly." No translator existed.

Three concrete drivers pushed this from "eventually" to "now":

1. **A second league** (Yahoo "Tacos & Cerveza") with materially
   different scoring surfaced the need to run the compute path over
   multiple rulesets in the same board endpoint. Continuing to
   hand-code a third, fourth, or Nth league factory scales poorly.
2. **A future frontend** cannot render Go literals. Whatever surfaces
   scoring in a UI — settings viewer, league picker, per-league
   projections — needs data, not code.
3. **The Yahoo API endpoint set** (`/league/{key}/settings`) returns
   scoring configuration as data. When ADR-008 unblocks Yahoo access,
   pigskin will sync the same shape from Yahoo that a hand-authored
   YAML file expresses today. The seam should exist ahead of that
   sync, not be retrofitted around it.

## Decision

**Scoring configuration flows through the standard Upstream → sync →
canonical-store pipeline established by ADR-013.** The source of a
league's scoring config is a wired `league.Upstream` implementation,
not a biz-owned Go literal.

Concretely:

### 1. Domain reshape

`league.ScoringSettings` becomes a source-neutral structured value
object with flat scalar fields for per-yard rates, TD values,
reception value, and kicker distance buckets, plus `[]Bracket` slices
for yardage-threshold bonuses and points-allowed tables. Explosive-
play (40-yd) bonuses live as flat per-event fields. `league.Bracket`
moves from biz to domain as part of the value object.

Rationale: the previous `map[int]float64` shape assumed Yahoo was the
only source and its stat IDs were free vocabulary. With multiple
sources authoring the same shape (file YAML today; Yahoo, ESPN
tomorrow), the domain type expresses pigskin's neutral vocabulary and
each adapter translates its native shape into it.

### 2. Upstream interface

`league.Upstream` is added per ADR-013 — List-only, returns partial
`*League` values with `Settings.Scoring` populated in domain shape
and source-native keys resolved via alias.

### 3. File-backed Upstream

`internal/data/file/` is a new source-adapter package. Its
`LeagueUpstream` reads YAML documents under a configured directory
(`configs/scoring/*.yaml` in v0.1.x), parses each into a private wire
type, and translates to `*league.League`. YAML shape mirrors
`ScoringSettings` with human-friendly nesting (`passing.per_yard`,
`rushing.yardage_bonuses[]`, etc.). Committed configs today:
`configs/scoring/tacos.yaml` and `configs/scoring/fratasy.yaml`.

The file YAML carries `version: 1` for forward compatibility and a
`provenance` block (`authored_by`, `source`, `verified_at`) mirroring
the scout-source pattern. `Bracket` carries a `mode` field
(`select-one` today; `cumulative` reserved) so future extension is
data-only, not schema-breaking.

### 4. Sync integration

`biz.SyncService` gains a `leagueUp league.Upstream` dependency and a
`SyncLeagues(ctx, seasonID)` method. `SyncAll` runs `SyncLeagues`
first (config before dependent data), then Player, then
PlayerWeekView. `POST /admin/sync/leagues` exposes the leagues-only
variant for fast iteration on scoring configs without paying the
FantasyPros sync cost.

### 5. biz layer collapse

`biz.ScoringRules` is deleted. `biz.ComputeFantasyPoints` now takes
`*league.ScoringSettings` directly. `biz.TacosAndCervezaRules()` and
`biz.FratasyRules()` are removed from production paths; the two-
league literal values live as inline `*_test.go` helpers where they
existed only as fixtures. Only `pickBracket` and `isDefensiveLine`
remain private in biz — arithmetic details that never left the
package.

### 6. Board endpoint

`GET /admin/board.csv?scope=tacos|fratasy` resolves the scope to a
canonical UUID via the file-source alias
(`filedata.LeagueIDFor("tacos")` = deterministic UUIDv5), fetches the
persisted League via `Registry.League.Get`, and passes it to
`biz.BuildBoard` as `BoardOptions.LeagueScoping`. Unknown scopes fall
through as filename tags. A league scope that names an unsynced
league returns 404 with an explicit "run POST /admin/sync/leagues
first" message.

`LeagueScoping *league.League` on `BoardOptions` is the seam through
which the compute path will consume rules; the actual
`ProjectedPoints` override via raw projected stats × ComputeFantasyPoints
is deferred to a follow-up (see "Deferred" below) because it depends
on an aggregate not yet in v0.1.0.

### 7. Coexistence with future platform sources

When ADR-008 unblocks Yahoo, a `yahoo.LeagueUpstream` implementation
lands alongside the file adapter. Both satisfy `league.Upstream`;
`cmd/pigskin/main.go` composes whichever is appropriate per league
(or both, with `SyncService` using the existing `MergePriority`
pattern from ADR-007 §5). No code in biz, api, or the read side
changes. The file adapter stays as the seed source for leagues
without a platform binding (obscure home leagues, hand-authored
formats, testing).

## Consequences

- **File configs are seed data, not runtime overrides.** They flow
  through `POST /admin/sync/leagues` → postgres. Reads always hit
  postgres. One dispatch path forever.
- **Bad YAML fails at sync time**, with the same error semantics as a
  bad API response. Unsupported schema versions or bracket modes
  panic loudly rather than silently misinterpret.
- **Adding a new league is data-only** — commit a YAML file, re-sync.
  No recompile, no branch.
- **Adding a new source is one Upstream implementation** — reuse the
  same sync, store, and read pipeline. `MergePriority` handles
  same-league-across-sources when it happens.
- **Domain type can grow to model new scoring dimensions** (IDP,
  fine-grained kicker distances, cumulative brackets) as leagues need
  them; both file and platform adapters benefit from a single
  extension.
- **Config discipline** — env var `PIGSKIN_FILES_SCORING_DIR` selects
  the directory (default `configs/scoring`); ADR-004 trigger
  discipline preserved.
- **Frontend-ready read surface**. The domain reshape enables a thin
  JSON handler — `GET /v1/leagues/:id` returns the full `League`
  aggregate with `Settings.Scoring` inline (see
  `internal/api/v1/leagues.go`). No biz-layer translation on the read
  path; the wire shape mirrors the domain shape 1:1 with snake_case
  field naming for stability across future domain refactors.

## Deferred

The following are follow-up work explicitly out of scope for this
ADR's landing PR:

- **Raw projected-stats sync + `ProjectedPlayerWeek` aggregate.** The
  full compute path — FantasyPros projections → PlayerWeekStat-shaped
  values → ComputeFantasyPoints over `LeagueScoping.Settings.Scoring`
  — requires a new sibling aggregate (per issue #56 Stage 1's
  original scope). `LeagueScoping` on `BoardOptions` is the seam it
  will consume when it lands.
- **Yardage-bonus interpolation** (issue #56 Stage 2), **explosive-
  play approximation** (Stage 3), **`tacos_rank` cross-check column**
  (Stage 4) — each layers on top of the compute path.
- **Yahoo `LeagueUpstream`** (ADR-008 gated).
- **Extending `ScoringSettings` for IDP, cumulative brackets,
  fine-grained kicker distances.** Extend when the shape stops
  fitting, not preemptively.
- **Roster externalization to YAML.** `LeagueSettings.Roster` is next
  to `Scoring` in the domain but stays hand-authored today
  (`biz.FratasyRoster()`) because `RosterConfig` also carries derived
  replacement-rank guidance for VOR, which is analytics rather than
  pure config. Externalize when a third league lands.

## Alternatives Considered

- **B.2 — YAML in Yahoo's source shape.** Rejected: pigskin hasn't
  seen Yahoo's payload yet; authoring YAML that mirrors a hypothesis
  is speculation and rework-prone. B.1 (author in pigskin's neutral
  shape) accepts two small translators when Yahoo lands rather than
  betting on a hypothetical wire shape now.
- **File loader as a biz helper.** Rejected: biz would carry
  file-parsing (belongs in `internal/data/`), the read path would
  branch between postgres and in-memory, and file configs wouldn't
  participate in ADR-004 trigger discipline.
- **Keep the biz factories, add a translator alongside.** Rejected:
  two paths to the same value produce drift. The factories were
  documented as stubs from day one; deleting them removes the
  temptation to hand-edit rules in Go.

## References

- ADR-006 — Mirror-only scope (amended by this ADR to "mirror from
  configured sources, one of which may be a repo file")
- ADR-007 §5 — Multi-source merge
- ADR-010 — Calculate-path fantasy points (this ADR extends the
  path's rule-source from hand-authored to Upstream-populated)
- ADR-013 — Upstream vs Reader split (this ADR is the second
  application after Player and PlayerWeekView)
- `.claude/memory/notes/issue-56-scoring-config-as-upstream.md` —
  design proposal captured during branch kickoff
- `.claude/memory/notes/2026-leagues-scoring.md` — the two leagues'
  full scoring rules
