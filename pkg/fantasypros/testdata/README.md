# FantasyPros API Testdata

Fed to the wire client's `Unmarshal*` tests in Phase 4c. **The `.json`
fixtures here are gitignored** — treat FantasyPros as another raw
upstream source per the `/data/` convention in `.gitignore`. Run the
regeneration recipe below (needs `PIGSKIN_FANTASYPROS_API_KEY` in env)
to populate them before `go test ./pkg/fantasypros/...`.

Original capture: 2026-07-29 UTC. Fixtures trimmed to 30 players per
response (`jq '. + {players: (.players[0:30])}'`); meta fields preserved.

Full shape observations — including seven discovered discrepancies
vs the Phase 4c planning assumptions — live in
`.claude/memory/notes/fantasypros-api-shape.md`.

## Fixtures

| File | Endpoint | Params captured |
|---|---|---|
| `players.json` | `GET /public/v2/json/nfl/players` | none |
| `rankings-week0-ppr.json` | `GET /public/v2/json/nfl/2026/consensus-rankings` | `week=0&scoring=PPR&type=Redraft&position=OP` (overall — QB+RB+WR+TE) |
| `rankings-week0-ppr-K.json` | same | `position=K` |
| `rankings-week0-ppr-DST.json` | same | `position=DST` |
| `projections-week0-ppr-QB.json` | `GET /public/v2/json/nfl/2026/projections` | `week=0&scoring=PPR&position=QB` |
| `projections-week0-ppr-RB.json` | same | `position=RB` |
| `projections-week0-ppr-WR.json` | same | `position=WR` |
| `projections-week0-ppr-TE.json` | same | `position=TE` |
| `projections-week0-ppr-K.json` | same | `position=K` |
| `projections-week0-ppr-DST.json` | same | `position=DST` |
| `player-points-2025-wk1-ppr-RB.json` | `GET /public/v2/json/nfl/2025/player-points` | `week=1&scoring=PPR&position=RB` (2025 since 2026 season hasn't happened) |

## Refresh

Never overwrite in place — new captures go under a dated subfolder
(e.g. `2027-preseason/`) so tests can pin against a known snapshot.
Wire-shape changes on the FantasyPros side must be visible as a
diff in a subsequent capture, not silently absorbed.

Regeneration command (requires `PIGSKIN_FANTASYPROS_API_KEY` in env):

```bash
K="$PIGSKIN_FANTASYPROS_API_KEY"
BASE="https://api.fantasypros.com/public/v2/json/nfl"
YEAR=2026

# Consensus rankings — one call per position slice.
for pos in OP K DST; do
  curl -sS -H "x-api-key: $K" \
    "$BASE/$YEAR/consensus-rankings?week=0&scoring=PPR&type=Redraft&position=$pos" \
    | jq '. + {players: (.players[0:30])}' \
    > rankings-week0-ppr${pos/OP/}.json
done

# Projections — one call per position.
for pos in QB RB WR TE K DST; do
  curl -sS -H "x-api-key: $K" \
    "$BASE/$YEAR/projections?week=0&scoring=PPR&position=$pos" \
    | jq '. + {players: (.players[0:30])}' \
    > projections-week0-ppr-$pos.json
done

# Player-points (2025 season for real data).
curl -sS -H "x-api-key: $K" \
  "$BASE/2025/player-points?week=1&scoring=PPR&position=RB" \
  | jq '. + {players: (.players[0:30])}' \
  > player-points-2025-wk1-ppr-RB.json

# Players universe.
curl -sS -H "x-api-key: $K" "$BASE/players" \
  | jq '{count, season, sport, tier, week, public_api_limited, players: (.players[0:30])}' \
  > players.json
```

## No secrets committed

- Fixtures are pure response bodies. No `Authorization` / `x-api-key`
  echoed inside — the FantasyPros endpoints never surface auth
  material.
- Response headers (`x-amzn-requestid`, `x-amz-cf-id`) are correlation
  ids, not credentials. Not persisted here.
- CI grep before commit: `grep -r 'x-api-key\|Bearer' pkg/fantasypros/testdata/` returns nothing.
