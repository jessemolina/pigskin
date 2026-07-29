// Package fantasypros is a thin, source-anchored SDK for the FantasyPros
// Premium REST API (`api.fantasypros.com/public/v2/json/nfl/`).
//
// It composes go-web/http's outbound client middleware (rate limit,
// retry, timeout, tracing, logging) with API-key auth via a static
// `x-api-key` header. Every response body is returned as an endpoint-
// specific wire type; translation to pigskin's domain aggregates lives
// in internal/data/fantasypros (anti-corruption seam per ADR-002).
//
// # Model
//
// A [Client] is bound to a single FantasyPros account (one API key). It
// satisfies go-app's Client contract structurally — Name, Ready, Connect,
// Close, Target — so it participates in service lifecycle via
// app.Manager.AddClient(c). There is one method per API endpoint:
// [Client.GetPlayers], [Client.GetConsensusRankings],
// [Client.GetProjections], [Client.GetPlayerPoints].
//
// # Wire types are per-endpoint
//
// FantasyPros' JSON envelope and per-player field names drift across
// endpoints (ADR-012 §3 D7 — the /players row uses `player_id` +
// `sportsdata_player_id`; /consensus-rankings uses `player_id` +
// `sportsdata_id` + `player_yahoo_id` + `cbs_player_id`; /projections
// uses `fpid` + `mflid`). Rather than force a unified wire.Player, each
// endpoint file defines its own response envelope and row type
// (RankingsResponse / ProjectionsResponse / UniverseResponse /
// PointsResponse) plus their nested player types. Adapters translate.
//
// # String-shaped numeric fields
//
// Several rank fields on /consensus-rankings arrive as JSON strings
// (`rank_min`, `rank_max`, `rank_ave`, `rank_std`) while sibling fields
// (`rank_ecr`, `tier`) arrive as numbers. See [StringInt] and
// [StringFloat] for the coercion newtypes; [ParsePosRank] handles the
// compound `pos_rank` field ("QB1" → position + numeric rank).
//
// # Fixture-driven parser tests
//
// Response fixtures live under pkg/fantasypros/testdata/*.json —
// gitignored, replayable via testdata/README.md. Parser tests skip
// when a fixture is missing so `go test` remains green in fresh
// checkouts before a capture is run.
//
// # Package Layout
//
//	pkg/fantasypros/
//	├── doc.go
//	├── config.go        Config struct passed to NewClient
//	├── client.go        Client type; NewClient; Connect/Close/Ready lifecycle
//	├── errors.go        Sentinel errors + APIError envelope
//	├── unmarshal.go     StringInt / StringFloat / ParsePosRank helpers
//	├── rankings.go      RankingsResponse + GetConsensusRankings
//	├── projections.go   ProjectionsResponse + GetProjections
//	├── players.go       UniverseResponse + GetPlayers
//	└── player_points.go PointsResponse + GetPlayerPoints
package fantasypros
