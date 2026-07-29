package fantasypros

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalPlayers_Universe(t *testing.T) {
	data := loadFixture(t, "players.json")

	var resp UniverseResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if resp.Sport != "NFL" {
		t.Errorf("Sport = %q, want NFL", resp.Sport)
	}
	if resp.Tier == "" {
		t.Error("Tier missing")
	}
	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}

	// The fixture's first row is a DST (Arizona Cardinals per the 4b
	// sweep), so identity + positions + team must be present. No Yahoo
	// or CBS aliases here — D4.
	p := resp.Players[0]
	if p.PlayerID == 0 || p.PlayerName == "" {
		t.Errorf("identity missing: id=%d name=%q", p.PlayerID, p.PlayerName)
	}
	if p.PositionID == "" {
		t.Error("PositionID missing")
	}
	if len(p.Positions) == 0 {
		t.Error("Positions array empty")
	}
	if p.SportsdataID == "" {
		t.Error("SportsdataID missing (this endpoint uses sportsdata_player_id key)")
	}
}
