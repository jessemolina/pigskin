package playerweekstat

import "context"

// Service is PlayerWeekStat's in-package operation surface. It holds a
// [ReadWriter] and exposes the aggregate's local vocabulary to callers
// in internal/biz/. Domain rules — week-range validation, position
// coherence checks — accrete here as the aggregate matures. In v0.1.0
// it is a thin pass-through.
type Service struct {
	repo ReadWriter
}

// NewService constructs a PlayerWeekStat Service backed by the supplied
// ReadWriter (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the PlayerWeekStat row with the given composite key.
func (s *Service) Get(ctx context.Context, k Key) (*PlayerWeekStat, error) {
	return s.repo.Get(ctx, k)
}

// List returns rows matching the supplied Filter.
func (s *Service) List(ctx context.Context, filter Filter) ([]*PlayerWeekStat, error) {
	return s.repo.List(ctx, filter)
}

// Save upserts a single PlayerWeekStat row.
func (s *Service) Save(ctx context.Context, ss *PlayerWeekStat) error {
	return s.repo.Save(ctx, ss)
}

// SaveBatch upserts many rows — used by full-week syncs against
// FantasyPros /player-points.
func (s *Service) SaveBatch(ctx context.Context, sss []*PlayerWeekStat) error {
	return s.repo.SaveBatch(ctx, sss)
}
