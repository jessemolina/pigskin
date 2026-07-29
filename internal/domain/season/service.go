package season

import "context"

// Service is Season's in-package operation surface. It holds a [ReadWriter]
// and exposes the aggregate's local vocabulary to callers in internal/biz/.
// Domain rules — invariants, assertions, transformations — accrete here
// as the aggregate matures. In v0.1.0 it is a thin pass-through: Season
// is canonical (asserted by migration) and carries no cross-attribute
// rules yet.
type Service struct {
	repo ReadWriter
}

// NewService constructs a Season Service backed by the supplied ReadWriter
// (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the Season for the given four-digit year.
func (s *Service) Get(ctx context.Context, id int) (*Season, error) {
	return s.repo.Get(ctx, id)
}

// GetCurrent returns the Season with IsCurrent=true. At most one exists
// (enforced by a partial unique index).
func (s *Service) GetCurrent(ctx context.Context) (*Season, error) {
	return s.repo.GetCurrent(ctx)
}

// List returns every stored Season in no guaranteed order.
func (s *Service) List(ctx context.Context) ([]*Season, error) {
	return s.repo.List(ctx)
}

// Save upserts the Season.
func (s *Service) Save(ctx context.Context, ss *Season) error {
	return s.repo.Save(ctx, ss)
}
