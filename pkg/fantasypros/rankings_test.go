package fantasypros

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// loadFixture reads a testdata/ file and skips the test if it's missing —
// fixtures are gitignored per pkg/fantasypros/testdata/README.md, so a
// fresh checkout has none until the operator runs the recipe.
func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("testdata", name)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			t.Skipf("fixture missing (regenerate via testdata/README.md): %s", path)
		}
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func TestUnmarshalRankings_OverallPool(t *testing.T) {
	data := loadFixture(t, "rankings-week0-ppr.json")

	var resp RankingsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if resp.Sport != "NFL" {
		t.Errorf("Sport = %q, want NFL", resp.Sport)
	}
	if resp.PositionID != "OP" {
		t.Errorf("PositionID = %q, want OP", resp.PositionID)
	}
	if resp.Scoring != "PPR" {
		t.Errorf("Scoring = %q, want PPR", resp.Scoring)
	}
	if resp.TotalExperts == 0 {
		t.Error("TotalExperts is zero")
	}
	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}

	// Verify the string-shaped numeric fields decoded correctly. The
	// #1 overall in the 2026-07-29 fixture is Josh Allen.
	p := resp.Players[0]
	if p.PlayerID == 0 {
		t.Error("PlayerID missing")
	}
	if p.PlayerName == "" {
		t.Error("PlayerName missing")
	}
	if p.RankECR != 1 {
		t.Errorf("RankECR = %v, want 1", p.RankECR)
	}
	if p.RankMin < 1 {
		t.Errorf("RankMin = %v, expected >= 1", p.RankMin)
	}
	if p.RankAve <= 0 {
		t.Errorf("RankAve = %v, expected > 0", p.RankAve)
	}
	if p.RankStd <= 0 {
		t.Errorf("RankStd = %v, expected > 0", p.RankStd)
	}
	if p.Tier < 1 {
		t.Errorf("Tier = %v, expected >= 1", p.Tier)
	}
	if p.PosRank == "" {
		t.Error("PosRank missing")
	}

	// Cross-source id bootstrap — this is the D4 finding. Every row in
	// the overall pool should carry Yahoo + CBS + SportRadar aliases.
	if p.PlayerYahooID == "" {
		t.Error("PlayerYahooID missing — D4 bootstrap broken?")
	}
	if p.CBSPlayerID == "" {
		t.Error("CBSPlayerID missing")
	}
	if p.SportsdataID == "" {
		t.Error("SportsdataID missing")
	}
}

func TestUnmarshalRankings_DST(t *testing.T) {
	data := loadFixture(t, "rankings-week0-ppr-DST.json")

	var resp RankingsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if resp.PositionID != "DST" {
		t.Errorf("PositionID = %q, want DST", resp.PositionID)
	}
	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}
	for i, p := range resp.Players {
		if p.PlayerPositionID != "DST" {
			t.Errorf("players[%d].PlayerPositionID = %q, want DST", i, p.PlayerPositionID)
		}
	}
}
