package player

import (
	"context"

	"github.com/google/uuid"
)

// Service is Player's in-package operation surface. It holds a [ReadWriter]
// and exposes the aggregate's local vocabulary to callers in internal/biz/.
// Domain rules — invariants, transformations, cross-attribute checks —
// accrete here as the aggregate matures. In v0.1.0 it is a thin
// pass-through.
type Service struct {
	repo ReadWriter
}

// NewService constructs a Player Service backed by the supplied ReadWriter
// (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// Get returns the Player with the given canonical UUID.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Player, error) {
	return s.repo.Get(ctx, id)
}

// List returns Players matching the supplied Filter.
func (s *Service) List(ctx context.Context, filter Filter) ([]*Player, error) {
	return s.repo.List(ctx, filter)
}

// Save upserts a single Player.
func (s *Service) Save(ctx context.Context, p *Player) error {
	return s.repo.Save(ctx, p)
}

// SaveBatch upserts many Players in one shot — used by full-source syncs.
func (s *Service) SaveBatch(ctx context.Context, ps []*Player) error {
	return s.repo.SaveBatch(ctx, ps)
}
