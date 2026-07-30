package file

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestLeagueUpstream_List_LoadsCommittedConfigs is a smoke test over
// the real configs/scoring/*.yaml — proves the YAML schema parses and
// the domain values line up with the two league notes.
func TestLeagueUpstream_List_LoadsCommittedConfigs(t *testing.T) {
	// Walk up from this test file to the repo root's configs/scoring.
	dir := configsDir(t)
	u := NewLeagueUpstream(dir)

	got, err := u.List(context.Background(), 2026)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 leagues, got %d", len(got))
	}

	byKey := map[string]int{}
	for i, lg := range got {
		byKey[lg.Name] = i
	}
	tacosIdx, ok := byKey["Tacos & Cerveza"]
	if !ok {
		t.Fatalf("tacos league not loaded: %v", byKey)
	}
	fratasyIdx, ok := byKey["Fratasy League"]
	if !ok {
		t.Fatalf("fratasy league not loaded: %v", byKey)
	}

	tacos := got[tacosIdx]
	fratasy := got[fratasyIdx]

	// Spot-check the key scoring deltas — validates the YAML → domain
	// translation for both leagues without pinning every field.
	if tacos.Settings.Scoring.PointsPerPassTD != 6 {
		t.Errorf("tacos pass TD: want 6, got %v", tacos.Settings.Scoring.PointsPerPassTD)
	}
	if fratasy.Settings.Scoring.PointsPerPassTD != 4 {
		t.Errorf("fratasy pass TD: want 4, got %v", fratasy.Settings.Scoring.PointsPerPassTD)
	}
	if tacos.Settings.Scoring.PointsPerRushYard != 0.125 {
		t.Errorf("tacos rush yd: want 0.125, got %v", tacos.Settings.Scoring.PointsPerRushYard)
	}
	if fratasy.Settings.Scoring.PointsPerRushYard != 0.1 {
		t.Errorf("fratasy rush yd: want 0.1, got %v", fratasy.Settings.Scoring.PointsPerRushYard)
	}
	if len(tacos.Settings.Scoring.PointsPerRushBonus) != 1 || tacos.Settings.Scoring.PointsPerRushBonus[0].Threshold != 125 {
		t.Errorf("tacos rush bonus: want [{125, 3}], got %+v", tacos.Settings.Scoring.PointsPerRushBonus)
	}
	if len(fratasy.Settings.Scoring.PointsPerRushBonus) != 0 {
		t.Errorf("fratasy should have no rush bonus, got %+v", fratasy.Settings.Scoring.PointsPerRushBonus)
	}
	if len(tacos.Settings.Scoring.PointsAllowedBrackets) != 7 {
		t.Errorf("tacos points-allowed brackets: want 7, got %d", len(tacos.Settings.Scoring.PointsAllowedBrackets))
	}
}

// TestLeagueUpstream_List_FiltersSeason confirms the seasonID filter —
// a config authored for a different season is skipped, not returned.
func TestLeagueUpstream_List_FiltersSeason(t *testing.T) {
	dir := configsDir(t)
	u := NewLeagueUpstream(dir)

	got, err := u.List(context.Background(), 2099)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 leagues for season 2099, got %d", len(got))
	}
}

// TestLeagueUpstream_List_UnsupportedVersion confirms the loader fails
// loud on a schema version it does not recognize — silent misreads of
// authored config are worse than a startup failure.
func TestLeagueUpstream_List_UnsupportedVersion(t *testing.T) {
	dir := t.TempDir()
	badPath := filepath.Join(dir, "bad.yaml")
	body := []byte("version: 99\nleague_key: bad\nseason_id: 2026\n")
	if err := os.WriteFile(badPath, body, 0o600); err != nil {
		t.Fatalf("write bad config: %v", err)
	}

	u := NewLeagueUpstream(dir)
	if _, err := u.List(context.Background(), 2026); err == nil {
		t.Fatal("expected error for unsupported version, got nil")
	}
}

// configsDir walks up from the test binary's working directory to
// locate the repo's configs/scoring folder. Tests running from
// internal/data/file/ hit ../../../configs/scoring.
func configsDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	// From internal/data/file/, root is three levels up.
	root := filepath.Join(wd, "..", "..", "..")
	return filepath.Join(root, "configs", "scoring")
}
