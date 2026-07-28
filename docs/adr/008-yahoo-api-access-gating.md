# ADR-008: Yahoo Fantasy Sports API access gating (2026)

**Status:** Accepted
**Date:** 2026-07-28
**Deciders:** @Jesse Molina

## Context

Yahoo introduced a gated approval process for Fantasy Sports API access
in 2026. Developer apps registered under the pre-2026 model — which
piggy (pigskin's predecessor) used successfully — no longer receive
implicit Fantasy Sports API permissions from the "Fantasy Sports —
Read/Write" checkbox alone. New apps must additionally submit an
application at Yahoo's developer portal describing intended use case,
expected users, business context, etc., and wait for Yahoo team review
and approval.

Discovered while validating Phase 3 (feat/26-phase-3-domain-data)
against a real Yahoo league. Reproduction:

1. `pigskin` app registered at developer.yahoo.com/apps/ with Fantasy
   Sports Read/Write checkbox saved and OAuth Client Type = Confidential.
2. `task auth:yahoo` — OAuth 2.0 + PKCE flow completes cleanly. Yahoo
   accepts `scope=fspt-w`, issues a bearer token, `pigskin-auth` writes
   the token to `./secrets/yahoo-token.json`. Auth mechanics work.
3. Every Fantasy Sports endpoint returns HTTP 403 with body:
   ```json
   { "error": {
       "xml:lang": "en-us",
       "description": "This application is not authorized to perform this action."
   }}
   ```
   Reproduced across five endpoints (`/league/{key}`, `/league/{key}/settings`,
   `/league/{key}/teams`, `/league/{key}/players`, `/league/{key}/draftresults`)
   and the user-leagues endpoint (`/users;use_login=1/games/leagues`) in
   both `nfl` and numeric `461` game-key variants.
4. Isolated via raw `curl` (`task probe:curl`) — same 403 outside our
   Go code. Not a client-side issue.

Yahoo's error message names the **application**, not the token or
scope, indicating the app registration lacks Fantasy Sports API
permission at Yahoo's approval-gate level despite the checkbox
showing checked in the app management UI.

Yahoo's "Apply for Yahoo Fantasy Sports API Access" form (linked from
the developer portal) confirms the change: "Access to the Yahoo Fantasy
Sports API is read-only by default. If your use case is unique and
requires read/write access, please include additional details in the
notes section." Review timeline: unspecified.

Phase 4-Yahoo (POST /admin/sync with the Yahoo Reader implementations
from Phase 3) is unshippable until this approval lands.

## Decision

**Park Yahoo integration; pivot to Sleeper as the primary source for
v0.1.0** per ADR-007.

Specifically:

1. **Submit the Yahoo Fantasy Sports API Access application** —
   documenting pigskin as a personal, single-user, mirror-only draft
   strategy tool. Read-only sufficient (matches ADR-006). Reference
   existing app ID.
2. **Keep the Yahoo scaffold in place** — `pkg/yahoo/` (HTTP client,
   wire types, endpoint methods, OAuth 2.0 + PKCE), `internal/data/yahoo/`
   (Reader impls for League, Team, Draft, PlayerListing), `cmd/pigskin-auth/`
   (bootstrap CLI), `cmd/pigskin-probe/` (wire diagnostic + curl variant).
   Nothing to delete. Un-parks the moment access lands.
3. **v0.1.0 ships without Yahoo** — cross-league bucket per ADR-007
   (Season, Player, DraftProfile) via Sleeper + FantasyPros adapters.
   Per-league bucket (League, Team, Draft, PlayerListing) parked.
4. **Track un-park conditions explicitly** — separate GitHub issue
   with status `blocked`, linking this ADR.

### Un-park conditions

All three must hold before Phase 4-Yahoo un-parks:

- Yahoo approves the Fantasy Sports API Access application (email or
  developer portal notification).
