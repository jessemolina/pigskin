package league

import (
	"context"

	"github.com/google/uuid"
)

// Service is League's in-package operation surface. It holds a [ReadWriter]
// and exposes the aggregate's local vocabulary to callers in internal/biz/.
// Domain rules — settings validation, roster-slot invariants, draft-status
// transitions — accrete here as the aggregate matures. In v0.1.0 it is a
// thin pass-through.
type Service struct {
	repo ReadWriter
}

// NewService constructs a League Service backed by the supplied ReadWriter
// (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the League with the given canonical UUID; the read is
// transactional across the League root, its Teams, and its LeagueSettings.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*League, error) {
	return s.repo.Get(ctx, id)
}

// List returns Leagues in the given Season in no guaranteed order.
func (s *Service) List(ctx context.Context, seasonID int) ([]*League, error) {
	return s.repo.List(ctx, seasonID)
}

// Save persists the League aggregate — root plus embedded Teams and
// LeagueSettings — in a single transaction.
func (s *Service) Save(ctx context.Context, l *League) error {
	return s.repo.Save(ctx, l)
}

// SaveBatch persists many Leagues in a single transaction — used by
// SyncService for whole-source ingest passes.
func (s *Service) SaveBatch(ctx context.Context, ls []*League) error {
	return s.repo.SaveBatch(ctx, ls)
}
