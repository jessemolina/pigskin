# pigskin API

## Contract sources

pigskin's API is in transition from hand-authored OpenAPI to proto-first:

- **Proto (source of truth for the future)** — [`api/pigskin/v1/pigskin.proto`](../../api/pigskin/v1/pigskin.proto). Defines Health, Leagues, and Boards services with the domain vocabulary as messages. Follows the org standard set by `../go-web/examples/connect/` and `../service-cookbook/`. Regenerated code lands at [`pkg/pigskinv1/`](../../pkg/pigskinv1/) via `task generate`.
- **Hand-authored OpenAPI (describes current running Gin handlers)** — [`api/pigskin/v1/openapi.yaml`](../../api/pigskin/v1/openapi.yaml). OpenAPI 3.1 describing the REST `/v1/*` endpoints that the Gin handlers currently serve. Complementary to the proto — this one describes what pigskin **is serving today**; the proto describes what the **future Connect handlers will serve**.

Both are in the tree during the transition. The next branch swaps Gin handlers for Connect handlers; at that point the hand-authored OpenAPI is retired and consumers move to the Connect surface.

Operator-only endpoints (`POST /admin/sync`, `POST /admin/sync/leagues`, `GET /admin/board.csv`) are **intentionally excluded** from both contracts. Per ADR-004 they are unversioned by design — the operator owns every call, so breaking changes are cheap. Consumers should code against v1 only.

## Codegen

```bash
task generate       # or: task proto
```

Runs `buf generate` and emits:

- `pkg/pigskinv1/pigskin.pb.go` — Go message + enum types
- `pkg/pigskinv1/pigskinv1connect/pigskin.connect.go` — Connect service handler interfaces + client stubs

Config lives at `buf.yaml` (module + lint) and `buf.gen.yaml` (plugins). Uses `protoc-gen-go` + `protoc-gen-connect-go` locally, per the framework example at `../go-web/examples/connect/buf.gen.yaml`.

## Validation

```bash
task verify:proto     # buf lint api/pigskin/v1/*.proto
task verify:openapi   # redocly lint api/pigskin/v1/openapi.yaml
task verify           # both, plus go vet, test, build
```

## Rendering the OpenAPI spec (transitional)

- **Redocly UI**: `npx --yes @redocly/cli@latest preview-docs api/pigskin/v1/openapi.yaml`
- **Swagger UI** (via Docker): `docker run --rm -p 8000:8080 -v $PWD/api/pigskin/v1:/spec -e SWAGGER_JSON=/spec/openapi.yaml swaggerapi/swagger-ui`
- **Design tools** (Postman, Stoplight, Insomnia, Claude Design): import the YAML directly.

Once the Connect cutover lands, OpenAPI generation from proto is optional (see the crash-course note at `.claude/memory/notes/crash-course-proto-vs-openapi.md`, local). Consumers of pigskin's future Connect surface primarily use generated typed clients (`connect-go`, `connect-swift`, `connect-kotlin`, `@connectrpc/connect-web`).

## Contract format positioning

The org standard (`dot-claude/rules/service/service.md`) is proto-first, matching what `../go-web` and `../service-cookbook` already do:

```
api/{service}/{version}/*.proto     # source of truth
pkg/{service}{version}/*.pb.go       # generated Go types
pkg/{service}{version}/{service}v1connect/*.connect.go  # generated Connect handlers
```

pigskin aligns to that layout this branch. Migration proceeded in two steps to keep each PR reviewable:

1. **This branch (#63)** — scaffold the proto contract + codegen toolchain. Existing Gin `/v1/*` handlers + hand-authored OpenAPI unchanged. Generated types exist but are unused.
2. **Next branch (TBD)** — swap Gin handlers for Connect handlers implementing the generated `pigskinv1connect.*ServiceHandler` interfaces. Delete hand-authored OpenAPI. URL shape shifts to Connect's default (`POST /pigskin.v1.LeaguesService/GetLeague`). Wire `connect.Server` alongside the existing `rest.Server` (admin/) via `go-web/connect`.

Once the cutover lands, the proto file is the single API contract. If a consumer needs OpenAPI (design tools, third-party clients), we can add `protoc-gen-openapi` as a fan-out plugin — proto stays source of truth, OpenAPI becomes a build artifact.

## Cross-references

- [`docs/design/ontology.md`](../design/ontology.md) — aggregate/vocabulary map that the contract mirrors
- [ADR-004](../adr/004-post-only-trigger.md) — POST-only trigger discipline (why admin/ is unversioned)
- [ADR-013](../adr/013-upstream-vs-reader-split.md) — Upstream vs Reader (why v1 handlers only touch `Registry.X.Get / List`)
- [ADR-014](../adr/014-scoring-config-as-upstream.md) — Scoring config as source-agnostic Upstream (why `/v1/leagues/{id}` returns scoring inline)
- `../go-web/examples/connect/` — canonical Connect wiring pattern
- `../service-cookbook/` — canonical service using the org's proto + Connect stack
- Issue #63 — proto scaffold + hand-authored OpenAPI, this branch
- Issue #64 — draft-companion backend requirements (future v1 additions)
