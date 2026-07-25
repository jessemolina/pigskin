# ADR-006: Mirror-only scope; canonical stats out of scope

**Status:** Proposed
**Date:** 2026-07-24
**Deciders:** @Jesse Molina

## Context

pigskin could be positioned in two very different ways:

1. **Mirror** — surface what fantasy platforms (Yahoo, ESPN) already tell us: rankings, ADP, ownership%, per-league projections computed by the platform. Value is aggregation across leagues and platforms.
2. **Canonical / analytics engine** — own opinions: canonical NFL production stats (sourced from nflverse, Sportradar, or scraping), our own projection models, a scoring engine that applies league rules to canonical stats. Value is differentiated analysis.

Option 2 is a much larger project. It requires external data sources (potentially paid), scoring rule parsers, projection models, and ongoing calibration. The skill set and infrastructure required overlap only partially with what pigskin needs to be a good mirror.

The user's stated objective is draft planning + competitive management across two leagues. Draft planning gets 90% of its value from mirroring (Yahoo's ADP is what you'd act on). Season management value is where mirroring starts feeling thin, but not enough to justify the scope explosion.

## Decision

**pigskin v0.1.0 through v0.2.0 is mirror-only.** pigskin surfaces platform-provided data without computing its own opinions.

Specifically **out of scope**:

- Canonical NFL production stats (real game-by-game numbers)
- Own projection models (weekly or seasonal)
- Own scoring engine (applying league rules to canonical stats)
- Trade evaluators, start/sit recommenders, waiver targets that reason from canonical data

Specifically **in scope**:

- Consolidating and normalizing platform-provided rankings, ADP, projections, ownership%, availability
- Aggregating across leagues (same player viewed through two league lenses)
- Historical snapshots (v0.2.0 adds weekly PlayerListing history)
- Draft results and roster state

**If mirroring proves insufficient** — spin up a sibling service (`service-pigskin-analytics` or similar) that consumes from pigskin's HTTP API and adds canonical data + own opinions. Do not absorb it into pigskin.

**Status is Proposed**: strategic scope decision. May be revisited if actual use during draft/season reveals the mirror-only value is materially thin.

## Consequences

- **No dependencies on nflverse, Sportradar, PFF, or scrape infrastructure** — dramatically reduces scope, cost, and maintenance.
- **Draft-day value is real** — users see consolidated Yahoo ADP/rankings across their leagues.
- **Season strategy value is bounded** — v0.2.0 weekly refresh adds aggregation but not novel analysis.
- **Clean separation of concerns** — pigskin remains a data platform; analysis lives elsewhere if it lives at all.
- **Reversibility** — decision can be revisited without penalty; the mirror-only architecture doesn't preclude adding a canonical layer later.

## Alternatives Considered

- **Canonical stats + own scoring engine from day one.** Rejected: too large a project. Would push v0.1.0 delivery past draft season and introduce dependency and calibration burdens that dilute the core pipeline work.
- **Hybrid (mirror + limited own opinions, like a "confidence score" over Yahoo's ranking).** Rejected: no clean line, invites scope creep. Either we own opinions or we don't.

## References

- `.claude/memory/plans/v0-1-0.md` — scope framing
- `docs/design/ontology.md` — mirror-only shape reflected in aggregate design (no `PlayerStats` aggregate in v0.1.0)
