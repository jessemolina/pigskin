package yahoo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// PlayerFilter narrows a GetPlayers request. Zero-value fields are omitted.
type PlayerFilter struct {
	// Position filters to a single position (QB, RB, WR, TE, K, DEF).
	Position string
	// Status filters by availability: A (available), FA (free agent),
	// W (waivers), T (taken), K (keeper). Empty returns all.
	Status string
	// Sort orders by a Yahoo-known key: OR (overall rank), AR (actual rank),
	// PR (projected rank), PTS, S (season stats), etc. Empty uses default.
	Sort string
}

// pathSegments renders the filter as Yahoo's semicolon-delimited path
// segments (position=RB;status=A;sort=OR). Returns an empty string if no
// filters are set.
func (f PlayerFilter) pathSegments() string {
	var parts []string
	if f.Position != "" {
		parts = append(parts, "position="+f.Position)
	}
	if f.Status != "" {
		parts = append(parts, "status="+f.Status)
	}
	if f.Sort != "" {
		parts = append(parts, "sort="+f.Sort)
	}
	if len(parts) == 0 {
		return ""
	}
	return ";" + strings.Join(parts, ";")
}

// GetPlayers fetches players from a league's player pool with the given
// filter and pagination cursor.
//
// Yahoo endpoint: GET /league/{league_key}/players;{filter};start=N;count=M;out=ranks,draft_analysis?format=json
//
// Response shape (fantasy_content stripped):
//
//	{"league": [ {leagueMetadata},
//	             {"players": {"0": {"player": [...]}, "1": ..., "count": N}} ]}
//
// Callers typically wrap this with Paginate to walk the full pool.
func (c *Client) GetPlayers(ctx context.Context, leagueKey string, filter PlayerFilter, page Page) ([]Player, error) {
	path := "/league/" + leagueKey + "/players" + filter.pathSegments() +
		";" + page.String() + ";out=ranks,draft_analysis"

	raw, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}

	var fc struct {
		League []json.RawMessage `json:"league"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("yahoo: parse players response: %w", err)
	}
	if len(fc.League) < 2 {
		return nil, fmt.Errorf("yahoo: players response missing players element")
	}

	var wrapper struct {
		Players json.RawMessage `json:"players"`
	}
	if err := json.Unmarshal(fc.League[1], &wrapper); err != nil {
		return nil, fmt.Errorf("yahoo: parse players wrapper: %w", err)
	}

	items, err := unwrapNumbered(wrapper.Players)
	if err != nil {
		return nil, err
	}

	players := make([]Player, 0, len(items))
	for _, item := range items {
		// Each item is {"player": [ {playerMetadata}, {draftAnalysis?}, ... ]}.
		// The first sub-element holds identity + status; subsequent elements
		// hold requested sub-resources (ranks, draft_analysis).
		var envelope struct {
			Player []json.RawMessage `json:"player"`
		}
		if err := json.Unmarshal(item, &envelope); err != nil {
			return nil, fmt.Errorf("yahoo: parse player item: %w", err)
		}
		if len(envelope.Player) == 0 {
			continue
		}

		// Yahoo returns each player as an array of sub-objects — element 0
		// is identity/status; subsequent elements carry requested sub-
		// resources (draft_analysis, player_ranks) keyed on their own
		// top-level names. Successive Unmarshal calls into the same Player
		// merge fields cleanly because json.Unmarshal only writes fields
		// present in the JSON payload.
		var p Player
		for _, elem := range envelope.Player {
			if err := json.Unmarshal(elem, &p); err != nil {
				return nil, fmt.Errorf("yahoo: parse player elem: %w", err)
			}
		}
		if p.PlayerKey == "" {
			continue
		}
		players = append(players, p)
	}
	return players, nil
}
