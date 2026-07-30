// Package file holds file-backed implementations of domain Upstream
// interfaces per ADR-013 — source adapters that read from committed
// repo files rather than external HTTP services.
//
// The spine type is [LeagueUpstream], satisfying [league.Upstream].
// It scans a configured directory for YAML documents matching the
// league scoring schema, parses each into a private wire type, and
// translates to [*league.League] partials with source-native keys
// resolved via [resolveLeagueID] / [resolveTeamID]. Downstream biz
// merges partials and persists through postgres — identical shape to
// Yahoo or ESPN under the ADR-013 sync flow.
//
// This adapter is the seed source for scoring configuration until
// platform-backed adapters (yahoo, espn) land under ADR-008. Once
// they do, the file adapter continues to serve leagues without a
// platform binding (obscure home leagues, hand-authored formats).
//
// # Import alias
//
// Wire types are private (lowercase); public surface is the
// LeagueUpstream constructor.
//
// # Coverage
//
//	league.go     — LeagueUpstream (configs/scoring/*.yaml → domain League)
//	resolvers.go  — UUID namespace for file-source keys
package file
