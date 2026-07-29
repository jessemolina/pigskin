# Fratasy 2026 — Scoring Rules

Extracted from the ESPN league configuration for at-the-draft reference. Printable.

## Format snapshot

| Aspect | Value |
|---|---|
| Platform | ESPN |
| Teams | 12 |
| Season type | Head-to-head, points |
| Regular season | 14 weeks |
| Playoff teams | 6 |
| Starting lineup | 1 QB, 2 RB, 2 WR, 1 TE, 1 FLEX (RB/WR/TE), 1 K, 1 D/ST |
| Bench | 5 spots + 1 IR |
| Keepers | 2 per team |
| Waivers | Standard one-day, rolling priority |

## Offensive scoring

| Category | Points | Note |
|---|---:|---|
| Passing yards | 0.04 / yd | 1 point per 25 yards |
| Passing TD | 4 | Standard — not elevated |
| Interception | -2 | |
| Rushing yards | 0.1 / yd | 1 point per 10 yards |
| Rushing TD | 6 | |
| Receiving yards | 0.1 / yd | 1 point per 10 yards — **equal weighting with rushing** |
| Reception | 1 | Full PPR |
| Receiving TD | 6 | |
| Fumble lost | -2 | |
| Two-point conversion | 2 | |

**No explosive-play bonuses. No yardage-threshold bonuses. Conventional full-PPR shape.**

## Kicker scoring

| Category | Points |
|---|---:|
| Field goal 0–39 yd | 3 |
| Field goal 40–49 yd | 4 |
| Field goal 50–59 yd | 5 |
| Field goal 60+ yd | 6 |
| Missed FG | -1 |
| Extra point | 1 |

Miss penalty is modest. Long-range attempts are the differentiator — prefer kickers on efficient offenses trusted from 50+.

## D/ST scoring

Scored on: sacks, interceptions, forced fumbles, fumble recoveries, points allowed, total yards allowed, return TDs, blocked kicks.

Standard ESPN bracket for points allowed (widely-published defaults):

| Points allowed | Bonus |
|---|---:|
| 0 | 10 |
| 1–6 | 7 |
| 7–13 | 4 |
| 14–17 | 1 |
| 18–27 | 0 |
| 28–34 | -1 |
| 35+ | -4 |

Yardage-allowed bonuses layer on top. Dominant defenses score well even without a defensive TD; opponent quality is highly influential.

## Points reference — quick math

Values you'll compute in your head at the draft table.

| Line | Points |
|---|---:|
| 100 rushing yards | 10 |
| 100 receiving yards | 10 |
| 250 passing yards | 10 |
| 5 catches | 5 |
| 10 catches | 10 |
| Rushing TD | 6 |
| Receiving TD | 6 |
| Passing TD | 4 |
| Full stat line: 250 pass / 2 pass TD / 50 rush yd | ~23 |

## Format identity

**Conventional full-PPR with keeper considerations.** Rushing and receiving yards weighted equally. QB is deprioritized (4-pt pass TD, only one starter). Two keepers per team raises the value of young ascending players relative to aging veterans at similar one-year projections.

## Source

Base note (local, gitignored): `.claude/memory/notes/2026-leagues-scoring.md` — full comparison with the Yahoo Tacos & Cerveza league. This doc extracts the Fratasy-relevant subset for print.
