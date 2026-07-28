// Package season defines the Season aggregate root — the NFL year that
// scopes all mirrored aggregates.
//
// The aggregate has a single spine type: [Season]. Repository access is
// split into [Reader] / [Writer] / [ReadWriter] per ADR-003. Postgres is
// the sole implementer of [ReadWriter] in v0.1.0.
//
// Provenance: canonical. Unlike other aggregates, Season is asserted by
// pigskin (not synced from a source platform). New seasons are added by
// migration or operator tooling; the Reader/Writer interfaces exist for
// symmetry and future extension.
package season
