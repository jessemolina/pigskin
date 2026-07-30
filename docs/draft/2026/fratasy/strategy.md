# Fratasy 2026 — Draft Strategy

Round-by-round approach for a 12-team, full-PPR, 2-keeper ESPN league. Companion to [scoring.md](./scoring.md) and [cheatsheet.md](./cheatsheet.md).

---

## Personal specifics to lock before Saturday

*The strategy below is written against defaults. Answers here override the defaults.*

- **Draft slot** *(1–12)*: ___
- **Keepers named this year**: ___
- **Keeper cost mechanism** *(previous round − 1? auction dollars? free-cost?)*: ___
- **Keeper draft rounds occupied**: ___
- **League-mate tendencies** *(RB-heavy? Zero-RB? Kicker-early joker?)*: ___

Fill these in the printed copy in pen. The programmatic board will not know about them.

---

## Format identity — one line

**Points come from volume: high-target WRs, workload-heavy RBs, and pass-catching backs who accumulate receptions on top of yardage. QB is deprioritized. Two keepers reward youth and ascending profiles over aging veterans at parity projection.**

## Position value hierarchy

Ordered by expected round-1-through-6 emphasis:

1. **Elite RBs (tier 1–3)** — the scarce commodity. Full workload + goal-line + pass-catching = league-winner shape.
2. **Elite WRs (tier 1–3)** — target volume translates directly. In full-PPR a 10-catch, 80-yard, 0-TD line = 18 pts, competitive with a 1-TD RB week.
3. **Pass-catching RBs (tier 2–4)** — the format's stealth advantage. 5-catch floor turns a committee back into a startable asset.
4. **Alpha WR2/WR3 tier** — depth at WR beats reaching for RB3.
5. **Elite TE (only tier 1)** — Kelce/Andrews-shaped players; otherwise wait.
6. **QB1 tier only if elite dual-threat falls** — Josh Allen / Lamar / Jayden Daniels type; otherwise round 8+.
7. **Second-tier RB/WR depth** — rounds 5–9.
8. **Streaming-quality QB, TE, D/ST** — rounds 10+.
9. **Kicker** — dead last. Never before round 15.

## Round-by-round default plan

Assumes middle-round pick (5–8). Adjust for keeper cost and your slot.

| Round | Target archetype | Notes |
|---|---|---|
| 1 | Elite RB1 or Elite WR1 (top 8 overall by ADP) | Take best-available among top tier; don't force position |
| 2 | Elite WR1 or Elite RB1 (opposite of round 1) | Build the 1RB + 1WR spine |
| 3 | RB2 (workload-heavy) or WR2 (target-volume) | Address the position you skipped or double up if a tier is dropping |
| 4 | Second RB or third WR — the position with a live tier | Watch tier gaps: if RB tier N is about to drop from 5 to 3 remaining, take now |
| 5 | Pass-catching RB or WR3 | This is where PPR advantage compounds — target 5+ catch floors |
| 6 | Elite TE if only 1–2 remain, else best RB/WR | Do NOT take Tier 2 TE here; wait or stream |
| 7 | Best RB/WR flex piece or elite dual-threat QB if slid | QB only if Allen/Lamar/Daniels/Jackson tier drops |
| 8 | QB1 tier or WR/RB depth | Late-QB1 is fine — Herbert/Purdy/Nix range |
| 9 | Handcuff to your RB1 OR upside WR/TE flier | Insurance vs. bench swing |
| 10 | Best available; start thinking about bye clustering | Filter by BYE constraint from here on |
| 11 | Backup QB *only* if starter has injury history; else bench upside | |
| 12 | TE if punted earlier; else RB/WR depth | Target volume TE from mid-tier |
| 13 | Late-round breakout candidate (rookie, ADP-late) | Scout tags matter most here |
| 14 | D/ST — target good week-1 matchup | Stream from here on |
| 15 | Kicker | Never earlier; kickers are interchangeable |
| 16+ | Deep bench dart throws with keeper upside | Rookies, camp winners, ambiguous backfield leaders |

## Tier-cutoff rules

Read from the CSV's `numeric_tier` and `position_rank` columns. Rules:

1. **Tier cliff = act.** If 2 or fewer players remain in the highest active tier at a position of need, take one before pivoting.
2. **Multi-tier drop = wait.** If the next 3 picks span two tiers at your target position, you likely have another crack next round — pivot to the position with a live tier.
3. **Cross-position tier cliff.** If the last RB in tier 4 is on the board AND the top WR in tier 4 is on the board, RB wins (scarcity) unless roster already has 2 healthy RBs.
4. **Never draft into a dead tier.** If tier 8+ (streaming/handcuff tier) is the best available in rounds 3–7, you've mis-drafted upstream.

## ADP-value cutoffs

Read from the CSV's `adp_delta` column (`= adp - rank_ecr`, **positive = value pick**: market lets them slide past their consensus rank).

| adp_delta | Meaning | Action |
|---|---|---|
| `> +10` | Market lets them slide 10+ spots past their rank | Strong take — market is sleeping |
| `+3 to +10` | Modest value | Take if position of need |
| `-3 to +3` | Fair | Standard evaluation |
| `-10 to -3` | Reach | Only if tier is about to drop |
| `< -10` | Overreach | Skip unless the last player in a scarce tier |

Suggested override: **never take a `< -15` unless it's a positional-scarcity-mandated pick.**

**Caveat on scale**: FantasyPros publishes `rank_ecr` per-position for QB/K/DEF (siloed lists starting at 1) and as a cross-position skill-flex composite for RB/WR/TE. This means an elite RB like Bijan (ADP 1.75, flex-rank 12) will look like a "reach" (`adp_delta = -10.25`) even though she's clearly a first-round pick. **Use `adp_delta` for comparison within a position category, not across.**

## Bye-week clustering rules

Read from `bye_week` column.

- No more than **2 starters** on the same bye week.
- No **QB + TE bye stack** (both are 1-of-1 starters).
- If drafting your K/DEF late, prefer opposite bye of QB.
- Track running count in pen on the sheet as you draft.

## Keeper decision framework

Two keepers per team. Assuming keeper cost = "previous-round − 1" (verify Saturday):

1. **Ascending 2nd-year RB or WR at their prior-year 8+ round cost** — auto-keep.
2. **Established RB1/WR1 kept at 3rd–5th round cost** — auto-keep.
3. **Aging veteran at parity year-over-year projection** — release; the pick liquidates into fresh talent.
4. **Rookie hit at late-round cost from last year** — auto-keep, keeper leverage compounds.

**Keeper heuristic**: keep any player whose projected round outperforms their keeper-cost round by 2+.

## VOR — how to read the column

`VOR` = projected points above the replacement-level starter at that position for a 12-team Fratasy league. Replacement thresholds:

| Position | Replacement rank |
|---|---:|
| QB | QB12 |
| RB | RB30 |
| WR | RB30 |
| TE | TE15 |
| K | K12 |
| DEF | DEF12 |

Higher VOR = more points above what you could stream. Use VOR as the **tiebreaker** between two similarly-tiered players at different positions.

## Post-draft sanity check

Before leaving the draft, verify:

- [ ] Starting lineup fully covered (no zero at any slot)
- [ ] At least one handcuff to RB1 (if RB1 has injury history)
- [ ] Bye-week distribution ≤ 2 starters per week
- [ ] QB has floor (not two boom/bust QBs)
- [ ] Both keepers filled with justified retentions
- [ ] Bench has ≥1 upside stash (rookie or breakout scout tag)
