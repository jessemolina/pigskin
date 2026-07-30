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
5. **Team-context sum.** `team_ol + team_defense + team_env` — higher wins. Positive = advantage environment; negative = drag. Blank cells = unknown, treat as 0 for the sum. Weight by position: RB → OL + defense dominate; WR → env dominates; TE → all three.
6. **Scout tag** (auto-populated from scouts). Breakout > Solid > Concern > Avoid. Break ties toward Breakout; blank tag = uncatalogued, treat as neutral.
7. **Bye compatibility.** Choose the player whose bye adds least to your current bye-clustering count.
8. **Coin flip.** Genuinely — if all above are equal, don't overthink it. Take the one you like.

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

## Printed board legend — quick lookup

Full column reference: **[board.md](./board.md)** (print alongside this sheet).

Ordered as they'll print in the CSV:

| Column | 30-second read |
|---|---|
| `full_name`, `position`, `nfl_team` | Identity |
| `bye_week` | Cross-check bye tally on p.1 |
| `injury_status` | Anything past `healthy` = discount |
| `rank_ecr` | Rank within siloed list (QB/K/DEF) or flex-composite (RB/WR/TE) — **do NOT compare QB rank_ecr to RB rank_ecr** |
| `position_rank` | 1-indexed within position (RB1, WR12) |
| `adp` | Average draft position, cross-positional. Sort key for overall board |
| `adp_delta` | `adp − rank_ecr`; **positive = value pick** (market lets slide). RB/WR/TE elites show negative — that's the flex-composite quirk, not a reach |
| `numeric_tier` | 1 = elite tier at position; higher = worse |
| `projected_points` | Full-season PPR projection |
| `vor` | Points above replacement (QB12/RB30/WR30/TE15/K12/DEF12) — **the cross-position tiebreaker** |
| `tier_break` | `true` = last player at this tier before a ≥20-pt drop; act if position of need |
| `tier_break_pts` | Magnitude of the drop; 40+ = meaningful cliff |
| `team_ol` | Signed -2..+2 (0 = Average, +2 = Elite, blank = no scout data). Weighted heavily for RBs and TEs |
| `team_defense` | Signed -2..+2. Strong defense (+1/+2) = fantasy-friendly game scripts for THIS team's own offense; also a direct read on D/ST value |
| `team_env` | Signed -2..+2. Composite offensive-environment grade. Strongest for TE and mid-tier WR value |
| `scout_tag` | Auto-populated from scouts: `Breakout` / `Solid` / `Concern` / `Avoid`. Blank = not scouted (deep bench). See [scouts.md](./scouts.md) for the fuller commentary |

**When a column reads ambiguously at the table, flip to board.md.**
