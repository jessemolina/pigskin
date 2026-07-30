package file

import "github.com/google/uuid"

// UUID namespace for file-source league keys. Deterministic UUIDv5
// over the namespace + source id — parallels the yahoo adapter's
// resolver shape so canonical identities stay stable across a
// file-authored league's lifetime.
var fileLeagueNamespace = uuid.NewSHA1(uuid.NameSpaceOID, []byte("pigskin/file/league"))

func resolveLeagueID(sourceKey string) uuid.UUID {
	return uuid.NewSHA1(fileLeagueNamespace, []byte(sourceKey))
}

// LeagueIDFor is the public accessor for the canonical UUID of a
// file-authored league with the given source key (typically the
// filename stem, e.g. "tacos" → configs/scoring/tacos.yaml). Consumers
// outside this package use it to look up the persisted League without
// carrying the resolver namespace themselves.
func LeagueIDFor(sourceKey string) uuid.UUID {
	return resolveLeagueID(sourceKey)
}
