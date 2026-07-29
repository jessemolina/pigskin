package biz

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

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
func registryForTest(ps *stubPlayerReadWriter, vs *stubViewReadWriter) *Registry {
	return NewRegistry(
		nil, // season — unused in the sync tests
		player.NewService(ps),
		nil, nil, nil,
		playerweekview.NewService(vs),
		nil, // playerweekstat — unused
	)
}

func TestSyncPlayer_HappyPath(t *testing.T) {
	up := &fakePlayerUpstream{rows: []*player.Player{
		{ID: uuid.New(), FullName: "A", Position: player.PositionQB},
		{ID: uuid.New(), FullName: "B", Position: player.PositionRB},
		{ID: uuid.New(), FullName: "C", Position: player.PositionWR},
	}}
	writer := &stubPlayerReadWriter{}
	svc := NewSyncService(registryForTest(writer, &stubViewReadWriter{}), up, &fakeViewUpstream{})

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
	svc := NewSyncService(registryForTest(writer, &stubViewReadWriter{}), up, &fakeViewUpstream{})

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
	svc := NewSyncService(registryForTest(writer, &stubViewReadWriter{}), up, &fakeViewUpstream{})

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
	svc := NewSyncService(registryForTest(&stubPlayerReadWriter{}, writer), &fakePlayerUpstream{}, up)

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
	playerUp := &fakePlayerUpstream{rows: []*player.Player{
		{ID: pid, FullName: "Josh Allen", Position: player.PositionQB},
	}}
	viewUp := &fakeViewUpstream{rows: []*playerweekview.PlayerWeekView{{
		SeasonID: 2026, Week: 0, PlayerID: pid, ScoringFormat: playerweekview.ScoringPPR, RankECR: 1,
	}}}
	pw := &stubPlayerReadWriter{}
	vw := &stubViewReadWriter{}
	svc := NewSyncService(registryForTest(pw, vw), playerUp, viewUp)

	res, err := svc.SyncAll(context.Background(), 2026, 0)
	if err != nil {
		t.Fatalf("SyncAll: %v", err)
	}
	if res.Players != 1 || res.PlayerWeekViews != 1 {
		t.Errorf("result: %+v", res)
	}
	if res.Duration <= 0 {
		t.Errorf("Duration = %v, expected positive", res.Duration)
	}
}
