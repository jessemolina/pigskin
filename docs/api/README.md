# pigskin API

## Contract

Source of truth: [`api/pigskin/v1/pigskin.proto`](../../api/pigskin/v1/pigskin.proto). Defines Health, Leagues, and Boards services with the domain vocabulary as messages. Follows the org standard set by `../go-web/examples/connect/` and `../service-cookbook/`.

Generated bindings ([`pkg/pigskinv1/`](../../pkg/pigskinv1/)):

- `pigskin.pb.go` — Go message + enum types
- `pigskinv1connect/pigskin.connect.go` — Connect service handler interfaces + client stubs

Regenerate via `task generate` (alias: `task proto`).

## Server topology

Two servers, two ports, one binary — the framework-native pattern demonstrated by `../go-web/examples/connect/` and `../service-cookbook/`:

| Port | Env var | Server | Purpose |
|------|---------|--------|---------|
| 8080 | `PIGSKIN_REST_PORT` | `rest.Server` (Gin) | Operator triggers: `POST /admin/sync`, `POST /admin/sync/leagues`, `GET /admin/board.csv` |
| 8081 | `PIGSKIN_CONNECT_PORT` | `connect.Server` | Public read-side: `POST /pigskin.v1.{Service}/{Method}` |

Admin is unversioned by design per ADR-004 — the operator owns every call, so breaking changes are cheap. Consumers code against v1 only.

## URL shape

Connect-native. Every RPC lands at `POST /pigskin.v1.{Service}/{Method}`:

- `POST /pigskin.v1.HealthService/CheckHealth`
- `POST /pigskin.v1.LeaguesService/ListLeagues`
- `POST /pigskin.v1.LeaguesService/GetLeague`
- `POST /pigskin.v1.BoardsService/GetBoard`

No REST transcoding, no `google.api.http` annotations. Consumers primarily use typed Connect clients:

| Language | Package |
|----------|---------|
| Go | `connectrpc.com/connect` + generated `pigskinv1connect` |
| TypeScript / JavaScript | `@connectrpc/connect-web` |
| Swift | `connect-swift` |
| Kotlin | `connect-kotlin` |
| Dart | `connect-dart` |
| Python | `connect-python` |

For ad-hoc exploration, curl the RPC URL with a JSON body:

```bash
curl -X POST http://localhost:8081/pigskin.v1.HealthService/CheckHealth \
  -H 'content-type: application/json' -d '{}'
# {"status":"ok","version":"v1"}

curl -X POST http://localhost:8081/pigskin.v1.LeaguesService/ListLeagues \
  -H 'content-type: application/json' -d '{"seasonId":2026}'

curl -X POST http://localhost:8081/pigskin.v1.LeaguesService/GetLeague \
  -H 'content-type: application/json' -d '{"id":"c7e86558-3817-5c9f-81ab-408dc3f43d5d"}'

curl -X POST http://localhost:8081/pigskin.v1.BoardsService/GetBoard \
  -H 'content-type: application/json' -d '{"scope":"tacos","maxRank":30}'
```

Connect additionally speaks gRPC and gRPC-Web on the same endpoints — see `../go-web/examples/connect/cmd/client/main.go` for how a client picks a protocol.

## Validation

```bash
task verify:proto     # buf lint api/pigskin/v1/*.proto
task verify           # go vet, test, build, proto lint
```

## Docs surface

The proto itself is the docs surface today — its comments render as generated code comments and (eventually) on `buf.build/{org}/pigskin` if we publish to BSR. No hosted API reference at the moment; if a design tool or third-party consumer needs OpenAPI, we can add `protoc-gen-openapi` as a fan-out plugin — proto stays source of truth, OpenAPI becomes a build artifact. Not needed today.

## Layer discipline

Per `dot-claude/rules/service/internal/api.md`:

- Handlers in `internal/api/v1/` import `internal/biz` only. Reads flow through `Registry.League.{List,Get}`, `Registry.PlayerWeekView.List`, `biz.BuildBoard` — the canonical-store surface per ADR-013.
- Domain errors map to Connect codes in `internal/api/v1/errors.go` (`league.ErrNotFound → CodeNotFound`, malformed UUID → `CodeInvalidArgument`, unknown → `CodeInternal`).
- Composition (mount three handlers on one mux) lives in `internal/api/v1/v1.go`; `cmd/pigskin/main.go` builds the `connect.Server` and adds it to the go-app manager alongside the existing `rest.Server`.

## Cross-references

- [`docs/design/ontology.md`](../design/ontology.md) — aggregate/vocabulary map the contract mirrors
- [ADR-004](../adr/004-post-only-trigger.md) — POST-only trigger discipline (why admin/ is unversioned)
- [ADR-013](../adr/013-upstream-vs-reader-split.md) — Upstream vs Reader (why v1 handlers only touch `Registry.X.Get / List`)
- [ADR-014](../adr/014-scoring-config-as-upstream.md) — Scoring config as source-agnostic Upstream (why `LeaguesService.GetLeague` returns scoring inline)
- `../go-web/examples/connect/` — canonical Connect wiring pattern (buf config, server setup, client usage)
- `../service-cookbook/` — canonical service using the org's proto + Connect stack
- Issue #63 — proto scaffold + hand-authored OpenAPI (predecessor, now retired)
- Issue #65 — Connect cutover (this state)
- Issue #64 — draft-companion backend requirements (future v1 additions land as new RPCs on the Connect surface)
