# Fratasy 2026 — Draft Board Column Guide

Column-by-column reference for the printed `board.csv`. Print alongside the [cheatsheet](./cheatsheet.md); consult when a column reads ambiguously at the draft table.

Columns are grouped by role: identity, availability, ranking, market, valuation, tier-awareness, team-context, scout narrative.

---

## Identity

### `full_name`, `position`, `nfl_team`

Self-explanatory. `position` is one of `QB`, `RB`, `WR`, `TE`, `K`, `DEF`. `nfl_team` is the standard abbreviation (`ATL`, `KC`, `SF`). Blank `nfl_team` = free agent, treat as risk.

---

## Availability

### `bye_week`

The NFL week the player's team rests. Cross-reference against your bye tally on the cheatsheet — you want ≤ 2 starters per bye. `0` or blank = data-missing; verify manually before locking a pick.

### `injury_status`

One of `healthy`, `questionable`, `doubtful`, `out`, `IR`. Anything past `healthy` at draft time = discount required. Deep-round `out`/`IR` can be justified as bench stashes with keeper upside; starters must be `healthy` or `questionable`.

---

## Ranking

### `rank_ecr` *(non-obvious — read carefully)*

**Expert Consensus Ranking**, published by FantasyPros. Lower = better (rank 1 = best available). **This is the trickiest column on the sheet.**

**The quirk**: FantasyPros publishes `rank_ecr` on **different scales per position**:

- **QB, K, DEF** — siloed per-position ranks. QB1 = `rank_ecr 1`; the next QB is `rank_ecr 2`. Josh Allen and the Houston Texans D/ST both show `rank_ecr 1` because they top their own lists.
- **RB, WR, TE** — a *flex-composite* rank across skill positions. Because RB/WR/TE compete for flex slots, FantasyPros ranks them against each other. Bijan Robinson shows `rank_ecr 12` even though she's RB2 — the 11 players ahead of her include Ja'Marr Chase, Jahmyr Gibbs, and other elite WR/RBs mixed into one list.

**How to read it**:

- **Compare within position category** (RB vs RB, QB vs QB) — the numbers are meaningful.
- **Compare skill players against each other** (RB vs WR vs TE) — the flex-composite rank is honest for cross-flex decisions.
- **Do NOT compare QB rank_ecr to RB rank_ecr** — different scales. Use `adp` for cross-position ordering.

### `position_rank`

The 1-indexed rank within the player's position group. `position_rank 1` for a QB = QB1; for a WR = WR1.

**Useful for**:
- Quick "where does this player fit at their position?" reads (RB18 = "high-end RB2 / low-end flex")
- Cross-referencing against replacement rank thresholds (see `vor` below)

For QB/K/DEF, `position_rank == rank_ecr` (siloed lists). For RB/WR/TE they diverge.

---

## Market

### `adp`

**Average Draft Position** across recent public drafts. Cross-positional and coherent — Gibbs `adp 1.25` means he goes 1st overall on average; Josh Allen `adp 25` means he typically goes in round 3.

**How to use**:
- Sort the overall board by `adp` to see the true draft order the market expects.
- If your pick is `1.08`, players with `adp ≤ 10` are likely gone by your turn; players with `adp ≥ 20` should still be there.
- `adp = 0` = undrafted (deep bench / camp watch). Not printed on the main board — filtered out.

### `adp_delta` *(non-obvious — the value/reach column)*

Formula: `adp - rank_ecr`. Positive = **value pick** (market lets them slide past their consensus rank). Negative = **reach** (market drafts them earlier than the rank list suggests).

**Interpret**:

| adp_delta | Meaning | At-the-table read |
|---|---|---|
| `> +10` | Market sleeping on them by 10+ spots | Take — you're getting a Round-3 talent in Round 5 |
| `+3 to +10` | Modest value | Fair pickup if position of need |
| `-3 to +3` | Aligned with market | Standard evaluation |
| `-10 to -3` | Small reach | Justify with tier-scarcity or scout tag |
| `< -10` | Big reach | Skip unless a scarcity-mandated pick |

**Critical gotcha for RB/WR/TE**: because `rank_ecr` is flex-composite (see above), elite skill players will show **negative** `adp_delta` even though they're clearly first-round picks. Bijan (`adp 1.75, rank_ecr 12`) has `adp_delta -10.25` — she looks like a reach on paper because the flex-composite list has 11 players "above" her, but she's obviously not overdrafted at 1.75.

**Fix**: use `adp_delta` for comparison **within** a position (Bijan vs another RB), not across positions. For cross-position value calls, use `vor` instead.

---

## Valuation

### `numeric_tier`

FantasyPros k-means cluster within a position. Lower = better tier (tier 1 = elite; tier 5+ = replacement/streaming). Tiers group players of *similar projected value*, not consecutive rank — RB1 and RB4 can both be tier 1 if the model sees no meaningful gap.

