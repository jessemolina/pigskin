// Package draft defines the Draft aggregate root — the season-start
// selection event, one per league.
//
// The spine type is [Draft]. Entity [Pick] lives within the aggregate;
// value objects [Status] and [Type] carry lifecycle + format semantics.
// Repository access splits into [Reader] / [Writer] / [ReadWriter] per
// ADR-003.
//
// Identity ([Draft.ID], [Pick.TeamID], [Pick.PlayerID]) is a pigskin-owned
// synthetic UUID per ADR-007. Source-native keys are resolved by adapters
// via the alias tables and never surface in the domain.
package draft
