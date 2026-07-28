// Package playerlisting defines the PlayerListing aggregate root — a
// player as seen inside one league (draft rank, ADP, availability,
// projected points under this league's scoring).
//
// The spine type is [PlayerListing]. Value object [Availability] captures
// roster status; [Filter] shapes list queries (which are the primary
// access pattern for draft planning). Repository access splits into
// [Reader] / [Writer] / [ReadWriter] per ADR-003.
//
// Identity is composite ([PlayerListing.LeagueID], [PlayerListing.PlayerID]);
// no synthetic surrogate id. Modeled as its own aggregate — rather than
// an entity within League — because it is heavily queried as a top-level
// target ("give me the available WRs in league X ranked by ADP").
package playerlisting
