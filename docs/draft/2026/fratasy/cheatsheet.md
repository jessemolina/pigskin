# Fratasy 2026 — Draft-Table Cheatsheet

One-page decision flow for when the clock is on you. Bring printed. Mark up in pen.

---

## At every pick — 6-step flow

1. **Mark drafted players.** Cross off (or highlight) the players taken since your last pick.
2. **Filter to available.** Everyone not crossed off is in play.
3. **Filter to positions of need.** Note what your starting lineup still lacks. Ignore fully-filled slots unless a Tier-1 gift lands.
4. **Read the top-5 of the remaining board.** If one player is a clear tier above the others, take them and move on.
5. **If it's close, apply the tiebreaker cascade** (below).
6. **Bye-week guard.** Before you lock in, glance at your bye tally. If this pick pushes any bye ≥ 3 starters, swap to the next-best player on a different bye.

## Tiebreaker cascade — apply in order

When 2+ players are similarly valued at step 5:

1. **Position scarcity.** How many players remain in this position's active tier vs. the alternative's? Take the scarcer.
2. **VOR.** Higher `VOR` column wins.
3. **Tier gap.** Which player is closest to a tier cliff behind them? Take the one whose tier is about to drop.
4. **ADP value.** Higher `adp_delta` (more positive) wins — market is undervaluing them.
5. **Scout tag** (hand-written column). Breakout > Solid > Concern > Avoid. Break ties toward Breakout.
6. **Bye compatibility.** Choose the player whose bye adds least to your current bye-clustering count.
7. **Coin flip.** Genuinely — if all above are equal, don't overthink it. Take the one you like.

## Position-of-need matrix

Fill your roster in order. Circle each slot as you fill it.

| Slot | Filled? |
|---|---|
| QB1 | ☐ |
| RB1 | ☐ |
| RB2 | ☐ |
| WR1 | ☐ |
| WR2 | ☐ |
| TE | ☐ |
| FLEX (RB/WR/TE) | ☐ |
| K | ☐ |
| DEF | ☐ |
| Bench 1 (RB depth or handcuff) | ☐ |
| Bench 2 (WR depth) | ☐ |
| Bench 3 (upside stash) | ☐ |
| Bench 4 (upside stash) | ☐ |
| Bench 5 (best available) | ☐ |
| IR | ☐ |

## Elimination filters — hard rules

If any of these fire, **do not take this player.**

- ❌ `adp_delta < -15` AND not a scarcity-mandated pick → skip (major reach)
- ❌ Bye conflict pushes ≥ 3 starters onto same bye → skip
- ❌ Tier 8+ (streaming/handcuff) in rounds 3–7 → you're mis-drafting; re-check
- ❌ Kicker before round 15 → skip
- ❌ D/ST before round 13 → skip (very rare exception: Eagles/49ers/Steelers if last)
- ❌ Backup QB before round 11 → skip (unless starter has injury history)

## Bye-week tally

Mark each starter's bye as drafted. Cap: **2 starters per bye week.**

| Week | Byes | Count |
|---|---|---|
| 5 | | |
| 6 | | |
| 7 | | |
| 8 | | |
| 9 | | |
| 10 | | |
| 11 | | |
| 12 | | |
| 13 | | |
| 14 | | |

## Late-round targets by archetype

Rounds 12+ — target from this list rather than best-available.

- **My RB1's handcuff** — mandatory if RB1 has injury history.
- **Rookie WR in ambiguous depth chart** — camp reports matter; scout tag if available.
- **Ambiguous backfield lead candidate** — the one who wins camp = a hit.
- **2nd-year breakout WR/TE with new QB or role** — target profile expansion.
- **Streaming QB with elite week-1 matchup** — if you punted QB, take the best week-1 matchup.
- **Best-available D/ST week-1 matchup** — stream week to week; don't marry one.
- **Kicker on efficient offense** — accuracy + long-range trust.

## Emergency: I'm on the clock and I froze

30-second sequence:

1. Look at the top **3** players remaining, ordered by rank on the printed board.
2. Cross out any that fail the elimination filters above.
3. Of what remains, take the one whose position most needs filling right now.
4. If all three fill the same position, take the highest VOR.
5. Lock it in. Do not second-guess.

---

## Printed board legend

Columns you'll see in the CSV, ordered as they'll print:

| Column | What it means |
|---|---|
| `full_name` | Player name |
| `position` | QB/RB/WR/TE/K/DEF |
| `nfl_team` | Team abbreviation |
| `bye_week` | 1–18 |
| `injury_status` | healthy/questionable/doubtful/out |
| `rank_ecr` | Expert consensus rank *within position* |
| `position_rank` | Same as rank_ecr for QB/K/DEF; positional rank for RB/WR/TE |
| `adp` | Average draft position (cross-positional; the true "board" sort) |
| `adp_delta` | `rank_ecr − adp`; positive = value |
| `numeric_tier` | Positional tier (1 = best, higher = worse) |
| `projected_points` | FantasyPros full-season projection under PPR |
| `vor` | Projected points above replacement (Fratasy 12-team) |
| `scout_tag` | Hand-written — Breakout / Solid / Concern / Avoid |
