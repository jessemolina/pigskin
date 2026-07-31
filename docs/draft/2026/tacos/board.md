# Tacos 2026 — Draft Board Reading Guide

The Tacos & Cerveza league's board carries two ranking signals side-by-side. Understanding the difference between them is the whole point of scoping the board to `?scope=tacos`.

Fetch with:

```bash
curl -sSL 'http://localhost:8080/admin/board.csv?scope=tacos' -o tacos-board.csv
```

Or over the JSON API:

```bash
buf curl 'http://localhost:8081/pigskin.v1.BoardsService/GetBoard' \
    --schema api/pigskin/v1/pigskin.proto \
    -d '{"scope": "tacos"}'
```

---

## Two-signal reading — `adp` vs `league_rank`

FantasyPros does not publish a Tacos-shaped ADP — the market only tracks PPR / half-PPR / standard drafts. The board therefore carries two independently-derived signals:

| Column       | What it reflects                                                       | Where it comes from                           |
|--------------|------------------------------------------------------------------------|-----------------------------------------------|
| `adp`        | What the market actually does — average draft position in PPR drafts.  | FantasyPros ADP endpoint (`type=ADP`).        |
| `league_rank`| pigskin's valuation under Tacos scoring rules — 1-indexed by VOR desc. | `biz.BuildBoard` when `LeagueScoping != nil`. |

**Read the delta as opportunity.**

- **`league_rank` << `adp`** — Tacos loves this player more than the market. They will slide past their Tacos value; grab them earlier than the market suggests. Common shapes:
  - Dual-threat QBs (Josh Allen, Lamar, Daniels) — Tacos' 6-pt pass TDs and rush uplift make them dramatically more valuable than PPR grades them.
  - Workload RBs (Bijan, Gibbs, Henry, Cook) — Tacos' 1/8 rush yard (vs PPR's 1/10) tilts value toward heavy rushers.
- **`league_rank` >> `adp`** — Market drafts this player earlier than Tacos values them. Let them slide; take the equivalent Tacos-valued player later. Common shapes:
  - Pure-target WRs (Jefferson, JSN, Chase without rushing) — Tacos' 1/15 rec yard (vs PPR's 1/10) discounts receiving yardage substantially.
- **`league_rank` ≈ `adp`** — Market and Tacos agree. Normal-market pick, no arbitrage.

---

## `league_position_rank`

Same idea, scoped to a single position. Use as your **within-tier tiebreaker at the draft table** — when two RBs both have `league_rank` in your target range, take the one with the lower `league_position_rank`.

