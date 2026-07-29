package playerlisting

import "context"

// Service is PlayerListing's in-package operation surface. It holds a
// [ReadWriter] and exposes the aggregate's local vocabulary to callers in
// internal/biz/. Domain rules — availability transitions, on-team
// invariants — accrete here as the aggregate matures. In v0.1.0 it is a
// thin pass-through.
type Service struct {
	repo ReadWriter
}

// NewService constructs a PlayerListing Service backed by the supplied
// ReadWriter (postgres in v0.1.0).
func NewService(repo ReadWriter) *Service {
	return &Service{repo: repo}
}

// List returns PlayerListings matching the supplied Filter. Draft-day
// callers pass LeagueID + Availability + MaxRank; league-only callers
// pass LeagueID alone.
func (s *Service) List(ctx context.Context, filter Filter) ([]*PlayerListing, error) {
	return s.repo.List(ctx, filter)
}

// Save upserts a single PlayerListing.
func (s *Service) Save(ctx context.Context, pl *PlayerListing) error {
	return s.repo.Save(ctx, pl)
}

// SaveBatch upserts many PlayerListings — used by full-league syncs.
func (s *Service) SaveBatch(ctx context.Context, pls []*PlayerListing) error {
	return s.repo.SaveBatch(ctx, pls)
}
