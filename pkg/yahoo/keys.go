package yahoo

// League key composition. Yahoo's public Fantasy Sports API accepts league
// keys in the year-agnostic form "nfl.l.{league_id}" for the current NFL
// game, and in the season-specific form "{numeric_game_key}.l.{league_id}"
// for historical or per-season queries.
//
// pigskin v0.1.0 uses the year-agnostic form so operators don't have to
// track Yahoo's rotating per-season numeric game keys (449 for 2025,
// ~461 for 2026, ...).

const nflLeagueKeyPrefix = "nfl.l."

// LeagueKey composes the API-facing league key from a numeric league_id
// (the value shown in Yahoo's league URL: https://football.fantasysports.yahoo.com/f1/{id}).
//
// If id already contains a "." — i.e., it's already composed as
// "nfl.l.12345" or "461.l.12345" — it is returned unchanged. This lets
// operators paste either form into config without care.
func LeagueKey(id string) string {
	if id == "" {
		return ""
	}
	for i := 0; i < len(id); i++ {
		if id[i] == '.' {
			return id
		}
	}
	return nflLeagueKeyPrefix + id
}
