// Package analytics provides pure numeric primitives over slices.
//
// The package is source-neutral: functions take []float64 with no
// dependency on pigskin domain types, and no I/O. Any layer above
// may import analytics — biz consumes it today for draftprep
// aggregation, but nothing in analytics knows about players,
// leagues, or sources.
//
// Two concerns live here:
//
//   - Descriptive statistics — Sum, Mean, StdDev over []float64
//   - Distribution shape — Deltas + Breaks for detecting gaps in
//     ordered sequences (tier-cliff detection at query time)
//
// Empty and single-element inputs return zero values or nil rather
// than panicking. Callers guard with len() when the empty-vs-zero
// distinction matters.
//
// # Package Layout
//
//	stats.go  — Sum, Mean, StdDev
//	gap.go    — Deltas, Breaks
package analytics
