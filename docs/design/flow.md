# pigskin flow — draft-day event storm

Text-form event storm for the draft-day surface, authored before Phase 1
of the frontend plan executes so coupling decisions are settled with
evidence rather than assumed silently.

Companion to [`ontology.md`](./ontology.md). Where the ontology names
what things *are*, this document names how they *flow* — actors,
commands, events, policies, sagas, and the seams between bounded
contexts.

Loose adoption of the Mentaurolabs `flow.json` + `storm.json` dialect
(see `service-tau/docs/design/README.md`, `service-nimbus/docs/conventions/flow-discipline.md`).
Text-form for now; structured JSON deferred until Phase 3 aggregates
land and the shape has held.

**Dialect:** ddd-event-storming — each flow row reads left-to-right as
`Actor/Policy → Command → Aggregate → Event → terminus`. Cross-context
coupling uses `Reference` stubs pointing to the destination's entry
node; no edges cross bounded contexts.

---

## Bounded contexts

Three contexts, matching the ontology's split (see ADR-002):

```
┌─────────────────────┐   ┌─────────────────────┐   ┌─────────────────────┐
│  Ingestion          │   │  Board              │   │  Draft              │
│  (upstream mirror)  │──▶│  (analytics)        │◀──│  (write surface)    │
│                     │   │                     │   │                     │
│  Readers only per   │   │  Read-only per      │   │  v0.1.0 — Phase 3+  │
│  ADR-013.           │   │  ADR-006.           │   │  agent lives here.  │
└─────────────────────┘   └─────────────────────┘   └─────────────────────┘
       Phase 0                 Phase 0/1                Phase 3-5
```

**Ingestion** owns "how we know" — Yahoo, FantasyPros wire clients,
canonical Player/League writes. **Board** owns "what we can decide from"
— annotated rows, VOR, tier cliffs, league-scoped projections.
**Draft** owns "what the user did about it" — picks, roster, queue,
rules, agent orchestration. Agent lives inside Draft as a service (no
persistent aggregate of its own), not a fourth context — see Q3.

---

## Ingestion context

Mirror-only, per ADR-006. Aggregates named in
[`ontology.md`](./ontology.md); this section names their *flow*.

| Actor | Command | Aggregate | Event | Terminus |
|---|---|---|---|---|
| Operator | `POST /admin/sync/leagues` | `League` (Yahoo Reader) | `LeagueSynced` | (canonical League row) |
| Operator | `POST /admin/sync` (players/projections) | `Player`, `ProjectedPlayerWeek` (FantasyPros Reader) | `PlayersSynced`, `ProjectionsSynced` | (canonical rows) |
| Scheduler *(Phase 5+)* | `SyncLeaguesTick` | Process Manager: `SyncScheduler` | `SyncScheduled` | fires Operator commands above |

- **External systems:** Yahoo Fantasy API, FantasyPros API. Both are
  gray External System nodes; a Policy per source translates wire
  shape → canonical.
