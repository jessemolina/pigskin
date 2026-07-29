package biz

// Draft-prep quantitative operations live here. All pure functions over
// []*playerweekview.PlayerWeekView — no I/O, no receivers, no state —
// so they compose freely at query time.
//
// Phase 5 populates this file per the plan's ordered function list:
//
//	FilterByPositions, SortByRankECR, SortByADP,
//	GroupByTier, GroupByPosition,
//	ValueOverReplacement, TierBreakGaps, PositionalScarcity,
//	UnderValuedByADP, OverValuedByADP
//
// Primitives that end up shared by two or more of these graduate to
// pkg/analytics/ (Rank, Percentile, etc.). In v0.1.0 the file is a
// stub — no functions yet — so Phase 5 is additive rather than
// restructuring.
