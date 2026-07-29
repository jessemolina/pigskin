package playerweekview

import "context"

// Service is PlayerWeekView's in-package operation surface. It holds a
// [ReadWriter] and exposes the aggregate's local vocabulary to callers
// in internal/biz/. Domain rules — week-range validation, format
// canonicalization, grade coercion — accrete here as the aggregate
// matures. In v0.1.0 it is a thin pass-through.
type Service struct {
	repo ReadWriter
}

// NewService constructs a PlayerWeekView Service backed by the supplied
// ReadWriter (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the PlayerWeekView row with the given composite key.
func (s *Service) Get(ctx context.Context, k Key) (*PlayerWeekView, error) {
	return s.repo.Get(ctx, k)
}

// List returns rows matching the supplied Filter. Draft-day callers
// pass (SeasonID=year, Week=0, ScoringFormat=ppr, MaxRankECR=200);
// week-over-week trend callers pass (PlayerID, ScoringFormat) alone.
func (s *Service) List(ctx context.Context, filter Filter) ([]*PlayerWeekView, error) {
	return s.repo.List(ctx, filter)
}

// Save upserts a single PlayerWeekView row. Biz calls Save after merging
// partial contributions from every source adapter for a given row.
func (s *Service) Save(ctx context.Context, v *PlayerWeekView) error {
	return s.repo.Save(ctx, v)
}

// SaveBatch upserts many rows — used by full-week syncs against
// FantasyPros consensus-rankings.
func (s *Service) SaveBatch(ctx context.Context, vs []*PlayerWeekView) error {
	return s.repo.SaveBatch(ctx, vs)
}
