// Package analytics is the graduation target for numeric primitives
// (rank, percentile, z-score, moving averages, ...) that are shared by
// two or more callers in internal/biz/.
//
// It is deliberately empty in v0.1.0: primitives live inline in biz
// functions until a second consumer surfaces. When that happens, the
// primitive moves here — one file per concern — and the biz callers
// import it. This keeps the shared surface honest: nothing lives in
// analytics without a proven cross-consumer need.
//
// The package is source-neutral and takes no dependencies on
// internal/. Any consumer of analytics MUST be free to depend on it
// (biz today; a future CLI or MCP server tomorrow).
package analytics
