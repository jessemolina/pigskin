// Package draft defines the Draft aggregate root — the season-start
// selection event, one per league.
//
// The spine type is [Draft]. Entity [Pick] lives within the aggregate;
// value objects [Status] and [Type] carry lifecycle + format semantics.
// Repository access splits into [Reader] / [Writer] / [ReadWriter] per
// ADR-003.
//
// Identity is source-anchored: [Draft.ID] equals [Draft.LeagueID] for
// v0.1.0 (Yahoo's 1:1 draft↔league mapping). If a future source
// exposes multiple drafts per league, the equality relaxes without
// requiring a domain-level rename.
package draft
