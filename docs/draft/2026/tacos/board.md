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

## What Tacos overrides — and what it doesn't

- **Overrides `projected_points`** for skill positions (QB, RB, WR, TE) via `biz.ComputeProjectedFantasyPoints(raw_stats, tacos_scoring)`.
- **Does NOT override** kickers or defenses — FantasyPros doesn't publish distance-split FG projections or a single-integer points-allowed value, so those positions stay on FantasyPros' PPR precomputed number. Read K/DEF ranks against the PPR field for now.
- **Yardage-threshold bonuses** (Tacos' 125+ rush yd and 145+ rec yd game bonuses) are approximated as zero pending issue #59 — the raw projections endpoint doesn't publish the 125/145 buckets, only 100/200. Numeric impact: skill projections are conservative by ~5–15 pts for volume rushers and pure-yardage WRs.
- **40-yard explosive-play bonuses** (Tacos' +1 completion, +3 pass TD, +2 run, +3 rush TD, +1 reception, +3 rec TD at 40+ yards) are approximated as zero pending issue #60 — no upstream signal for 40+ yd event rates.

Consequence: `league_rank` for dual-threat QBs and explosive-play WRs (Waddle, Nabers, Shaheed) is currently a **lower bound** on their Tacos value. When #59 and #60 land, expect these players to move up.

---

## Draft-day usage

Bring the CSV printed. Add a "Tacos take?" column in pen next to each row. At the table:

1. **Read `league_rank` first** — it's the pigskin-authored valuation under your league's rules.
2. **Compare to `adp`** — the delta tells you the market direction. Positive delta (adp > league_rank) = pigskin values them higher than the market → take them a round or two earlier.
3. **Break ties with `league_position_rank`** — within-position ordering under Tacos rules.
4. **Sanity-check with `adp`** — never reach more than 1 round past a player's ADP unless you have a specific reason (position scarcity, tier cliff). ADP is the market's revealed behavior; league_rank is your valuation. Both matter.

---

## Sanity spot-checks

At draft prep time, verify these against your board:

- **Josh Allen** should have a higher Tacos VOR than in fratasy (6-pt pass TDs + rush yards uplift).
- **Volume WRs (Jefferson, JSN, Chase)** should have LOWER Tacos VOR than in fratasy (receiving yardage discount 1/15 vs 1/10).
- **Workload RBs (Bijan, Gibbs, Henry, Cook)** should have HIGHER Tacos VOR than in fratasy (rushing yardage uplift 1/8 vs 1/10).
- **Kickers and defenses** should be **identical** to fratasy for now (compute path skipped — see caveat above).

If any of these fail, the compute path or the scoring config is off — check `configs/scoring/tacos.yaml` and `POST /admin/sync/leagues`.
