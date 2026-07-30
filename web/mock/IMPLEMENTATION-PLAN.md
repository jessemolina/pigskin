# pigskin draft companion — implementation plan

Target: turn `Pigskin Draft.dc.html` (interactive mock) into a shipped mobile
web app backed by pigskin over **Connect RPC**.

Read this alongside the mock. The mock is the specification of record for
behaviour and copy; this document says how to build it for real, what the
backend must grow, and in what order.

---

## 0. What the mock is, and how to read it

| Artifact | What it is |
|---|---|
| `Pigskin Draft.dc.html` | Single-file interactive prototype. Real state, real derivations, mock player pool. |
| `nocturne.css` | Design tokens (copied from the Nocturne design system). The source of every color, radius, shadow and spacing value. |
| `_ds/nocturne-*/` | Full design system: readme (voice + rules), component classes, foundations. |

Inside the mock, three functions carry all the logic worth porting:

- `Component.getPool(league)` — builds the board: per-league projections,
  positional tiers, tier breaks, VOR. **This is the client mirror of what
  `BuildBoard` does server-side.** In production most of it moves to the server.
- `derive()` — per-render draft state: who is taken, your roster by slot, bye
  counts, open needs, next pick, and the annotated available list.
- `renderVals()` — presentation. Fit lines, recommendation ordering, dashboards,
  agent answers, all the copy.

Everything below references those by name.

---

## 1. Architecture

```
┌─────────────────────────────────────────────┐
│ Mobile web client (React + Connect-Web)      │
│  ├── transport: @connectrpc/connect-web      │
│  ├── query layer: TanStack Query             │
│  ├── draft store: local-first, optimistic    │
│  └── derived layer: fit/score/dashboards     │
└───────────────┬─────────────────────────────┘
                │ Connect (HTTP/1.1 + JSON in dev, binary proto in prod)
┌───────────────▼─────────────────────────────┐
│ pigskin service (Go, connect-go)             │
│  ├── BoardService    (exists as REST v1)     │
│  ├── LeagueService   (exists as REST v1)     │
│  ├── DraftService    (NEW — write surface)   │
│  └── AgentService    (NEW — tool surface)    │
└─────────────────────────────────────────────┘
```

**Local-first is not optional.** A draft room is 90 seconds per pick in a bar
on cellular. Every write is applied to local state immediately and reconciled
in the background; a failed sync must never block recording a pick. Persist the
draft store to IndexedDB and rehydrate on load — a refresh mid-draft must not
lose the room.

### Client stack

- React 18 + TypeScript, Vite.
- `@connectrpc/connect-web` + `@bufbuild/protobuf`, generated with `buf`.
- TanStack Query for board/league reads (long `staleTime`; the board changes
  only on sync).
- Zustand (or equivalent) for the draft store — picks, roster, queue, rules,
  clock. Persisted.
- No CSS framework. Nocturne tokens via `styles.css`, everything else inline or
  in a thin styled layer. See §7.

---

## 2. Connect RPC contract

### 2.1 Existing reads, ported

The v1 REST surface (`docs/api/openapi.yaml`) maps 1:1. Field names stay
snake_case in proto and become camelCase in generated TS — keep the proto names
identical to the REST wire names so the two contracts never drift.

```proto
// api/pigskin/v1/league.proto
service LeagueService {
  rpc ListLeagues(ListLeaguesRequest) returns (ListLeaguesResponse);
  rpc GetLeague(GetLeagueRequest) returns (GetLeagueResponse);   // settings.scoring inline
}

// api/pigskin/v1/board.proto
service BoardService {
  rpc GetBoard(GetBoardRequest) returns (GetBoardResponse);
}

message GetBoardRequest {
  string scope = 1;                  // "tacos" | "fratasy"
  optional string format = 2;        // ppr | half | std
  repeated string positions = 3;
  optional double max_rank = 4;
  optional string sort = 5;          // adp | rank | proj | vor
  optional bool include_undrafted = 6;
}

message BoardRow {
  string player_id = 1;  string full_name = 2;  string position = 3;
  string nfl_team = 4;   int32  bye_week = 5;   string injury_status = 6;
  double rank_ecr = 7;   int32  position_rank = 8;
  double adp = 9;        double adp_delta = 10;
  int32  numeric_tier = 11;
  double projected_points = 12;
  double vor = 13;
  bool   tier_break = 14;  double tier_break_pts = 15;
  // team context, currently on PlayerWeekView
  string team_ol_grade = 16; string team_defense_grade = 17; string team_fantasy_env_grade = 18;
}
```

