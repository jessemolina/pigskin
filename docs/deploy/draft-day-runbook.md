# Draft-day runbook

**Target:** 2026-08-01, iPhone-in-hand at the draft table, reaching a
laptop over Tailscale.

Single-command stack: `task up` brings up postgres + pigskin + webapp,
health-gated, all reachable at one URL.

---

## Pre-draft (one-time setup)

Before the first `task up` succeeds, `.env` must carry a
`GITHUB_TOKEN` — the pigskin Docker build fetches private
`mentaurolabs/go-*` framework modules and needs a PAT with
`repo:read` scope on the org:

```
GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

See `.env.example` for the full env reference. All other secrets
(Yahoo OAuth, FantasyPros key) must also be present or the sync
paths won't run — but the board viewer serves whatever data the DB
already has, so a completed pre-draft sync is enough.

Verify Yahoo token file exists (used only by the sync path, not the
board viewer):

```sh
ls -la secrets/yahoo-token.json
# If missing/expired: task auth:yahoo
```

Confirm compose config parses:

```sh
docker compose --env-file .env -f deploy/compose/compose.yml config >/dev/null && echo ok
```

Full build + boot:

```sh
task up
```

First run pulls base images + builds both service images
(~2-3 minutes total). Subsequent runs are fast — code changes trigger
image rebuilds via `task deploy` (which passes `--build`), or
`task deploy:build` alone to rebuild without restarting.

---

## Draft-morning boot (the actual moment)

```sh
task up            # brings up postgres + pigskin + webapp, waits for health
task status        # confirms three services healthy
```

Verify from the laptop:

```sh
curl -sf http://localhost:3000/ >/dev/null && echo "webapp ok"
curl -sf -X POST -H 'Content-Type: application/json' \
  -d '{}' http://localhost:3000/pigskin.v1.HealthService/CheckHealth
```

Verify from iPhone via Tailscale — replace `<host>` with the laptop's
tailnet hostname:

```
http://<host>:3000/boards/tacos
```

---

## During the draft

**Cross off picks manually** — the current MVP has no write surface;
the board is read-only. To track picks in your head or on paper.
Phase 3 (MockDraft) would have added persistence; it's post-draft
work.

**Refresh data mid-draft** — if FantasyPros rankings shift or an
injury drops:

```sh
curl -X POST http://localhost:8080/admin/sync            # full sync
curl -X POST http://localhost:8080/admin/sync/leagues    # scoring only
```

Board queries refresh live (loaders re-fetch on nav; hard-refresh in
Safari to force).

**Filter by scope** — `/boards/tacos` and `/boards/fratasy` are the
two live URLs.

---

## If something goes wrong

**Check container health:**

```sh
task status                      # three services should be healthy
docker compose -f deploy/compose/compose.yml ps
```

**Follow logs:**

```sh
task logs                        # all services
task operate:logs:pigskin        # just the backend
task operate:logs:webapp         # just nginx
```

**Full restart of one service:**

```sh
docker compose -f deploy/compose/compose.yml restart pigskin
docker compose -f deploy/compose/compose.yml restart webapp
```

**Nuclear reset (destroys postgres data — re-sync required):**

```sh
FORCE=1 task reset:data
```

**Fallback: host-run stack** (skip docker if the above fails):

```sh
task teardown                    # stop compose
task dev                         # host-run pigskin against compose postgres — will fail if compose is down
# in another shell:
task ui:dev                      # vite on :3000
```

`task dev` requires postgres running; if compose is entirely broken,
start postgres alone: `docker compose -f deploy/compose/compose.yml up -d postgres`.

---

## What ships vs what doesn't

**Works today (Phase 0):**
- Board viewer at `/boards/tacos` and `/boards/fratasy`
- Sortable columns (rank, ADP, projected points, VOR, league rank)
- `projected_points_source` badge distinguishes computed vs estimated rows
- Mobile shell — safe-area, dvh, 16px inputs, tap-highlight killed
- Same-origin API via nginx proxy (no CORS)

**Deferred past draft day:**
- Position filter chips, max-rank slider (Phase 1)
- Tier-break row highlighting, adp_delta arrows (Phase 1)
- Cross-off / draft-tracking / mock rehearsal (Phase 3)
- Live-draft PWA with offline queue (Phase 4)
- Admin console UI (Phase 2 — for now, `curl` against /admin/*)

---

## Post-draft

- Snapshot the DB state before wiping anything: `pg_dump -U pigskin -d pigskin | gzip > draft-2026.sql.gz`
- File retrospective issues while memory is fresh — what was missing, what was actually used
- Phase 1/3/4 planning resumes with real user data as evidence