**How to use**:
- **Tier cliff detection at a glance**: if the last player in a tier is on the board and no one behind them shares the tier, act. Waiting = you get the next tier down.
- Cross-check with `tier_break` (the drop-size column) for confirmation.
- Don't over-anchor: numeric_tier is one model's opinion. When it disagrees with `projected_points` gaps, trust the points gap.

### `projected_points`

**Full-season fantasy points** projected under the queried scoring format (PPR for Fratasy). Higher = better. This is the raw input for value calculations.

Anchor values to memorize:
- Elite RB / WR: **300+**
- Solid RB1 / WR1: **250–300**
- Startable flex: **180–250**
- Streaming / bench: **< 180**
- Elite QB: **340+** (only Allen / Lamar / Daniels tier)
- Startable TE: **150+** (only ~5 players clear this)

### `vor` *(non-obvious — the true value column)*

**Value Over Replacement**. Projected points **above the replacement-level starter** at that position, for a 12-team Fratasy league.

Formula: `vor = projected_points - replacement_projection(position)`.

Replacement thresholds (from `FratasyRoster`):

| Position | Replacement rank | Rationale |
|---|---|---|
| QB | QB12 | 12 teams × 1 QB starter |
| RB | RB30 | 24 starters + flex share |
| WR | WR30 | 24 starters + flex share |
| TE | TE15 | 12 starters + flex share |
| K | K12 | 12 starters |
| DEF | DEF12 | 12 starters |

Replacement projection is *smoothed* — mean of ranks (N-2)..(N+1) rather than the single Nth player — so a single noisy projection doesn't distort every VOR in the position.

**How to interpret**:
- `vor 100+` = league-winner tier
- `vor 50–100` = solid starter with clear edge over waiver-wire
- `vor 20–50` = startable, small edge
- `vor 0–20` = replacement-level; streaming candidate
- `vor < 0` = worse than the guy you can pick up for free — bench stash only

**When to use VOR** (the cross-position tiebreaker):

1. **Two players similar in overall value, different positions** — take the higher VOR. It measures "points above what I'd get streaming this slot," which is the actual draft value.
2. **Late-round positional decisions** — a `vor 30` RB is more valuable than a `vor 15` WR even if the WR has higher projected points, because RB replacement is scarcer.
3. **Justifying a "reach"** — if `adp_delta` says reach but `vor` is 20+ points above the next player at the position, the reach is defensible.

**When VOR misleads**:
- Elite QBs like Josh Allen show massive VOR (`vor 100+`) but you only start ONE QB. Don't take two QBs early just because VOR says so.
- K/DEF VOR is real but the position is streamable — a `vor 20` kicker is not worth a round-8 pick.

---

## Tier-awareness

### `tier_break`

Boolean (`true` / `false`). Flags the **last player at the top of a positional tier before a drop of ≥ 20 projected points** to the next player at that position.

Populated automatically at query time by `AnnotatePositionalTierBreaks` — sorts each position by projected points descending, walks the deltas, marks any player whose *next* delta exceeds the threshold.

