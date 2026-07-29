// Package biz is pigskin's orchestration layer — the seat where domain
// aggregates compose into use cases per ADR-002 and the boundary rules
// in docs/design/ontology.md.
//
// The spine type is [Registry]: it holds one *aggregate.Service per
// domain aggregate and hands them to callers that need to reach domain
// state. Cross-aggregate operations — sync from external sources
// (Phase 4), multi-source merges (ADR-007 §5), fantasy-point compute
// (ADR-010), and draft-prep queries (Phase 5) — live here as plain
// functions or on service structs that hold external Readers alongside
// the Registry.
//
// # Layer discipline
//
// The biz layer sits between transport (internal/api/) and persistence
// (internal/data/), per rules/service/internal/internal.md:
//
//	api/  →  biz/  →  data/{postgres, source}/  →  domain/
//
// Biz imports the domain aggregates and, when orchestrating a sync,
// external Reader interfaces exposed by internal/data/{source}/. Biz
// never imports pkg/{source}/ wire packages directly — the adapter's
// Reader is the only surface it depends on.
//
// # File layout
//
//	doc.go        — this file
//	registry.go   — Registry composition seam
//	scoring.go    — ComputeFantasyPoints (calculate path, ADR-010)
//	merge.go      — MergePlayerWeekView (multi-source, ADR-007 §5)
//	sync.go       — SyncService (Phase 4; stub in v0.1.0)
//	draftprep.go  — quantitative operations (Phase 5; stub in v0.1.0)
//
// The package is deliberately flat. Sub-packaging by concern is an
// available refactor path (see plan Option B) if the file count or
// concern count grows past the current five.
package biz