- **Policies:** rate-limit backoff (deferred, tracked in #71),
  retry-with-jitter on 5xx, source-key idempotency (per ADR-005 for
  Player identity).
- **Sagas:** none. Sync is per-command, no multi-step orchestration.
- **Read-model output:** feeds Board context via canonical
  Player/League/PlayerWeekView rows (Reference into Board).

---

## Board context

Read-only per ADR-006. Analytics primitives only.

| Actor | Command | Aggregate | Event | Terminus |
|---|---|---|---|---|
| Frontend loader | `BuildBoard(scope, format, positions, max_rank, sort)` | `Board` (annotated view) | *(none — read-side)* | `BoardMeta` + `BoardRow[]` |
| Frontend loader | `GetLeague(id)` | `LeagueDetail` | *(none)* | `LeagueDetail` + `LeagueSettings` |

- **Aggregates:** `Player`, `League`, `PlayerWeekView`,
  `ProjectedPlayerWeek`, `Board` (composed at build time, not
  persisted).
- **Value objects:** `Grade` (enum: Elite | Above Average | Average |
  Below Average | Weak), `AnnotatedView` (biz layer per-row
  decoration).
- **Commands:** all read. `BuildBoard` is the composed path per ADR-006
  §2; league-scoped vs upstream-neutral projection compute is the
  ADR-006 payoff.
- **Policies:** league-scoped compute (ADR-014) vs upstream neutral;
  the `projected_points_source` field marks which branch fired
  (`computed` = exact, `estimated` = at least one bonus was
  approximated).
- **Reference in:** from Draft (agent tool `board.rows`, player-detail
  lookup, `RecordPick` may want post-mutation Board recompute).
- **Reference out:** consumes canonical Player/League from Ingestion.

---

## Draft context *(Phase 3+ — this is the storm's payload)*

The write surface. Not implemented in v0.1.0; the mock's
`IMPLEMENTATION-PLAN.md` is the domain source of record until Phase 3
lands.

### Aggregates

- **`Draft`** (aggregate root, identity `id`). Fields: `LeagueID`,
  `Type` (see Q1), `DraftPosition`, `SnakeDirection`, `SecondsPerPick`
  (0 = untimed), `Picks[]`. Snapshot-on-mutation for undo/amend, not
  event-sourced.
- **`Pick`** (entity within Draft). Fields: `Pick` (1-indexed overall),
  `Slot` (server-derived — never trusted from client), `PlayerID`,
  `RecordedAt`, `ClientPickID` (client-generated ULID for
  idempotency).

### Value objects

- `DraftConfig` — configuration snapshot at CreateDraft time
- `RosterSlotAssignment` — derived, not persisted (see Q6)
- `DraftRule` — 5 typed shapes (min-position-by-round,
  avoid-position-until-round, max-starters-per-bye, maximum-reach,
  no-backup-qb)
- `FitLine` — semantic tone (good/warn/bad/dim) + prose (see mock §5.3)

### Flow rows

| Actor | Command | Aggregate | Event | Terminus |
|---|---|---|---|---|
| User | `CreateDraft(config)` | `Draft` | `DraftCreated` | `draft_id` |
| User | `RecordPick(pick, player_id, client_pick_id)` | `Draft` | `PickRecorded` | Pick appended; slot derived |
| User | `UndoPick(pick)` | `Draft` | `PickUndone` | last pick removed (only) |
| User | `AmendPick(pick, player_id)` | `Draft` | `PickAmended` | pick replaced in-place |
| User | `ResetDraft` | `Draft` | `DraftReset` | picks cleared, config preserved |
| User | `UpdateDraftConfig(patch)` | `Draft` | `ConfigChanged` | config updated |
| Multi-device *(Phase 4)* | `WatchDraft(draft_id)` | *(subscribes to `DraftEvent` stream)* | *(receives above events)* | live sync across laptop + phone |

### Policies (server-owned)

- **Snake-parity slot derivation** — `slot` is computed
  server-side per `round = ceil(pick / n); i = pick − (round−1)·n;
  slot = odd(round) ? i : n+1−i`. Never trust `slot` from the
  client. Mock §2.2 flags this as "the single highest-value unit
  test — a parity error attributes picks to the wrong team and
  poisons every dashboard downstream."
- **RecordPick idempotency** on `client_pick_id`. Retries on flaky
  Tailscale must not double-record.
- **RecordPick validation** — rejects `player_id` already picked
  (`AlreadyExists`), rejects `pick != current_pick` unless
  `allow_backfill=true` (`FailedPrecondition`).
- **UndoPick constraint** — only removes the highest pick number
  (`FailedPrecondition` otherwise). Anything deeper is `AmendPick`.
- **Rules engine** — 5 typed rules, advisory only (guide, never
  block). Client-side for v1 (see Q7).
- **Fit-line derivation** — 9-branch priority ladder (mock §5.3).
  Client-side; pure function of Board row + roster + rules.
- **Recommendation scoring** — weighted composite (mock §5.4).
  Client-side; expose weights behind a dev flag for tuning.

### Sagas

- **`WatchDraft` stream** (Phase 4) — server-stream `DraftEvent` for
  multi-device (laptop + phone watching same draft). Client applies
  events it did not originate. Not for platform draft-room sync —
  that path is deferred.
- **Platform draft-room sync** (deferred, ADR-013 pattern) — if
  ever built, lands as an upstream Reader per ADR-013 producing the
  same `RecordPick` calls. Client does not change.

### Services (no persistent aggregate)

- **`AgentService`** (Phase 5+) — LLM tool surface. Streaming answers
  over a tool set that mirrors existing commands + read models:
  `board.rows(scope, positions?, limit?)`, `roster.state(draft_id)`,
  `draft.state(draft_id)`, `rules.evaluate(draft_id, player_id)`,
  `draft.record_pick(...)` **(confirmation-gated, never
  auto-executed)**. Answers cite the field they rest on (mock §2.5).
  ADR-006 non-negotiables apply: no invented projections, no
  confidence scores, must degrade to canned intents offline.

### External systems

None for v0.1.0. Draft-room sync is not implemented (mock §2.4 says
"be honest about it in the UI — the clock is manual for that reason").

### Reference stubs out

- To Board: `board.rows` for agent tool + player-detail popover
- To Board: post-`RecordPick` may want Board recompute (weak coupling
  — Board caches by scope, invalidation policy TBD)

---

## Cross-context integration

```
Ingestion ──canonical Player/League──▶ Board
                                         ▲
                                         │
                                         └─Reference──── Draft (Phase 3+)
                                                          │
                                              WatchDraft stream (Phase 4)
                                                          │
                                                    (client subscribers)
```

- **Ingestion → Board:** unchanged from Phase 0. Ingestion writes
  canonical rows; Board reads at composition time. No events flow
  between them (Board is not event-driven; it re-derives per request).
- **Board → Draft:** Draft reads Board via Reference stubs
  (agent tool, player-detail sheet). Board does not know Draft exists.
- **Draft → Board:** post-mutation invalidation is a *weak* coupling —
  Draft could publish `PickRecorded` and Board could subscribe to
  invalidate its scope cache, but for v0.1.0 the Board is stateless
  per-request and Draft-side mutations don't need to notify. Revisit
  if Board grows a cache.
- **No edges cross tabs** in flow.md's visual model — cross-context
  arrows always go through References.

---

## Open questions + recommended answers

Each Q surfaces a coupling decision that would otherwise be assumed
silently in Phases 1-5. Recommended answers here become ADRs when
Phase 3 (or Phase 1 for Q4) commits to them.

### Q1: Is `MockDraft` a separate aggregate, or a `Draft` variant?

**Recommendation: single `Draft` aggregate with `Type: MOCK | LIVE`
discriminator.**

Same shape (`Picks[]`, `DraftConfig`), same math (snake parity, roster
slotting, rules engine, fit-line, recommendation), same persistence
tier. The mock plan's naming ("MockDraft") is a UX label, not a domain
distinction. Splitting would duplicate every rule and every math
function.

Impact: Phase 3 backend files at `internal/domain/draft/` (single
aggregate directory), one postgres table `drafts` with `type` column,
one Connect handler serving both mock rehearsal and live-draft.

### Q2: Should `DraftEvent` be first-class in Phase 3?

**Recommendation: yes for the stream, no for event-sourcing.**

Persist `Picks[]` as aggregate state (snapshot-on-mutation, mock
§2.2). Emit `DraftEvent` on each mutation for `WatchDraft` subscribers
(Phase 4's live sync). Event sourcing (rebuild-from-events, replay) is
overkill for a draft that lives 90 minutes and has ≤200 picks total.

Impact: Phase 3 emits events but does not persist them beyond a
ring-buffer for late subscribers. Phase 4's `WatchDraft` subscribes to
the live stream; historical replay is out of scope.

### Q3: Is `AgentService` its own bounded context?

**Recommendation: no — service inside Draft.**

Stateless orchestration over existing read models (Board, Draft state)
+ write commands (`RecordPick` — confirmation-gated). No persistent
aggregate of its own. Reference stubs to Board suffice; no
anti-corruption layer needed. If AgentService ever grows conversation
persistence (chat history across sessions), promote to its own context
then.

Impact: Phase 5+ code lands at `internal/biz/agent.go`, not
`internal/domain/agent/`.

### Q4: Where does board-polish state live (position filters, max-rank cap, undrafted toggle)?

**Recommendation: URL query string as source of truth.**

TanStack Router's search-params support typed schemas per route.
Every filter is a URL param. Enables deep-linking, browser
back/forward, shareable views ("here's the tacos board sorted by VOR
for RBs only"), and eliminates a client-side state store for read
surfaces. No Zustand, no context — the URL is the state.

Impact: Phase 1 extraction candidate → `.claude/rules/web/tanstack/state.md`
("URL-state-first for read surfaces; client stores only for write-side
draft data") and `routes.md` ("loader consumes typed search params").

**Also answers "why 77 rows?"** — the biz-layer `MaxRankECR` default
becomes a UI-controlled slider bound to a URL param. Mystery becomes a
control.

### Q5: Auth story for Phase 3 write surface?

**Recommendation: bearer token from file, injected via Connect
interceptor, scoped single-user for v0.1.0.**

Mock §2.2: "bearer token issued out of band, carried by a Connect
interceptor, scoped to one user. Do not ship DraftService
unauthenticated on a tailnet and call it done." For draft-day 2026,
a static bearer at `secrets/pigskin-draft-token`, injected client-side
via TanStack Router `beforeLoad`, verified server-side by a
`go-auth` interceptor. Not full OAuth — deliberately.

Impact: Phase 3 adds `internal/api/interceptor/bearer.go`, single
allowed token from operator config. Real identity story (multi-user,
proper OIDC) deferred to post-v0.1.0.

### Q6: Roster slot assignment — server or client?

**Recommendation: client-derived from `Picks[]` + `RosterConfig` for
v1.**

Per mock §2.3: pure function, already written as `derive()` in the
mock. No new aggregate. Server-side `RosterSlot` aggregate only if
two clients simultaneously need to agree on ambiguous FLEX
assignment — not v0.1.0.

Impact: Phase 3 backend does NOT introduce a `RosterSlot` aggregate.
Frontend `src/lib/roster.ts` ports the mock's `derive()`.

### Q7: Draft queue — client-only or server-persisted?

**Recommendation: client-only, persisted to IndexedDB for v1.**

Per mock §2.3. Queue carries intent (`target_slot`, `draft_when`) that
matters only to one user at one device. Promote to
`DraftService.UpdateQueue` only if cross-device queue sync becomes
real (Phase 4+ if the phone-during-draft flow demands it).

Impact: Phase 3 API does NOT include queue methods. Frontend `queue`
lives in TanStack Query with IndexedDB persistence.

---

## Downstream phase impact summary

| Phase | Decisions unblocked |
|---|---|
| Phase 1 (board polish) | Q4 → URL-state-first filtering; `.claude/rules/web/tanstack/state.md` + `routes.md` grounded |
| Phase 2 (admin console) | Q4 pattern reuse (URL-state) for sync-history filters |
| Phase 3 (Draft backend + UI) | Q1 → single Draft aggregate; Q2 → event stream Phase 3; Q3 → agent lives in biz; Q5 → bearer interceptor; Q6 → no RosterSlot; Q7 → no queue methods |
| Phase 4 (live-draft PWA) | Q2 → WatchDraft subscribes to existing stream; Q3 → agent already exists |
| Phase 5 (compose deploy) | Q5 → bearer secret propagates via env |

---

## References

- Ontology (what things are): [`ontology.md`](./ontology.md)
- Mock (behavior spec): [`../../web/mock/IMPLEMENTATION-PLAN.md`](../../web/mock/IMPLEMENTATION-PLAN.md)
- Frontend plan: `.claude/memory/plans/frontend-e2e-tanstack.md` (local, gitignored)
- Sibling convention: `mentaurolabs/service-tau/docs/design/{flow,storm}.json`
- Sibling disciplines: `mentaurolabs/service-nimbus/docs/conventions/{storm,flow}-discipline.md`

### Grounding ADRs

- **ADR-002** — bounded-context split (source integration vs planning)
- **ADR-005** — Player identity (source-key idempotency)
- **ADR-006** — mirror-only scope + neutral upstream projections
- **ADR-013** — upstream vs Reader split
- **ADR-014** — scoring config as upstream

---

## Graduation to Tier B (structured JSON)

Convert to `docs/design/flow.json` + `storm.json` when *both*:

1. Phase 3 has landed and the Draft aggregate shape has held for at
   least one polish PR without revision
2. A downstream consumer materializes that benefits from structured
   consumption (codegen, storm renderer, agent-tool derivation à la
   `service-tau`)

Until then, this markdown is the authoritative flow document.
