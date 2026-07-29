package fantasypros

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalProjections_QB(t *testing.T) {
	data := loadFixture(t, "projections-week0-ppr-QB.json")

	var resp ProjectionsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}
	p := resp.Players[0]
	if p.FPID == 0 || p.Name == "" {
		t.Errorf("identity missing: fpid=%d name=%q", p.FPID, p.Name)
	}
	// All three format's points populated on every row (D6).
	if p.Stats.Points == 0 || p.Stats.PointsPPR == 0 || p.Stats.PointsHalf == 0 {
		t.Errorf("points not fully populated: %+v", p.Stats)
	}
	// QB rows carry passing stats.
	if p.Stats.PassYds == 0 || p.Stats.PassTds == 0 {
		t.Errorf("passing stats missing: yds=%v tds=%v", p.Stats.PassYds, p.Stats.PassTds)
	}
}

func TestUnmarshalProjections_RB(t *testing.T) {
	data := loadFixture(t, "projections-week0-ppr-RB.json")

	var resp ProjectionsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}
	p := resp.Players[0]
	// RB rows carry rushing + receiving.
	if p.Stats.RushYds == 0 {
		t.Error("RushYds missing on RB row")
	}
	if p.Stats.RecRec == 0 && p.Stats.RecYds == 0 {
		t.Error("receiving stats missing on RB row (expected some)")
	}
}

func TestUnmarshalProjections_DST(t *testing.T) {
	data := loadFixture(t, "projections-week0-ppr-DST.json")

	var resp ProjectionsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}
	p := resp.Players[0]
	// DST rows carry the def_* fields. The def_pa_a..g bucket series
	// often projects to zero at the top row (best defenses rarely get
	// credited for expected shutouts under season projections) — the
	// tell is that they're structurally present rather than nonzero.
	if p.Stats.DefSack == 0 {
		t.Error("DefSack missing")
	}
	if p.Stats.DefInt == 0 {
		t.Error("DefInt missing")
	}
	if p.Stats.DefFF == 0 && p.Stats.DefFR == 0 {
		t.Error("neither DefFF nor DefFR populated on DST row")
	}
}

func TestUnmarshalProjections_K(t *testing.T) {
	data := loadFixture(t, "projections-week0-ppr-K.json")

	var resp ProjectionsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(resp.Players) == 0 {
		t.Fatal("Players is empty")
	}
	p := resp.Players[0]
	// K rows carry kicking fields.
	if p.Stats.FG == 0 && p.Stats.XPT == 0 {
		t.Error("kicking stats missing on K row")
	}
}
