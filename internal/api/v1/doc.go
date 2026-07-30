// Package v1 implements pigskin's v1 API as ConnectRPC handlers over
// the biz Registry — reads flow through Registry.League.{List,Get},
// Registry.PlayerWeekView.List, biz.BuildBoard.
//
// The spine construct is [Api], which composes per-service handlers
// into a single [connect.Service] via [Api.Service]. Wired in
// cmd/pigskin/main.go against a [connect.Server] (framework:
// github.com/mentaurolabs/go-web/connect) on its own port —
// PIGSKIN_CONNECT_PORT, default 8081. Admin endpoints continue on the
// REST server (PIGSKIN_REST_PORT, default 8080) per ADR-004.
//
// # Contract
//
// Wire types + service definitions live in api/pigskin/v1/*.proto
// (source of truth); generated Go bindings live in
// pkg/pigskinv1/{pigskin.pb.go, pigskinv1connect/pigskin.connect.go}.
// Regenerate via `task generate`.
//
// # URL shape
//
// Connect-native: POST /pigskin.v1.{Service}/{Method}. Consumers use
// typed Connect clients (connect-go, connect-swift, connect-kotlin,
// @connectrpc/connect-web) or POST JSON directly for ad-hoc use. No
// REST transcoding; no google.api.http annotations.
//
// # Layer discipline
//
// v1 handlers import biz only — they never touch internal/data or
// internal/domain repositories directly. Reads always go through the
// canonical-store Registry per ADR-013. Source Upstreams are the
// sync-side concern; v1 sees only what has been synced.
//
// # Package Layout
//
//	doc.go       — this file
//	v1.go        — Api composition (mounts three handlers on one mux)
//	errors.go    — domain error → Connect code mapping
//	healthz.go   — HealthService (liveness signal)
//	leagues.go   — LeaguesService (list + get; domain ↔ proto translators)
//	boards.go    — BoardsService (get board; wire ↔ biz.BoardOptions)
package v1
