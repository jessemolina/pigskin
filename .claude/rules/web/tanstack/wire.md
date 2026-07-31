---
paths:
  - "**/src/lib/rpc/**/*.ts"
  - "**/src/lib/connect.ts"
  - "**/src/gen/**/*.ts"
  - "**/buf.gen.yaml"
---

# Wire — Connect RPC codegen + client (pigskin local)

> **Supersedes `dot-claude/rules/web/*` for the pigskin `web/app/` workspace.**
> Graduation criteria: `.claude/rules/web/tanstack/graduation.md`.

Rules for how pigskin's frontend consumes the v1 Connect surface.

## Codegen — one buf config, two output trees

Proto is the source of truth. Backend and frontend generate from the
same `.proto` files via **one `buf.gen.yaml`** at repo root. Two
rules follow:

- Frontend and backend regenerate together via a single
  `task generate:proto` — never separately
- The proto file itself is the contract; TypeScript and Go must not
  drift

Reference: `pigskin/buf.gen.yaml` — three plugins (Go, Connect-Go,
protoc-gen-es) in one file; `Taskfile.yml` `generate:proto` target
emits Go + TS in one shot.

### buf.gen.yaml shape

TypeScript plugin block:

```yaml
- local:
    - node
    - web/app/node_modules/@bufbuild/protoc-gen-es/bin/protoc-gen-es
  out: web/app/src/gen
  opt:
    - target=ts
    - import_extension=js
```

- The `local: [node, path]` form lets buf invoke the pnpm-installed
  plugin binary directly. No `PATH` mutation needed.
- `import_extension=js` MUST be set. ESM resolution needs the `.js`
  suffix in emitted imports even for TypeScript sources.
- `@connectrpc/protoc-gen-connect-es` is **DEPRECATED** in
  connect-web v2. Use `@bufbuild/protoc-gen-es` alone — it emits both
  message classes AND service descriptors in one file. pigskin's
  package.json omits the deprecated plugin.

### Committed vs gitignored

- `web/app/src/gen/**/*.ts` — **committed.** Mirrors the Go side
  (which commits `pkg/pigskinv1/*.pb.go`). Consumers can type-check
  after `pnpm install` alone, with no proto toolchain.
- The output path is `src/gen/` not `src/lib/gen/`. See
  `tanstack.md` "Workspace Structure" for the rationale.

## Transport — same-origin via dev proxy, not CORS

Backend Connect servers ship no CORS middleware by design. The
frontend MUST use a Vite dev-server proxy that maps the RPC namespace
to the backend:

Reference: `web/app/vite.config.ts` `server.proxy` block, keyed on
`/pigskin.v1.` → `http://localhost:8081`.

```ts
server: {
  proxy: {
    "/pigskin.v1.": {
      target: process.env.PIGSKIN_CONNECT_URL ?? "http://localhost:8081",
      changeOrigin: true,
    },
  },
}
```

This gives the browser a same-origin API in dev. In production, the
SPA is served alongside the API behind whatever edge exists, so
same-origin holds there too.

Consequence: the transport `baseUrl` is ALWAYS `/`. Never plumb a
per-environment API URL into the client. See `web/app/src/lib/connect.ts`.

## Typed clients — one per service, at module load

Under connect-web v2, `createClient(ServiceDescriptor, transport)`
returns a fully-typed client. Export one client per service:

```ts
// web/app/src/lib/connect.ts
export const boardsClient = createClient(BoardsService, transport);
export const leaguesClient = createClient(LeaguesService, transport);
export const healthClient = createClient(HealthService, transport);
```

Consumers import the pre-built client, not the transport.
Constructing the transport per-call breaks the browser fetch
connection pool.

## No repository / mapper indirection (deliberate deviation)

`dot-claude/rules/web/src/features/api.md` mandates a repository +
mapper pattern:

```
features/{name}/api/
  repository.ts   # interface
  client.ts       # implementation
  mappers.ts      # DTO ↔ domain
```

pigskin skips this by design. Reasoning:

- The proto contract IS the domain type for read surfaces — no
  translation earns its keep. `BoardRow` from the generated TS is
  what the board table renders (see
  `web/app/src/components/board/board-table.tsx` imports).
- Mocking the transport in tests is equivalent to mocking a
  repository — the test cost is the same either way.
- Adopt the indirection when either (a) the wire shape and the UI
  shape genuinely diverge, or (b) two features share a repository
  under different semantics. Not before.

If a feature ever needs this indirection, the pattern lives under
`web/app/src/components/{feature}/` alongside the components that
consume it — not in a separate `features/` tree, until at least two
features share the shape.

## Loader shape

Route loaders MUST use the RPC client directly. Do not wrap in
TanStack Query for read-only fetches — the router already caches
per-navigation:

```ts
// web/app/src/routes/boards/$scope.tsx
loader: async ({ params }) => {
  const req = create(GetBoardRequestSchema, { scope: params.scope });
  return await boardsClient.getBoard(req);
},
```

TanStack Query enters when one of the following becomes true:

- Mutations with optimistic UI (Phase 3 — MockDraft `AddPick`)
- Cross-route cache invalidation (Phase 2 — admin sync triggers
  invalidating boards)
- Polling or streaming (Phase 4 — live-draft `WatchDraft`)

Phase-0 reads don't need it. Adding it prematurely creates a caching
layer with no invalidation policy — worse than no cache.

## Error handling — narrow on `ConnectError`, surface `rawMessage`

Loader errors flow to `errorComponent`. Narrow on `ConnectError`
and surface the backend's `rawMessage` verbatim:

```ts
// web/app/src/routes/boards/$scope.tsx describeError()
if (err instanceof ConnectError) {
  if (err.code === Code.NotFound) {
    return { title: `${scope} not synced`, body: err.rawMessage };
  }
  return { title: `Backend error (${err.code})`, body: err.rawMessage };
}
```

Backend Connect handlers on the pigskin standard write actionable
operator text (e.g., "league not synced — run POST /admin/sync/leagues
first"). Never rewrite or swallow it — the operator instruction is
often the answer.

## The `create()` helper

Message construction under protobuf-es v2 uses the `create()` helper
against the schema symbol:

```ts
import { create } from "@bufbuild/protobuf";
import { GetBoardRequestSchema } from "@/gen/pigskin/v1/pigskin_pb.js";

const req = create(GetBoardRequestSchema, { scope: "tacos" });
```

Do NOT construct request messages via `new GetBoardRequest(...)` — the
v2 API requires the schema-based factory. The generated types are
plain objects, not classes.