**How to use**:
- **Cliff pick signal**: if `tier_break = true` and this player is at a position of need, take them THIS pick. Waiting = you fall an entire tier.
- Great tiebreaker between two similarly-valued players — the one at a tier break wins because scarcity is about to bite.
- Only flags the LAST player before a drop; the player just below them will not be flagged (they're the top of the next tier).

### `tier_break_pts`

The magnitude of the drop that triggered `tier_break = true`. Zero when `tier_break = false`.

**Interpret**:
- **20–40 pts** — modest drop; act if position of need but don't panic
- **40–80 pts** — meaningful cliff; strong signal to take now
- **80+ pts** — massive drop; taking the next player at this position means losing a full round's worth of production

Read together with `vor` — a `tier_break_pts 60` player usually has a much better `vor` than the tier below.

---

## Team-context

Three columns describing the fantasy environment the player is inside. Populated at CSV export time from the ChatGPT division scouts under `data/chatgpt/2026/`. **Same three values on every row for a given `nfl_team`** — a team-level attribute, not a per-player one.

### Encoding — signed centered

All three columns use the same numeric scale:

| Cell value | Scout grade | Read as |
|---:|---|---|
| **+2** | Elite | Strong advantage for this team's own offensive players |
| **+1** | Above Average | Modest advantage |
| **0** | Average | Neutral / replacement-level environment |
| **-1** | Below Average | Mild drag |
| **-2** | Weak | Significant drag |
| *(blank)* | (not populated) | Scout hasn't graded this team yet |

The scale is **signed** and **centered on 0** so composite reads become meaningful — you can eyeball a team's rows and add the three numbers to get a net context score (range -6 to +6). A team with `team_ol=+2, team_defense=+1, team_env=+2` = +5 net context (elite fantasy environment). Blank cells mean "no scout data" — treat as unknown, not zero.

### `team_ol` — offensive line grade

Quality of the team's blocking unit. Signal effect:
- **Strongest for RBs and TEs** — a great OL turns any capable back into a fantasy asset (rushing lanes, pass-pro to hold blocks).
- **Moderate for QBs** — protects passing efficiency; sacks and pressures suppress ceiling.
- **Muted for WRs** — matters at the margin (time in pocket = deeper routes) but target volume dominates.

**Use it as**: a tiebreaker in favor of RBs on `team_ol ≥ +1` teams; a red flag against RBs on `team_ol ≤ -1` teams.

### `team_defense` — team's defensive strength

Not the D/ST fantasy score — the actual defensive quality. Signal effect (counter-intuitive at first):
- **Strong defense (+1, +2)** = fantasy-friendly **game scripts** for the team's own offense. Leads → more rushing volume → better RB usage. This is a POSITIVE signal for the team's RBs, QBs, and WRs.
- **Weak defense (-1, -2)** = pass-heavy scripts (teams down big throw more). Boosts WR target volume; hurts RB efficiency. Slight positive for WRs, negative for RBs.
- **Direct read for D/ST**: a `team_defense=+2` defense IS a high-value fantasy D/ST.

### `team_env` — team fantasy environment grade

Composite of scheme quality, coaching, red-zone efficiency, and overall offensive point-production expectation. The most general "is this team going to score?" signal.

- **+2 environments** produce fantasy stars regardless of individual talent — everyone gets fed (2024 Lions, 2023 49ers).
- **-2 environments** suppress everyone (2024 Panthers).
- **Strongest correlation with TE and low-target WR value** — good environment = mid-tier players actually score usable weeks; bad environment = only the alpha WR/RB matters.

---

## Scout narrative

### `scout_tag`

**Auto-populated at CSV export time from the ChatGPT scout data at `data/chatgpt/2026/normalized/player-tags.json`.** Blank when the player isn't named in any scout — typically deep bench and camp bodies.

Tag vocabulary (one per player):

| Tag | Meaning |
|---|---|
| `Breakout` | Ascending profile — new role, new QB, new scheme, positive camp reports |
| `Solid` | Baseline expectation is dependable; no red flags |
| `Concern` | Injury, coaching change, depth chart threat, or usage risk |
| `Avoid` | Bust profile — inflated ADP, historical decline, situation collapse |

**How to use at the draft table**:
- Tiebreaker after `vor` and `tier_break` — take `Breakout` over `Solid`; skip `Avoid` unless scarcity forces the hand.
- Before the draft, scan the CSV for every `Avoid` at your intended draft slot — cross them out with a red pen so you never accidentally take one under pressure.
- Blank tag doesn't mean bad — it means uncatalogued. Flip to [scouts.md](./scouts.md) for the fuller per-player narrative (verdict + prose commentary) that doesn't fit the CSV cell.

---

## Cross-column decision recipes

### "Is this a good value pick?"

1. Read `adp_delta` — positive is good.
2. Cross-check with `vor` — high VOR confirms the value is real, not a rank artifact.
3. Check `tier_break` — value + tier break = strong take.
4. Sum team-context: `team_ol + team_defense + team_env` ≥ +2 = strong context bonus; ≤ -2 = context drag on the pick.

### "Should I pivot positions?"

1. Compare `vor` across the top available players at each position.
2. Check `tier_break` at your current-target position — if the next player is far below tier, act now.
3. Sanity-check `position_rank` — "am I chasing a WR3 when I still need my RB2?"
4. Position-specific team-context weighting: for an RB, weight `team_ol` and `team_defense` heavily; for a WR, weight `team_env`; for a TE, all three matter.

### "Am I over-drafting this position?"

1. `adp_delta < -10` = the market disagrees strongly. Confirm before taking.
2. `vor` at low double digits + `tier_break = false` = you can wait; take the other position.
3. Look at `numeric_tier` behind this pick — if tier N+1 has 5+ players remaining, waiting is safe.

### "Is this the last of a tier?"

1. `tier_break = true` — yes.
2. If false but `tier_break_pts` on nearby same-position rows is high, tier ends soon.
3. Count position_ranks in the current tier via `numeric_tier` — 1–2 left = act.

### "Late-round: stash vs. streamer?"

1. `vor < 20` = streaming territory; don't overinvest.
2. `scout_tag = Breakout` + young + ambiguous depth chart = stash worth the roster spot.
3. Injured starter (RB1 handcuff) trumps generic upside — `scout_tag = Solid` on a direct handcuff beats `Breakout` on a distant flier.