`Grade` stays stringly-typed on the wire (`Elite | Above Average | Average |
Below Average | Weak`) to match the existing contract. The client maps to an
ordinal −2..+2 for the segment meters in the player sheet.

**Health:** keep `GET /v1/healthz` as plain REST. The setup screen's connect
step probes it before opening a Connect channel; a gRPC health probe would fail
opaquely for the exact class of error (wrong host, no TLS, Tailscale down) the
screen exists to diagnose.

### 2.2 New: DraftService (the write surface)

This is the piece the domain has modelled (`Draft` aggregate with `picks[]`)
but never wired end to end. The mock is the driver.

```proto
service DraftService {
  rpc CreateDraft(CreateDraftRequest) returns (CreateDraftResponse);
  rpc GetDraft(GetDraftRequest) returns (GetDraftResponse);
  rpc RecordPick(RecordPickRequest) returns (RecordPickResponse);
  rpc UndoPick(UndoPickRequest) returns (UndoPickResponse);
  rpc AmendPick(AmendPickRequest) returns (AmendPickResponse);   // "wrong player" correction
  rpc ResetDraft(ResetDraftRequest) returns (ResetDraftResponse);
  rpc UpdateDraftConfig(UpdateDraftConfigRequest) returns (UpdateDraftConfigResponse);
  rpc WatchDraft(WatchDraftRequest) returns (stream DraftEvent);  // server-stream, see §2.4
}

message DraftConfig {
  string league_id = 1;
  int32  num_teams = 2;          // from league.num_teams, not user input
  int32  my_slot = 3;            // 1..num_teams
  DraftType type = 4;            // SNAKE | AUCTION (auction out of scope for v1)
  int32  seconds_per_pick = 5;   // 0 = untimed
}

message Pick {
  int32  pick = 1;               // 1-indexed overall
  int32  slot = 2;               // team slot, derived: snake(pick, num_teams)
  string player_id = 3;
  google.protobuf.Timestamp recorded_at = 4;
  string client_pick_id = 5;     // idempotency key, client-generated ULID
}
```

Rules the server owns:

- `slot` is **derived**, never accepted from the client:
  `round = ceil(pick / n); i = pick − (round−1)·n; slot = odd(round) ? i : n+1−i`.
  The mock has this as `Component.slotForPick`. Port it and unit-test both
  parities — a wrong parity silently attributes picks to the wrong team, which
  is what the mock's `mySlot` bug class looks like.
- `RecordPick` is idempotent on `client_pick_id`. Retries on a flaky connection
  must not double-record.
- `RecordPick` rejects a `player_id` already picked in this draft
  (`AlreadyExists`), and a `pick` number that is not `current_pick`
  (`FailedPrecondition`) — except when `allow_backfill` is set, which the
  "catch me up" entry mode uses.
- `UndoPick` only removes the highest pick number (`FailedPrecondition`
  otherwise). Anything deeper is an `AmendPick`.
- `AmendPick` replaces the player at a given pick without renumbering.

Auth: the draft aggregate is per-user, so this needs the first real identity
story. Simplest cut that is not a lie — a bearer token issued out of band,
carried by a Connect interceptor, scoped to one user. Do not ship
`DraftService` unauthenticated on a tailnet and call it done; the moment it is
port-forwarded, anyone can write your draft.

### 2.3 Roster and queue

`RosterConfig` gives slot shape; there is no aggregate for "which player is in
which slot". Two options:

- **A (recommended for v1):** slot assignment stays client-derived from
  `picks[]` + `RosterConfig`. It is a pure function, it is already written
  (`derive()` → `slots`), and it means no new aggregate.
- **B:** server-side `RosterSlot` aggregate. Only worth it when a second client
  (web + phone simultaneously) needs to agree on an ambiguous FLEX assignment.

Queue: client-side, persisted locally, for v1. Promote to
`DraftService.UpdateQueue` only if cross-device sync becomes real. The queue
carries intent (`target_slot`, `draft_when`), so if it does go server-side it
needs its own message, not a list of IDs.

### 2.4 Live draft state

There is no sync from Yahoo/ESPN draft rooms. Be honest about it in the UI
(the mock is — the setup step says the companion does not talk to the draft
room, and the clock is manual for that reason).

