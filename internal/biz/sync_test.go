package biz

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/league"
	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// fakeLeagueUpstream implements league.Upstream. Records the last
// seasonID it received for assertion.
type fakeLeagueUpstream struct {
	rows         []*league.League
	err          error
	lastSeasonID int
}

func (f *fakeLeagueUpstream) List(_ context.Context, seasonID int) ([]*league.League, error) {
	f.lastSeasonID = seasonID
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

// stubLeagueReadWriter captures SaveBatch calls without a real DB.
type stubLeagueReadWriter struct {
	saved []*league.League
}

func (s *stubLeagueReadWriter) Get(context.Context, uuid.UUID) (*league.League, error) {
	return nil, errors.New("stub: Get not used")
}
func (s *stubLeagueReadWriter) List(context.Context, int) ([]*league.League, error) {
	return nil, errors.New("stub: List not used")
}
func (s *stubLeagueReadWriter) Save(context.Context, *league.League) error {
	return errors.New("stub: Save not used")
}
func (s *stubLeagueReadWriter) SaveBatch(_ context.Context, lgs []*league.League) error {
	s.saved = append(s.saved, lgs...)
	return nil
}

// fakePlayerUpstream implements player.Upstream with in-memory canned
// data. Records the last Filter it received so tests can assert on it.
type fakePlayerUpstream struct {
	rows       []*player.Player
	err        error
	lastFilter player.Filter
}

func (f *fakePlayerUpstream) List(_ context.Context, filter player.Filter) ([]*player.Player, error) {
	f.lastFilter = filter
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

// fakeViewUpstream implements playerweekview.Upstream.
type fakeViewUpstream struct {
	rows       []*playerweekview.PlayerWeekView
	err        error
	lastFilter playerweekview.Filter
}

func (f *fakeViewUpstream) List(_ context.Context, filter playerweekview.Filter) ([]*playerweekview.PlayerWeekView, error) {
	f.lastFilter = filter
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

// stubPlayerReadWriter captures SaveBatch calls without touching a real
// database.
type stubPlayerReadWriter struct {
	saved []*player.Player
}

func (s *stubPlayerReadWriter) Get(context.Context, uuid.UUID) (*player.Player, error) {
	return nil, errors.New("stub: Get not used")
}
func (s *stubPlayerReadWriter) List(context.Context, player.Filter) ([]*player.Player, error) {
	return nil, errors.New("stub: List not used")
}
func (s *stubPlayerReadWriter) Save(context.Context, *player.Player) error {
	return errors.New("stub: Save not used")
}
func (s *stubPlayerReadWriter) SaveBatch(_ context.Context, ps []*player.Player) error {
	s.saved = append(s.saved, ps...)
	return nil
}

// stubViewReadWriter captures SaveBatch for PlayerWeekView.
type stubViewReadWriter struct {
	saved []*playerweekview.PlayerWeekView
}

func (s *stubViewReadWriter) Get(context.Context, playerweekview.Key) (*playerweekview.PlayerWeekView, error) {
	return nil, errors.New("stub: Get not used")
}
func (s *stubViewReadWriter) List(context.Context, playerweekview.Filter) ([]*playerweekview.PlayerWeekView, error) {
	return nil, errors.New("stub: List not used")
}
func (s *stubViewReadWriter) Save(context.Context, *playerweekview.PlayerWeekView) error {
	return errors.New("stub: Save not used")
}
func (s *stubViewReadWriter) SaveBatch(_ context.Context, vs []*playerweekview.PlayerWeekView) error {
	s.saved = append(s.saved, vs...)
	return nil
}

// registryForTest wraps stub services around the stub ReadWriters.
// leagueRW may be nil for tests that don't touch the League service.
func registryForTest(ps *stubPlayerReadWriter, vs *stubViewReadWriter, leagueRW *stubLeagueReadWriter) *Registry {
	var leagueSvc *league.Service
	if leagueRW != nil {
		leagueSvc = league.NewService(leagueRW)
	}
	return NewRegistry(
		nil, // season — unused in the sync tests
		player.NewService(ps),
		leagueSvc,
		nil, nil,
		playerweekview.NewService(vs),
		nil, // playerweekstat — unused
		nil, // projectedplayerweek — unused
	)
}

func TestSyncPlayer_HappyPath(t *testing.T) {
	up := &fakePlayerUpstream{rows: []*player.Player{
		{ID: uuid.New(), FullName: "A", Position: player.PositionQB},
		{ID: uuid.New(), FullName: "B", Position: player.PositionRB},
		{ID: uuid.New(), FullName: "C", Position: player.PositionWR},
	}}
	writer := &stubPlayerReadWriter{}
	svc := NewSyncService(registryForTest(writer, &stubViewReadWriter{}, nil), nil, up, &fakeViewUpstream{}, nil)

	got, err := svc.SyncPlayer(context.Background())
	if err != nil {
		t.Fatalf("SyncPlayer: %v", err)
	}
	if got != 3 {
		t.Errorf("count = %d, want 3", got)
	}
	if len(writer.saved) != 3 {
		t.Errorf("SaveBatch received %d rows, want 3", len(writer.saved))
	}
}

func TestSyncPlayer_EmptyUpstream(t *testing.T) {
	up := &fakePlayerUpstream{rows: nil}
	writer := &stubPlayerReadWriter{}
	svc := NewSyncService(registryForTest(writer, &stubViewReadWriter{}, nil), nil, up, &fakeViewUpstream{}, nil)

	got, err := svc.SyncPlayer(context.Background())
	if err != nil {
		t.Fatalf("SyncPlayer: %v", err)
	}
	if got != 0 || len(writer.saved) != 0 {
		t.Errorf("expected no-op, got count=%d saved=%d", got, len(writer.saved))
	}
}

func TestSyncPlayer_UpstreamError(t *testing.T) {
	up := &fakePlayerUpstream{err: errors.New("boom")}
	writer := &stubPlayerReadWriter{}
	svc := NewSyncService(registryForTest(writer, &stubViewReadWriter{}, nil), nil, up, &fakeViewUpstream{}, nil)

	_, err := svc.SyncPlayer(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if len(writer.saved) != 0 {
		t.Errorf("SaveBatch should not run on error; got %d rows", len(writer.saved))
	}
}

func TestSyncPlayerWeekView_MergeIsDegenerateSingleSource(t *testing.T) {
	pid := uuid.New()
	up := &fakeViewUpstream{rows: []*playerweekview.PlayerWeekView{{
		SeasonID:      2026,
		Week:          0,
		PlayerID:      pid,
		ScoringFormat: playerweekview.ScoringPPR,
		RankECR:       1.0,
		ADP:           1.4,
	}}}
	writer := &stubViewReadWriter{}
	svc := NewSyncService(registryForTest(&stubPlayerReadWriter{}, writer, nil), nil, &fakePlayerUpstream{}, up, nil)

	got, err := svc.SyncPlayerWeekView(context.Background(), 2026, 0)
	if err != nil {
		t.Fatalf("SyncPlayerWeekView: %v", err)
	}
	if got != 1 || len(writer.saved) != 1 {
		t.Errorf("count = %d, saved = %d, want 1/1", got, len(writer.saved))
	}
	if up.lastFilter.SeasonID != 2026 || up.lastFilter.Week != 0 {
		t.Errorf("filter propagation: %+v", up.lastFilter)
	}
	got1 := writer.saved[0]
	if got1.PlayerID != pid || got1.RankECR != 1.0 || got1.ADP != 1.4 {
		t.Errorf("merged view lost fields: %+v", got1)
	}
}

func TestSyncAll_HappyPath(t *testing.T) {
	pid := uuid.New()
	lgID := uuid.New()
	leagueUp := &fakeLeagueUpstream{rows: []*league.League{
		{ID: lgID, SeasonID: 2026, Name: "Test League", NumTeams: 12},
	}}
	playerUp := &fakePlayerUpstream{rows: []*player.Player{
		{ID: pid, FullName: "Josh Allen", Position: player.PositionQB},
	}}
	viewUp := &fakeViewUpstream{rows: []*playerweekview.PlayerWeekView{{
		SeasonID: 2026, Week: 0, PlayerID: pid, ScoringFormat: playerweekview.ScoringPPR, RankECR: 1,
	}}}
	pw := &stubPlayerReadWriter{}
	vw := &stubViewReadWriter{}
	lw := &stubLeagueReadWriter{}
	svc := NewSyncService(registryForTest(pw, vw, lw), leagueUp, playerUp, viewUp, nil)

	res, err := svc.SyncAll(context.Background(), 2026, 0)
	if err != nil {
		t.Fatalf("SyncAll: %v", err)
	}
	if res.Leagues != 1 || res.Players != 1 || res.PlayerWeekViews != 1 {
		t.Errorf("result: %+v", res)
	}
	if res.Duration <= 0 {
		t.Errorf("Duration = %v, expected positive", res.Duration)
	}
	if leagueUp.lastSeasonID != 2026 {
		t.Errorf("league upstream got seasonID=%d, want 2026", leagueUp.lastSeasonID)
	}
}

func TestSyncLeagues_HappyPath(t *testing.T) {
	up := &fakeLeagueUpstream{rows: []*league.League{
		{ID: uuid.New(), SeasonID: 2026, Name: "L1", NumTeams: 12},
		{ID: uuid.New(), SeasonID: 2026, Name: "L2", NumTeams: 10},
	}}
	lw := &stubLeagueReadWriter{}
	svc := NewSyncService(
		registryForTest(&stubPlayerReadWriter{}, &stubViewReadWriter{}, lw),
		up, &fakePlayerUpstream{}, &fakeViewUpstream{}, nil,
	)

	got, err := svc.SyncLeagues(context.Background(), 2026)
	if err != nil {
		t.Fatalf("SyncLeagues: %v", err)
	}
	if got != 2 || len(lw.saved) != 2 {
		t.Errorf("count=%d saved=%d, want 2/2", got, len(lw.saved))
	}
}

func TestSyncLeagues_NilUpstream(t *testing.T) {
	// v0.1.0 deployments without a file adapter still work — SyncLeagues
	// becomes a no-op rather than a hard failure.
	svc := NewSyncService(
		registryForTest(&stubPlayerReadWriter{}, &stubViewReadWriter{}, nil),
		nil, &fakePlayerUpstream{}, &fakeViewUpstream{}, nil,
	)

	got, err := svc.SyncLeagues(context.Background(), 2026)
	if err != nil {
		t.Fatalf("SyncLeagues nil upstream: %v", err)
	}
	if got != 0 {
		t.Errorf("nil upstream count = %d, want 0", got)
	}
}

func TestSyncLeagues_UpstreamError(t *testing.T) {
	up := &fakeLeagueUpstream{err: errors.New("boom")}
	lw := &stubLeagueReadWriter{}
	svc := NewSyncService(
		registryForTest(&stubPlayerReadWriter{}, &stubViewReadWriter{}, lw),
		up, &fakePlayerUpstream{}, &fakeViewUpstream{}, nil,
	)

	if _, err := svc.SyncLeagues(context.Background(), 2026); err == nil {
		t.Fatal("expected error, got nil")
	}
	if len(lw.saved) != 0 {
		t.Errorf("SaveBatch ran on error; got %d rows", len(lw.saved))
	}
}
