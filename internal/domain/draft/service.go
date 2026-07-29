package draft

import (
	"context"

	"github.com/google/uuid"
)

// Service is Draft's in-package operation surface. It holds a [ReadWriter]
// and exposes the aggregate's local vocabulary to callers in internal/biz/.
// Domain rules — status transitions, pick-number invariants, auction-cost
// validity — accrete here as the aggregate matures. In v0.1.0 it is a
// thin pass-through.
type Service struct {
	repo ReadWriter
}

// NewService constructs a Draft Service backed by the supplied ReadWriter
// (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the Draft with the given canonical UUID; the read is
// transactional across the Draft root and its ordered Picks.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Draft, error) {
	return s.repo.Get(ctx, id)
}

// GetByLeagueID returns the (single) Draft for the given League. One
// Draft per League by identity.
func (s *Service) GetByLeagueID(ctx context.Context, leagueID uuid.UUID) (*Draft, error) {
	return s.repo.GetByLeagueID(ctx, leagueID)
}

// Save persists the Draft aggregate — root plus ordered Picks — in a
// single transaction.
func (s *Service) Save(ctx context.Context, d *Draft) error {
	return s.repo.Save(ctx, d)
}