- `task probe:curl` returns HTTP 200 on at least the bare
  `/users;use_login=1/games/leagues` variant.
- `task probe:yahoo LEAGUE=<known-league-id>` returns wire responses
  without 403 errors.

When all three hold, the Yahoo Reader implementations from Phase 3
wire into `biz.SyncService` per the ADR-007 composition pattern; no
Yahoo code needs to be rewritten.

## Consequences

- **v0.1.0 remains shippable on its original ~2026-08-01 timeline.**
  The pivot to Sleeper + FantasyPros for cross-league data means the
  draft-prep MVP does not depend on Yahoo's review timeline.
- **The Yahoo scaffold from Phase 3 is preserved capital, not sunk
  cost.** ~500 loc of Yahoo adapter code + OAuth CLI + probe utility
  remain in the tree, ready to activate on approval.
- **Player identity revision (ADR-007) makes the Yahoo adapter easier
  to un-park, not harder.** The alias-table pattern means the Yahoo
  Reader translates Yahoo keys → canonical Player.ID via the same
  mechanism Sleeper already uses. No re-architecture.
- **The `fspt-w` OAuth scope constant in `pkg/yahoo` stays.** It's
  what Yahoo accepts today (confirmed via successful token issuance).
  When approval lands, the scope value is already correct.
- **Yahoo approval may allow tightening to `fspt-r`** (Yahoo's stated
  default). If the approval email specifies read-only, `pkg/yahoo.Scopes`
  changes to `[]string{"fspt-r"}` — one-line edit + token re-issue.
- **The `pigskin-probe yahoo leagues` subcommand becomes the acceptance
  test for un-park.** When it returns real league data instead of 403,
  the block is lifted.
- **Pigskin's stress-test framing (CLAUDE.md) picks up a new data
  point.** Framework stack + upstream RFC filings validated fast; but
  Yahoo's platform gating is an unblockable external dependency. The
  domain-first architecture (ADR-007) is the response: never let a
  single external platform dictate the domain shape or the milestone.

## Alternatives Considered

- **Wait for Yahoo approval before shipping v0.1.0.** Rejected —
  approval timeline unknown, and draft season is a hard forcing
  function. Waiting risks missing the season entirely.
- **Delete + recreate the Yahoo app.** Tried during discovery; new app
  registration form no longer offers Fantasy Sports permission
  directly. The gate is now the application form, not the app
  registration checkbox.
- **Skip Yahoo entirely and remove the scaffold.** Rejected — Yahoo
  remains the intended long-term primary source for per-league data
  (my actual league runs on Yahoo). Removing the code creates
  re-implementation debt when approval lands. Parking is cheaper.
- **Use ESPN Fantasy API instead of Yahoo** (cookie-based, undocumented,
  ToS-grey). Rejected — same class of platform lock-in; ToS risk
  higher; not the actual league I need to sync. Kept as backup if
  Yahoo approval never comes.
- **Manual CSV import from Yahoo web UI export** (offline path).
  Considered viable as a v0.1.0-alt path for the per-league bucket;
  not adopted as primary because it requires manual operator action
  per sync. Kept in mind as an offline escape hatch.

## References

- ADR-006 — mirror-only scope (unchanged; read-only Yahoo approval
  aligns with this)
- ADR-007 — Domain-driven multi-source architecture (companion; the
  pivot that lets v0.1.0 ship without Yahoo)
- `pkg/yahoo/` — Yahoo HTTP client + wire types (ready for un-park)
- `internal/data/yahoo/` — Yahoo Reader implementations (ready for
  un-park)
- `cmd/pigskin-auth/yahoo.go` — OAuth 2.0 + PKCE bootstrap (working)
- `cmd/pigskin-probe/` — wire diagnostic; `task probe:curl` is the
  isolation harness that proved the 403 is Yahoo-side, not ours
- Yahoo Fantasy Sports API Access application form — Yahoo developer
  portal (link changes; discoverable from the App management page)
