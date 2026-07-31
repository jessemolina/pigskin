# pigskin

Fantasy football data pipeline. Yahoo Fantasy primary; ESPN deferred. Mirror-only scope per ADR-006 — surfaces platform-provided data (rankings, ADP, availability) without owning opinions (projections, canonical stats).

## Positioning — this is the mentaurolabs stress test

**pigskin is the org's first real consumer of the alpha framework stack.** There are no hard production stakes. Draft season is a forcing function, not a customer commitment. The mission is:

1. **Validate the alpha frameworks in a real workload** — surface gaps, quirks, ergonomics issues that only show up when code hits the frameworks in anger
2. **File upstream FIRST, prototype locally SECOND** — every gap becomes an RFC or feature request against the affected `go-*` repo before we hack around it
3. **Refactor local prototypes to upstream primitives when they land** — small refactors are cheap; framework debt is not

**Precedent**: RFC filed against `go-auth` ([#22](https://github.com/MentauroLabs/go-auth/issues/22)) shipped as `v0.2.0-alpha.1` within 24 hours. That's the pattern. Feed observations upstream; adopt what returns.

## Framework stack (pinned — see ADR-001)

- `go-app` v0.1.0-alpha.2 — lifecycle Manager (participants: Server, Client, Closer, Runnable)
- `go-web` v0.4.0-alpha.4 — connect/rest/http/grpc surface + outbound HTTP client middleware (rate limit, retry, backoff, timeout, logging, OTel) + `Client.WithOAuth2` for bearer-token attachment (Engine removed; lifecycle in go-app)
- `go-telemetry` v0.3.0-alpha.2 — Provider (satisfies `app.Closer`); value-taking boolean builders
- `go-auth` v0.2.0-alpha.2 — outbound OAuth 2.0 via `oauth2/` leaf (PKCE, FileStore, StaticTokenAuthenticator, Client.Revoke) (Phase 2+)
- `go-config` v0.1.0 — stable
- `go-data` v0.1.0 — stable (postgres backend)

Upgrade discipline: manual, deliberate, branch-tested. Bumps require an ADR entry when major.

## Where to find things

- **Domain vocabulary + aggregates** → [`docs/design/ontology.md`](docs/design/ontology.md)
- **Draft-day event storm (flow)** → [`docs/design/flow.md`](docs/design/flow.md)
- **Draft-day operational runbook** → [`docs/deploy/draft-day-runbook.md`](docs/deploy/draft-day-runbook.md)
- **Local dev setup** → [`docs/deploy/local-dev.md`](docs/deploy/local-dev.md)
- **Architectural decisions** → [`docs/adr/`](docs/adr/)
- **v0.1.0 plan** → `.claude/memory/plans/v0-1-0.md` (local, gitignored)
- **Trigger axes reference** → `.claude/memory/notes/trigger-axes-cheat-sheet.md` (local)
- **Data pipeline skills** → [`.claude/skills/README.md`](.claude/skills/README.md) (scout generation + extraction + loading)

## Data pipeline

Scout data (LLM-authored team/player analysis) is a first-class source alongside FantasyPros CSVs and league-platform APIs. **Source-agnostic** by design — the pipeline treats Claude, ChatGPT, Gemini, and human-authored scouts identically. The top-level folder (`data/{source}/{year}/raw/`) names the source; the frontmatter carries the specific model version for provenance.

- **`generating-scout`** → delegates to `scout-researcher` agent; writes `data/{source}/{year}/raw/{scope}.md` (default `source=claude` when Claude runs it, `--as <slug>` to override)
- **`extracting-scout`** → LLM structured-output extraction into `data/{source}/{year}/normalized/{scope}.json` matching `schemas/scout.json`. Batch mode walks every source tree.
- **`loading-scout`** → skeleton, unblocks when the scout aggregate lands in `internal/domain/scout/`. Will persist `source` + `model` as provenance columns so cross-model queries are first-class.

**Manifest contract**: every raw md and normalized JSON carries the same provenance block — `scope`, `source`, `model`, `model_family`, `generator`, `template`, `generated_at`, `citations`. Provenance travels raw → normalized → (eventually) postgres columns.

**Encoding discipline**: enum grades (`Elite | Above Average | Average | Below Average | Weak`) stay as strings through the raw + normalized layers. Ordinal encoding lives on the domain value object (`.Ordinal()`); one-hot / embeddings live in a downstream analytics layer. The extractor is deliberately dumb about encoding — the raw string is always recoverable, encodings are computed views.

**Progression** (mirroring the framework-stack stress test): skills-only now → orchestrator agent → graduate stable transforms to `scripts/` → MCP-served read side. Each phase surfaces different frictions cheaply.

## Working conventions

- **Release ceremony**: `cutting-release` pattern — `release/vX.Y.Z` branch, feature branches merge into it, then the release branch merges to `main` + tag
- **Issue lifecycle**: `feat/{issue-number}-{slug}` branches off the release, PR back into the release, squash-merge
- **Cmd package**: single `cmd/pigskin/main.go` with inline `Config`, package-level `conf`/`log`/`provider`, `init()` bootstraps, `main()` composes — per `dot-claude/rules/service/cmd/cmd.md`
- **ADR-driven**: architectural calls filed as ADRs *before* or *with* the code that implements them, not after
- **Bounded contexts**: source integration (`pkg/yahoo/`, `internal/data/yahoo/`) vs planning (`internal/domain/`, `internal/biz/`) — anti-corruption seam per ADR-002
- **Reader/Writer split** on domain repositories — Yahoo implements `Reader`, Postgres implements `ReadWriter` (ADR-003)
- **Repository silos**: cross-aggregate composition happens in `internal/biz/`, never in repository interfaces
- **Trigger discipline**: `POST /admin/sync` only for v0.1.0 (ADR-004); no schedulers, no CLI
- **Normalized columns** over JSONB for mirror-shape aggregates (ADR-007 pending)

## Consequences of the stress-test framing

- **Alphas by default** — bumping a framework mid-development is expected, not a hazard to avoid
- **Prototypes have documented migration paths** — locally-written token store, PKCE glue, rate limiter, bearer-token Transport all shipped upstream before Phase 2 code was written
- **File RFCs generously** — small design discussions upstream are cheap and shape the org's framework maturity
- **Ship v0.1.0 anyway** — validation without a real workload isn't validation. Draft season provides the deadline

## Git

- Feature branches only; do NOT push directly to `main` or the release branch
- Commits are the user's; Claude surfaces suggested commands, doesn't run `git add` or `git commit`
- PRs squash-merge into `release/vX.Y.Z`; the release branch merges to `main` via the ceremony
