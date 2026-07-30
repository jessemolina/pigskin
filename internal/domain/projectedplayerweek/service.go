package projectedplayerweek

import "context"

// Service is ProjectedPlayerWeek's in-package operation surface. It
// holds a [ReadWriter] and exposes the aggregate's local vocabulary to
// callers in internal/biz/. Thin pass-through in v0.1.0; validation and
// per-position semantics accrete here as the aggregate matures.
type Service struct {
	repo ReadWriter
}

// NewService constructs a ProjectedPlayerWeek Service backed by the
// supplied ReadWriter (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the ProjectedPlayerWeek row with the given composite key.
func (s *Service) Get(ctx context.Context, k Key) (*ProjectedPlayerWeek, error) {
	return s.repo.Get(ctx, k)
}

// List returns rows matching the supplied Filter.
func (s *Service) List(ctx context.Context, filter Filter) ([]*ProjectedPlayerWeek, error) {
	return s.repo.List(ctx, filter)
}

// Save upserts a single ProjectedPlayerWeek row.
func (s *Service) Save(ctx context.Context, v *ProjectedPlayerWeek) error {
	return s.repo.Save(ctx, v)
}

// SaveBatch upserts many rows — used by full-week syncs against
// FantasyPros projections.
func (s *Service) SaveBatch(ctx context.Context, vs []*ProjectedPlayerWeek) error {
	return s.repo.SaveBatch(ctx, vs)
}
