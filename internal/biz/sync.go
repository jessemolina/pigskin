package biz

// SyncService orchestrates ingest from source-integration adapters into
// the canonical postgres store. Constructed with a Registry (for writes)
// and one Reader per source (for reads), it drives the two-step
// pattern:
//
//  1. Ask each Reader for its partial contribution to an aggregate.
//  2. Merge the partials (biz.MergePlayerWeekView etc.) and hand the
//     merged aggregate to the Registry's Service Save.
//
// Phase 4 (FantasyPros) populates this file with concrete methods:
//
//	func (s *SyncService) SyncPlayer(ctx context.Context, season int) error
//	func (s *SyncService) SyncPlayerWeekView(ctx context.Context, season, week int, format playerweekview.ScoringFormat) error
//
// In v0.1.0 the file is a stub — the shape exists (Registry + external
// Reader constructor-injection pattern), no methods yet.
type SyncService struct {
	registry *Registry
	// External Readers are constructor-injected here as Phase 4+
	// adapters land. Empty in v0.1.0.
}

// NewSyncService constructs a SyncService against the given Registry.
// Phase 4 will extend the constructor to accept per-source Readers.
func NewSyncService(r *Registry) *SyncService {
	return &SyncService{registry: r}
}
