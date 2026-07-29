package fantasypros

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalPlayerPoints_RB(t *testing.T) {
	data := loadFixture(t, "player-points-2025-wk1-ppr-RB.json")

	var resp PointsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if resp.Season == "" {
		t.Error("Season missing")
	}
	if resp.Scoring != "PPR" {
		t.Errorf("Scoring = %q, want PPR", resp.Scoring)
	}
	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}

	p := resp.Players[0]
	if p.PlayerID == 0 || p.PlayerName == "" {
		t.Errorf("identity missing: id=%d name=%q", p.PlayerID, p.PlayerName)
	}
	if p.Games == 0 {
		t.Error("Games missing")
	}
	if len(p.Weeks) == 0 {
		t.Error("Weeks map empty")
	}

	// Weeks keys are strings, not ints (D5 — this is a per-week points
	// map, keyed on "1"/"2"/...).
	if _, ok := p.Weeks["1"]; !ok {
		t.Log("no week 1 entry in top player row — may be bye or DNP")
	}
}
