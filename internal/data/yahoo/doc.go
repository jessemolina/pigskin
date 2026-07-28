// Package yahoo holds the yahoo-backed implementations of the domain
// Reader interfaces (per ADR-002 anti-corruption seam and ADR-003
// reader/writer split).
//
// This package is the ONLY code that imports both pkg/yahoo (wire types +
// HTTP client) and internal/domain/... (target domain types). Translation
// from wire → domain lives inline in each per-aggregate file as private
// helpers (translatePlayer, translateLeague, etc.).
//
// # Import alias
//
// pkg/yahoo's package name is also "yahoo", so imports here alias it as
// "wire" to avoid collision:
//
//	import wire "github.com/jessemolina/pigskin/pkg/yahoo"
//
// # Coverage
//
//	player.go         — Player Reader (yahoo GetPlayers → domain Player)
//	league.go         — League Reader (yahoo GetLeague + GetLeagueSettings +
//	                    GetTeams → domain League with Teams + Settings)
//	playerlisting.go  — PlayerListing Reader (yahoo GetPlayers → domain
//	                    PlayerListing; per-league metrics projection)
//	draft.go          — Draft Reader (yahoo GetLeague + GetLeagueSettings +
//	                    GetDraftResults → domain Draft with Picks)
//
// Season has no yahoo Reader — Season is canonical, asserted by pigskin
// via migration or operator tooling, not synced from Yahoo.
//
// # Wire-shape caveats
//
// pkg/yahoo's wire types are a best-guess mirror of Yahoo's JSON shapes
// based on published documentation. Fine-tuning against real responses
// happens during Phase 4's integration test.
package yahoo