Blank `league_rank` / `league_position_rank` cells mean the request had no league scope in play (fratasy / default board). Only `?scope=tacos` (and later `?scope=fratasy` once fratasy's compute path lights up) populate them.

---

## `projected_points_source` — trust signal

Every row scoped to a league carries a `projected_points_source` value:

| Value       | Meaning                                                                              |
|-------------|--------------------------------------------------------------------------------------|
| `computed`  | Exact per-yard/per-TD multiplication. No approximation involved. Trust these fully.  |
| `estimated` | At least one bonus contribution came from approximation (see below). Trust ± ~10%.   |
| _(blank)_   | Request had no league scope — projected_points is the FantasyPros PPR value as-is.   |

Under Tacos rules every skill-position row is `estimated` because Tacos has both yardage brackets and 40-yd explosive-play awards, so the compute path always exercises approximation. Kicker rows stay `computed` (no offensive bonuses fire for K).

---

## What Tacos overrides — and what it doesn't

- **Scoreable universe drives the row set** — under `?scope=tacos`, the board is built from `ProjectedPlayerWeek` (the players FantasyPros publishes projections for) enriched with `PlayerWeekView` market data. Skill-position players who exist in the market rankings but not in FP's projections are **not on the tacos board** — showing them would require falling back to PPR scoring, producing a mixed-scoring board. See `biz.buildLeagueBoard` in `internal/biz/draftprep.go`.
- **Overrides `projected_points`** for skill positions (QB, RB, WR, TE) via `biz.ComputeProjectedFantasyPoints(raw_stats, position, tacos_scoring)`.
- **Does NOT override** kickers or defenses — FantasyPros doesn't publish distance-split FG projections or a single-integer points-allowed value, so those positions stay on FantasyPros' PPR precomputed number. Read K/DEF ranks against the PPR field for now (`projected_points_source` stays blank on K/DEF rows as the signal).
- **Yardage-threshold bonuses** (Tacos' 125+ rush yd, 145+ rec yd, 400+ pass yd game bonuses) are approximated via **position-averaged rate tables** scaled by the player's total category yardage, then interpolated to each bracket threshold via `pkg/analytics.EstimateThresholdCrossings`. FantasyPros publishes only season-total volumes (no per-game distributions), so game counts derive from historical NFL position averages — see `positionYardageApprox` in `internal/biz/scoring.go` with the derivation notes. **Error bound**: ± ~30% on individual players — position averages coarse-grain over above-average vs below-average players in a position; scaling by total yardage partially corrects but doesn't capture per-player variance (backs who cluster near 100 vs backs who break long runs). Volume rushers (Henry, Bijan, Barkley) will show a meaningful rush-bonus contribution (~15–20 pts/season). Empirical calibration from nflverse historical distributions is a v0.2 refinement.
- **40-yard explosive-play bonuses** (Tacos' +1 completion, +3 pass TD, +2 run, +3 rush TD, +1 reception, +3 rec TD at 40+ yards) are approximated via position-averaged expected event counts. **Error bound**: ± ~30% on individual players (position averages coarse-grain over deep-threat WRs vs possession WRs; per-player deep-threat profiles are a v0.2 refinement). Dual-threat QBs (Allen, Lamar, Daniels) and speed WRs (Waddle, Nabers, Shaheed) will show a meaningful explosive-play contribution.

Consequence: `league_rank` for dual-threat QBs and speed WRs is now (roughly) calibrated for Tacos scoring, not the lower bound it was pre-#59/#60. Read `projected_points_source: estimated` as "the arithmetic is honest; the input approximations have documented error bars".

---

## Draft-day usage

Bring the CSV printed. Add a "Tacos take?" column in pen next to each row. At the table:

1. **Read `league_rank` first** — it's the pigskin-authored valuation under your league's rules.
2. **Compare to `adp`** — the delta tells you the market direction. Positive delta (adp > league_rank) = pigskin values them higher than the market → take them a round or two earlier.
3. **Break ties with `league_position_rank`** — within-position ordering under Tacos rules.
4. **Check `projected_points_source`** — for `estimated` rows with a big `adp` vs `league_rank` delta, discount the delta a bit before acting. `computed` rows deserve full trust.
5. **Sanity-check with `adp`** — never reach more than 1 round past a player's ADP unless you have a specific reason (position scarcity, tier cliff). ADP is the market's revealed behavior; league_rank is your valuation. Both matter.

---

## Sanity spot-checks

At draft prep time, verify these against your board:

- **Josh Allen** should have a higher Tacos VOR than in fratasy (6-pt pass TDs + rush yards uplift + 40-yd explosive contribution).
- **Volume WRs (Jefferson, JSN, Chase)** should have LOWER Tacos VOR than in fratasy (receiving yardage discount 1/15 vs 1/10) but with a partial offset from the 145+ yd bracket bonus.
- **Workload RBs (Bijan, Gibbs, Henry, Cook)** should have HIGHER Tacos VOR than in fratasy (rushing yardage uplift 1/8 vs 1/10 + 125+ yd bracket bonus).
- **Speed WRs (Waddle, Nabers, Shaheed)** should have a meaningful Tacos VOR bump vs their PPR value from the 40-yd rec bonus.
- **Kickers and defenses** should be **identical** to fratasy for now (compute path skipped — see caveat above).

If any of these fail, the compute path, scoring config, or approximation constants are off — check `configs/scoring/tacos.yaml`, `internal/biz/scoring.go` (interpolation + explosive-play helpers), and `POST /admin/sync/leagues`.
