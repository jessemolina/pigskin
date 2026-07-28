// Package playerlisting defines the PlayerListing aggregate root — a
// player as seen inside one league (per-league rank, availability,
// projected points under this league's scoring).
//
// The spine type is [PlayerListing]. Value object [Availability] captures
// roster status; [Filter] shapes list queries (which are the primary
// access pattern for draft planning). Repository access splits into
// [Reader] / [Writer] / [ReadWriter] per ADR-003.
//
// Identity is composite ([PlayerListing.LeagueID], [PlayerListing.PlayerID])
// — both canonical UUIDs. Modeled as its own aggregate because it is
// heavily queried as a top-level target ("give me the available WRs in
// league X ranked by ADP"). Cross-league consensus (public ADP, expert
// rank, projected points sourced independently of a league) lives on the
// separate DraftProfile aggregate per ADR-007 §6.
package playerlisting
