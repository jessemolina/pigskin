package yahoo

import "github.com/google/uuid"

// The resolvers below are the seam described in ADR-007 §3 — the boundary
// where Yahoo's source-native keys become pigskin's canonical UUIDs.
//
// Current implementation is deterministic (UUIDv5 over the source id) so
// the adapter compiles and produces stable ids in isolation without
// requiring the alias tables to be populated. The Yahoo adapter is parked
// per ADR-008 pending Fantasy Sports API access approval, so functional
// correctness is not exercised.
//
// The next slice replaces these helpers with `player_source_ids` /
// `league_source_ids` lookups (get-or-create against a *sql.DB handle
// passed via the Reader constructor). The call sites in this package do
// not change.

var (
	yahooPlayerNamespace = uuid.NewSHA1(uuid.NameSpaceOID, []byte("pigskin/yahoo/player"))
	yahooLeagueNamespace = uuid.NewSHA1(uuid.NameSpaceOID, []byte("pigskin/yahoo/league"))
	yahooTeamNamespace   = uuid.NewSHA1(uuid.NameSpaceOID, []byte("pigskin/yahoo/team"))
)

func resolvePlayerID(sourceID string) uuid.UUID {
	return uuid.NewSHA1(yahooPlayerNamespace, []byte(sourceID))
}

func resolveLeagueID(sourceID string) uuid.UUID {
	return uuid.NewSHA1(yahooLeagueNamespace, []byte(sourceID))
}

func resolveTeamID(sourceID string) uuid.UUID {
	return uuid.NewSHA1(yahooTeamNamespace, []byte(sourceID))
}