`WatchDraft` exists for the *multi-device* case, not the platform case: your
laptop and phone watching the same draft. Server-stream `DraftEvent`
(`pick_recorded`, `pick_undone`, `pick_amended`, `config_changed`,
`draft_reset`). Client applies events it did not originate.

If platform draft-room sync is ever built, it lands as an upstream Reader per
ADR-013 producing the same `RecordPick` calls — the client does not change.

### 2.5 AgentService (the LLM tool surface)

The mock ships an agent sheet whose answers are computed locally. That was
deliberate: it proves the *questions* and the *shape of the answers* before
committing to an inference bill. Production keeps the same four questions
working offline, and adds free-form via the service.

```proto
service AgentService {
  rpc Ask(AskRequest) returns (stream AskChunk);   // streamed tokens
}

message AskRequest {
  string draft_id = 1;
  string question = 2;
  AgentContext context = 3;      // client-supplied snapshot, see below
}

message AskChunk {
  oneof chunk {
    string text_delta = 1;
    ToolCall tool_call = 2;      // surfaced in UI as a "reading the board" line
    AskCitation citation = 3;    // player_id + field the claim rests on
  }
}
```

Tools the model gets (mirroring the mock's footer lines, which name them
already):

| Tool | Returns | Notes |
|---|---|---|
| `board.rows(scope, positions?, limit?)` | Annotated rows | The same `GetBoard` data |
| `roster.state(draft_id)` | Slots, filled/open, bye tally | Derived server-side from picks |
| `draft.state(draft_id)` | Current pick, round, next own pick, recent picks | |
| `rules.evaluate(draft_id, player_id)` | Which rules a pick would violate | Same engine as §5.4 |
| `draft.record_pick(...)` | Writes | **Confirmation-gated in the UI. Never auto-executed.** |

Non-negotiables, from ADR-006:

- The agent may **not** invent projections, confidence scores, or game-level
  stats. It reasons over mirrored data only.
- Every claim cites the field it came from. The mock's answer footer
  (`boards.get(scope) · adp_delta scan over 47 rows`) becomes real citations.
- Answers must degrade: if the service is unreachable, the four canned
  intents still answer locally. A draft companion that goes blank when the
  network drops is worse than no agent.

---

## 3. Client data flow

```
setup ──► LeagueService.ListLeagues ──► pick scope
      ──► BoardService.GetBoard(scope) ──► board cache (TanStack Query)
      ──► DraftService.CreateDraft(config) ──► draft_id
draft ──► local store (picks, queue, rules, clock)
      ──► RecordPick / UndoPick / AmendPick (optimistic, queued when offline)
      ──► derived layer recomputes on every store change
```

**The derived layer is the product.** It is a pure function of
`(board, picks, my_slot, roster_config, rules)`. Keep it in one module with no
React and no network in it, and unit-test it hard — every fit line, every
recommendation, every dashboard number falls out of it. In the mock it is
`derive()` + the top half of `renderVals()`.

Recompute cost is trivial (≈60 rows × a dozen fields), so recompute on every
change rather than caching cleverly. Memoise once at the store selector level.

---

## 4. Screens

Navigation is four destinations, and this is a rule, not a layout preference:
**a destination is a distinct information layer; everything else is a filter or
a mode.**

```
Draft  |  Board  |  Team  |  Plan
```

Queue is a filter of the player market, not a destination. Compare and
Emergency are transient modes. Do not add a fifth tab without deleting one.

### 4.1 Setup (pre-draft stepper)

Four steps, forward-gated, with a rail that allows stepping back to any
completed step.

1. **Connect** — base URL field, `GET /v1/healthz`, show the actual response
   body and latency. On failure, say which failure: DNS, refused, TLS, 404.
   This screen is the difference between "it doesn't work" and "your tailnet is
   down".
2. **League** — `ListLeagues`, render each brief with UUID prefix, platform,
   team count, `draft_status`, `last_synced_at`. Selecting sets the scope. If
   `GetBoard` later 404s with "league not synced", surface the operator
   instruction verbatim (`POST /admin/sync/leagues`).
3. **Board** — `GetBoard` with a real progress state and row count, then meta
   chips from `meta` (scope, season_id, week, format, rows). Carries the #58
   caveat: `projected_points` is not yet league-scoped.
4. **Configure** — draft position 1..N (chips), pick clock
   (30/60/90/120/untimed), roster shape read back from `settings.roster`,
   strategy rule toggles, and the per-slot rule of thumb (§5.6).

