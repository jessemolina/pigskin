---
name: loading-scout
description: SKELETON — pending domain aggregate. Will load a normalized scout JSON (data/{source}/{year}/normalized/{scope}.json) into pigskin's postgres store once the scout aggregate + Reader/Writer lands. Source-agnostic; walks any LLM-vendor tree. Preserves source + model metadata into the persisted aggregate so downstream analysis can compare models. Do not invoke yet; falls through with a clear "not implemented" message. Trigger with 'load scout', 'ingest scout', 'push scout to db'.
allowed-tools: "Read, Bash(ls:*)"
argument-hint: "<normalized-json-path> | all <year> [<source>]"
model: inherit
---

# Loading Scout — SKELETON

**Status: not implemented.** This skill is a placeholder documenting
what the loader will do once the scout aggregate exists in pigskin's
domain layer. Invoking it today returns a "not implemented" message
and stops.

## What this will do (when unblocked)

- Read a normalized scout JSON produced by `extracting-scout`.
- Persist the `source`, `model`, `model_family`, `generator`,
  `generated_at` fields as provenance columns on the scout aggregate
  — model comparison ("Claude Sonnet vs GPT-4 grade correlation") is
  a first-class query.
- Resolve `team.abbr` → `Team.ID` (canonical UUID) via the team alias
  table (or a small `team_abbrs` reference table, TBD when scout
  aggregate lands).
- Resolve player names → `Player.ID` via `player_source_ids` — first
  match against Sleeper aliases (which carry canonical names + team),
  fall back to `player_source_ids('manual', ...)` for unmatched
  entries, fall back to a "quarantine" table for entries that can't be
  resolved.
- POST to a `pigskin` HTTP endpoint (or invoke a `pigskin-load` CLI,
  TBD) to persist the scout aggregate transactionally.
- Report load counts + unresolved-entry list, keyed by source.

## Blocked on

- `internal/domain/scout/` aggregate (TeamScout + PlayerScout) — not
  yet filed as an ADR or issue.
- `internal/data/postgres/scout.go` Writer implementation.
- Team-abbreviation alias resolution — needs a decision on whether
  `team_abbrs` is a static reference table (32 rows, hand-maintained)
  or joins through Sleeper's cross-source ids.
- ADR: does the scout aggregate live in the per-league bucket
  (competition-scoped) or the cross-league bucket (canonical per
  team-season, opinion-flavored)? Likely cross-league since scout is
  an LLM's opinion about a team, not about a specific league.
- Provenance model: single-row-per-scout with (source, model,
  generated_at) as composite key, OR one canonical row per
  team-season with a `scout_observations` side table carrying all
  model outputs. Second option is what enables model-comparison
  queries; recommend that when the aggregate lands.

## Workflow (today)

1. Report "loading-scout is not implemented — see SKILL.md for
   dependencies" and exit.

Do NOT attempt a partial implementation. This skill exists so the
pipeline shape is documented end-to-end.

## If you cannot complete the task

Not applicable — the "can't complete" is the entire behavior for this
phase.
