package yahoo

import "testing"

func TestLeagueKey(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"numeric id", "310077", "nfl.l.310077"},
		{"already composed (nfl)", "nfl.l.310077", "nfl.l.310077"},
		{"already composed (season-specific)", "461.l.310077", "461.l.310077"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := LeagueKey(tc.in); got != tc.want {
				t.Errorf("LeagueKey(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