Ends in `CreateDraft` → draft room. Reachable again mid-draft: reset returns
here; "re-sync board" returns to step 3 keeping picks.

### 4.2 Draft (the main screen)

Persistent header on every screen:

- League chip with an explicit **Switch** affordance (one tap → league sheet).
  League context is the app's fingerprint; it is never a passive label.
- Pick number + round, on-the-clock team (`Team {slot}`, or "You are on the
  clock · Team {n}").
- Pick clock: tap to hold/start, `↺` to reset, thin progress rule beneath.
  Manual because there is no room sync — see §2.4.
- "You pick in {n} · at {pick}" — the absolute pick number matters because it
  is what you compare against ADP.
- Needs strip: open starting slots, filled ones muted.
- `✻ Ask` and emergency (`SOS`) buttons.

Body: search, position filters (+ Queue with count), sort
(Recommended default), Compare toggle, then rows.

**Row anatomy** (three information tiers, per the design brief):

```
[POS]  Player Name                                    412.7
       WR3 · CIN · Bye 8                               proj
       Tier 2  VOR +76  ADP 15      [Value +8]
       ● Strong fit · fills WR2                      [Draft]
```

- ADP is always visible in the mono stat line. The Value/Reach tag is
  additional signal (|adp_delta| ≥ 4), never the thing that displaces ADP.
- Fit line is the interpretation layer — §5.3.
- Tier-cliff divider renders between rows when `tier_break` and the sort is not
  Recommended (in Recommended order a positional cliff divider would be
  meaningless).
- Row taps open the player sheet; the Draft button records the pick and stops
  propagation.

### 4.3 Player sheet

6-cell stat grid (proj, VOR, tier, ADP, rank_ecr, adp_delta), "Recommended
because" bullets, team-context grades as 5-segment meters, cross-league
comparison line ("In Fratasy: WR9 · 246.0 proj · VOR +31 · 4 spots worse
here"), availability read against your next pick, then Draft / Queue.

### 4.4 Board

League layer. Draft pulse (picks, round, average vs ADP, run detection,
positional split bar), a 12-team leaderboard by projected starters with value
banked, then the pick feed with filters. Undo on the most recent pick, Fix on
any earlier one.

### 4.5 Team

Your layer. Personal dashboard (projected starters, league rank, VOR captured,
value vs ADP, plus a one-line read on the biggest problem), slot-by-slot
starters with urgency and best-available for empty slots, bye exposure bars,
bench.

### 4.6 Plan

Round plan that re-derives from actual picks (once two WRs are in, R4 changes
from "WR2 or receiving RB" to "RB2 preferred — WR requirement satisfied"), then
the rule toggles with live status per rule.

### 4.7 Modes

- **Compare** — select 2–3, comparison grid, verdict ordered
  Need > Tier > VOR > Value > Bye.
- **Emergency** — top available with reaches over 15 picks removed, sorted by
  open starting slot then VOR, three names, one tap each.
- **Ask** — agent sheet, §2.5.
- **Fix** — correct a mis-recorded pick.

---

## 5. The derived layer, specified

Port these exactly. They are what makes the product; getting them subtly wrong
produces plausible-looking bad advice.

### 5.1 Board construction (server-side in production)

Per position, sorted by projection descending:

- **Tier**: increment when the gap to the previous player ≥ a positional
  threshold (mock: QB 20, RB 15, WR 14, TE 20, K 8, DEF 8, IDP 10). Server-side
  this should come from FantasyPros `numeric_tier` where available and fall
  back to gap detection.
- **tier_break / tier_break_pts**: true when the next player is in a different
  tier; magnitude is the projection gap to him.
- **VOR**: `projected_points − replacement.projected_points`, replacement =
  the player at index `teams × starters_at_position` (mock: QB 12, RB 30,
  WR 36, TE 14, K 12, DEF 12, IDP 12). Derive the multiplier from
  `RosterConfig` rather than hardcoding, so it re-derives per league.
- **adp_delta**: `adp − rank_ecr`. Positive = value.

Blocked on **#58** for league-scoped `projected_points`; #59 and #60 refine it.
Build against the field now; the numbers become real when it lands. **#61**
adds `tacos_rank` — surface it in the player sheet as "our valuation vs market"
once present.

### 5.2 Roster and needs

Assign each of your picks in pick order to the first empty slot matching its
position, else FLEX if RB/WR/TE, else bench. Slot labels number repeats
(`RB1`, `RB2`). Needs = open starting slots in that order. Bye counts are
computed over **starters only**, not the whole roster.

### 5.3 Fit line

First matching branch wins. The order encodes the priority:

1. Rule violation (other than bye) → `Rule conflict · {rule}` (bad)
2. Bye conflict, ≥2 starters on that week and the player would start →
   `Bye conflict · 2 starters already in week {n}` (warn)
3. Reach > 12 picks ahead of ADP → `Reach · {n} picks ahead of ADP` (warn)
4. Fills an open slot and is a tier break → `Strong fit · fills {slot}, last of tier {n}` (good)
5. Fills an open slot → `Strong fit · fills {slot}` (good)
6. Tier break with some need → `Good value · last of tier {n} ({pts} pt cliff)` (good)
7. No need → `Low need · {pos} already filled` (dim)
8. Fallen 6+ past ADP → `Value · {n} picks past ADP` (good)
9. Otherwise → `Depth · {pos} bench value` (dim)

### 5.4 Recommendation score

```
score = 0.38·vorNorm
      + 0.24·need
      + 0.14·valueNorm
      + 0.10·tierCliff
      + 0.06·projNorm
      − 0.14·(byeConflict)
      − 0.11·(violations)
```

- `need`: 1 if a starting slot at that position is open; 0.55 if only FLEX is
  open and the position is FLEX-eligible; 0.10 otherwise. K/DEF are 0.02 until
  round 13, IDP 0.04 until round 12, backup QB 0.04.
- `valueNorm`: `clamp((current_pick − adp + 8) / 26, 0, 1)`.
- `tierCliff`: `min(1, tier_break_pts / 34)`.

**These weights are a starting position, not a truth.** Expose them behind a
dev flag and tune against a real draft. If a `/v1/recommendations` endpoint is
ever built, it must return the *inputs and the weights*, not just an ordering —
the product promise is that reasoning is never hidden.

### 5.5 Rules engine

Five typed rules, all toggleable, all advisory:

```ts
type DraftRule =
  | { type: "minimum-position-by-round"; position: "WR"; count: 2; round: 4 }
  | { type: "avoid-position-until-round"; position: "TE"; round: 9 }
  | { type: "max-starters-per-bye"; count: 2 }
  | { type: "maximum-reach"; picks: 12 }
  | { type: "no-backup-qb" }
```

Rules guide, never block. Every rule shows live status in Plan ("unmet — 1 of
2 WR, 3 picks to fix"). Client-side for v1; a server-side `DraftRule` type only
becomes necessary if rules must sync across devices.

### 5.6 Slot rules of thumb

Per draft slot, a one-sentence structural rule (wait length, pairing strategy,
tier-break timing) plus a league-scoped modifier. PPR reads reception volume;
Tacos reads the rushing bonuses and the WR yardage haircut. Static copy — keep
it in a data file, not in components.

### 5.7 Dashboards

Per team `k`: assign that team's picks to `RosterConfig` slots the same way,
sum starter projections, sum `adp − pick` for value banked. Rank by projected
starters. Be explicit in the UI that other teams' rosters assume optimal
slotting — you observe their picks, not their intent.

---

## 6. Multi-league switching

One tap, from any screen. On switch:

1. `GetBoard(new_scope)` — projections, VOR and tiers re-derive under the new
   scoring.
2. Roster re-slots against the new `RosterConfig` (Tacos has IDP, Fratasy does
   not — a player can be starting in one and benched in the other).
3. Rules re-evaluate; bye tallies re-count against the new starter set.
4. Confirm the switch happened with a real number: "Board re-derived under
   Tacos scoring — 6 of the top 25 moved 8+ spots."

Prefetch the other league's board at setup so the switch is instant. Both
leagues are 12-team, ~85 rows; the payload is small.

---

## 7. Design system compliance

Nocturne is binding. From its readme:

- Link `styles.css`; take every color, font, space, radius and shadow from
  `var(--*)`. No hardcoded hexes.
- Dark ground `#161826`, single blurple accent `#9184d9`. Accent as line and
  glow, never a flood. Primary buttons are **outlined**, not filled.
- Inter at weight 500 for headings; hierarchy is size and space, not weight.
- Density 0.70× spacing scale — dense on purpose.
- Phosphor icons.
- `:focus-visible` is a 2px accent ring. Never the browser default.

The mock adds two things Nocturne does not cover, and they must be preserved as
a documented extension rather than reinvented per component:

- **Semantic tones** (good / warn / bad) for fit lines, timer states and
  value/reach tags, expressed in OKLCH at two lightness levels (one per theme).
- **Light theme**: a token remap only — ramps inverted, surfaces to white,
  semantic tones re-derived darker. Same geometry, same accent. Ship both;
  daytime drafts on a phone in sunlight need it.

Position badges use a low-chroma hue per position for scanning. Keep chroma
low — this is a wayfinding aid, not decoration.

---

## 8. iOS / Safari requirements

Non-negotiable, all present in the mock:

- `<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">`
- `100dvh`, never `100vh` — Safari's collapsing toolbar otherwise pushes the
  bottom nav off-screen.
- `env(safe-area-inset-top)` on the header, `env(safe-area-inset-bottom)` on
  the bottom nav, footers and sheets.
- **Every text input at 16px minimum.** Below that, iOS zooms on focus and does
  not zoom back. This will bite on the search field first.
- `touch-action: manipulation` (kills the 300ms double-tap delay) and
  `-webkit-tap-highlight-color: transparent` (kills the grey flash on every row).
- `overscroll-behavior: none` on the document, `contain` on each scroller.
- Touch targets ≥44px on anything used under time pressure: Draft buttons,
  filter chips, nav, sheet close.
- Add-to-home-screen metas so it runs chromeless.

Test on a real device over Tailscale, not in a desktop emulator. The clock, the
thumb reach and the keyboard behaviour are the whole point and none of them
reproduce in a resized browser window.

---

## 9. Delivery phases

**Phase 1 — read-only board (no backend work).**
Connect client, generated types, setup steps 1–3, Draft screen with search,
filters, sort, player sheet. Board renders from real `GetBoard` data. Picks
tracked in local state only. Ships without touching the server.
*Done when:* you can run a real draft off the phone with local pick tracking.

**Phase 2 — derived layer.**
Roster slotting, needs, bye tracking, fit lines, recommendation ordering, rules
engine, Plan, Team, Compare, Emergency. Still no backend work.
*Done when:* the recommendation ordering is defensible against a real draft
and the fit lines are right more often than not.

**Phase 3 — DraftService.**
Proto, connect-go handlers, `Draft` aggregate wired end to end, auth
interceptor, idempotent `RecordPick`, undo/amend, offline queue with
reconciliation, IndexedDB persistence.
*Done when:* killing the app mid-draft and reopening it loses nothing.

**Phase 4 — dashboards + multi-device.**
Draft pulse, leaderboard, personal performance, `WatchDraft` streaming.

**Phase 5 — AgentService.**
Tool surface, streaming answers, citations, confirmation-gated writes. The four
canned intents keep working offline throughout.

Blocking upstream: **#58** gates Phase 2 being *correct* for Tacos (it will run,
but the numbers are PPR-shaped until it lands). #59/#60 refine. #61 adds a
column to the player sheet.

---

## 10. Testing

- **Golden-file the derived layer.** Fixture: a board snapshot + a pick list →
  expected slots, needs, bye counts, fit lines, top-10 recommendation order.
  Every weight change re-baselines the golden file deliberately.
- **Snake math**, both parities, every slot 1..12, rounds 1..16. This is the
  single highest-value unit test in the project — a parity error attributes
  picks to the wrong team and poisons every dashboard downstream.
- **Idempotency**: same `client_pick_id` twice → one pick.
- **Offline**: airplane mode, record five picks, reconnect, verify order and no
  duplicates.
- **League switch**: same pick list under both scopes; assert roster slotting
  differs where IDP is involved, and that no state leaks between scopes.
- **iOS device pass**: input focus does not zoom, bottom nav clears the home
  indicator, header clears the status bar, no rubber-band behind the app.

---

## 11. Explicit non-goals for v1

Per ADR-006, and worth restating because they are the obvious next asks:

- No canonical NFL stats, no game-by-game truth.
- No pigskin projection model, and therefore **no confidence scores** — a
  confidence number implies a view the system does not have.
- No trade evaluator, start/sit, or waiver recommender.
- No in-season anything. This is a draft-day surface; season management is a
  separate design pass.
- No auction drafts in v1 (the proto leaves room; the UI does not).
