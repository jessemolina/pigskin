// Package yahoo is a thin, source-anchored SDK for Yahoo Fantasy Sports API v2.
//
// It composes go-auth/oauth2 (bearer token acquisition, refresh, persistence)
// with go-web/http (rate limit, retry, timeout, tracing, logging) via the
// upstream [WithOAuth2] bridge (MentauroLabs/go-web#30, shipped in
// v0.4.0-alpha.4).
//
// # Model
//
// A [Client] is bound to a single Yahoo tenant (one FileStore path, one set
// of OAuth 2.0 credentials). It satisfies go-app's Client contract
// structurally: Name, Ready, Connect, Close, Target — so it participates in
// service lifecycle via app.Manager.AddClient(c).
//
// # Strict readiness
//
// Connect() fails if no token is available at Config.TokenPath. Operators
// must run `pigskin-auth yahoo` (a sibling binary) to bootstrap the token
// file before starting the service. This is intentional for v0.1.0 — silent
// not-ready states hide bootstrap mistakes.
//
// # Wire types are Yahoo-shaped
//
// Types in this package mirror Yahoo's JSON envelope. Translation to the
// pigskin domain aggregates lives in internal/data/yahoo (anti-corruption
// seam per ADR-002). Callers of this package receive Yahoo-shaped structs
// and are expected to do the mapping themselves.
//
// # Package layout
//
//	pkg/yahoo/
//	├── doc.go
//	├── config.go       Config struct passed to NewClient
//	├── client.go       Client type; NewClient; Connect/Close/Ready lifecycle
//	├── types.go        Yahoo wire types (League, Team, Player, DraftResult)
//	├── errors.go       Yahoo error envelope + typed errors
//	├── unwrapper.go    numbered-key JSON extractor for Yahoo's array shape
//	├── pagination.go   start/count cursor helper
//	├── leagues.go      GetLeague, GetLeagueSettings
//	├── players.go      GetPlayers (with position/status filters)
//	└── drafts.go       GetDraftResults
package yahoo
