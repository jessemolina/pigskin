# Local development

Setup, environment reference, and daily-driver commands for hacking on
pigskin locally.

---

## Prerequisites

- Docker + `docker compose`
- Go 1.26+
- [`task`](https://taskfile.dev) (Taskfile runner)
- A Yahoo Developer App with the Fantasy Sports scope enabled — register
  at https://developer.yahoo.com/apps/. Confidential Client type;
  redirect URI `https://localhost:8443/callback`.

---

## Environment variables

`.env` is loaded by Taskfile (`dotenv: ['.env']`) and passed through to
the Go binaries. Every variable uses the `PIGSKIN_` prefix and follows
the `PIGSKIN_{STRUCT}_{FIELD}` SCREAMING_SNAKE_CASE convention that maps
onto the `Config` struct in [`cmd/pigskin/main.go`](../cmd/pigskin/main.go).

### Required (no defaults; set in `.env`)

| Variable | Description |
|---|---|
| `PIGSKIN_YAHOO_CLIENT_ID` | Yahoo Developer App client ID |
| `PIGSKIN_YAHOO_CLIENT_SECRET` | Yahoo Developer App client secret |
| `PIGSKIN_YAHOO_LEAGUE_ID` | Numeric league identifier (see [Finding your league ID](#finding-your-yahoo-league-id)) |

### Optional (defaults live in `Config` struct)

| Variable | Default | Purpose |
|---|---|---|
| `PIGSKIN_YAHOO_TOKEN_PATH` | `./secrets/yahoo-token.json` | Where the OAuth token file lives |
| `PIGSKIN_YAHOO_REDIRECT_URI` | `https://localhost:8443/callback` | Must exactly match the Yahoo app registration |
| `PIGSKIN_YAHOO_BASE_URL` | Yahoo Fantasy v2 URL | Override only on API version changes |
| `PIGSKIN_DATABASE_HOST` / `PORT` / `USER` / `PASSWORD` / `NAME` / `SSL_MODE` | compose defaults | Postgres connection |
| `PIGSKIN_OTLP_ENABLED` | `false` | Set `true` when a collector is reachable |
| `PIGSKIN_OTLP_ENDPOINT` / `PROTOCOL` / `INSECURE` | `localhost:4317` / `grpc` / `true` | OTel exporter |
| `PIGSKIN_APP_STARTUP_TIMEOUT` | `10s` | Blocks `Connect` phase |
| `PIGSKIN_APP_SHUTDOWN_TIMEOUT` | `30s` | Blocks `Close` phase |

---

## Finding your Yahoo league ID

1. Open https://football.fantasysports.yahoo.com/ and click into your league.
2. The URL ends `/f1/XXXXX` — that number is your `league_id`. That's the
   value you paste into `.env`; pigskin composes the API-facing key
   internally (`pkg/yahoo.LeagueKey` prefixes `nfl.l.` for the year-
   agnostic form Yahoo's public API accepts).
3. Sanity-check with `task probe:yahoo LEAGUE=XXXXX` — Yahoo returns the
   composed key in the response's `league_key` field if it resolved.
4. If the `nfl.` prefix ever fails (e.g., historical query needing the
   season-specific numeric game key), pass the fully composed key
   (`461.l.XXXXX`) instead — `pkg/yahoo.LeagueKey` returns pre-composed
   values unchanged, so overrides work without code changes.

---

## Bootstrapping Yahoo credentials

pigskin talks to Yahoo via OAuth 2.0 + PKCE. Before the service can
sync, run the bootstrap CLI once:

```bash
task auth:yahoo
```

This opens a browser to Yahoo's consent page, runs the authorization-
code flow against a local HTTPS callback listener (self-signed cert —
click through the browser warning), and writes the token JSON to
`$PIGSKIN_YAHOO_TOKEN_PATH`. Re-run only if the refresh token is revoked
or if you rotate the Yahoo app credentials.

---

## Running the service

```bash
task deploy   # brings up postgres in compose
task dev      # runs pigskin locally against the stack (host-run)
```

Watch for the log line `yahoo client ready` — that's the strict-readiness
gate confirming a valid token was loaded. Ctrl+C to shut down.

---

## Diagnostic tools

| Command | Purpose |
|---|---|
| `task probe:yahoo LEAGUE=<key>` | Dump raw Yahoo wire responses for a league; useful for shape validation |
| `task operate:logs` | Tail compose stack logs |
| `task operate:status` | Compose container status |
| `docker exec -it pigskin-postgres psql -U pigskin -d pigskin` | Direct psql to the local db |

---

## Resetting state

Both destructive; require `FORCE=1` to run.

| Command | Effect |
|---|---|
| `FORCE=1 task reset:data` | Wipe postgres volume + re-bring-up |
| `FORCE=1 task reset:token` | Delete Yahoo token file (forces re-run of `task auth:yahoo`) |
