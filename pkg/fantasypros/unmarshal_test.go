package fantasypros

import (
	"encoding/json"
	"testing"
)

func TestStringInt_Unmarshal(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  StringInt
	}{
		{"quoted", `"7"`, 7},
		{"quoted zero", `"0"`, 0},
		{"raw number", `42`, 42},
		{"quoted large", `"1234"`, 1234},
		{"null", `null`, 0},
		{"empty string", `""`, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got StringInt
			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatalf("unmarshal %s: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}

	t.Run("invalid", func(t *testing.T) {
		var got StringInt
		err := json.Unmarshal([]byte(`"not-a-number"`), &got)
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}

func TestStringFloat_Unmarshal(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  StringFloat
	}{
		{"quoted", `"1.04"`, 1.04},
		{"quoted zero", `"0.00"`, 0},
		{"raw number", `1.5`, 1.5},
		{"raw int", `3`, 3},
		{"quoted negative", `"-2.5"`, -2.5},
		{"null", `null`, 0},
		{"empty string", `""`, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got StringFloat
			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatalf("unmarshal %s: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsePosRank(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantPosition string
		wantRank     int
	}{
		{"QB1", "QB1", "QB", 1},
		{"WR12", "WR12", "WR", 12},
		{"DST3", "DST3", "DST", 3},
		{"K17", "K17", "K", 17},
		{"empty", "", "", 0},
		{"no rank", "QB", "", 0},
		{"leading digit", "1QB", "", 0},
		{"garbage", "foo-bar", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pos, rank := ParsePosRank(tt.input)
			if pos != tt.wantPosition || rank != tt.wantRank {
				t.Errorf("got (%q, %d), want (%q, %d)", pos, rank, tt.wantPosition, tt.wantRank)
			}
		})
	}
}

func TestStringInt_RoundTrip(t *testing.T) {
	orig := StringInt(42)
	data, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back StringInt
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back != orig {
		t.Errorf("round-trip: got %d, want %d", back, orig)
	}
}
