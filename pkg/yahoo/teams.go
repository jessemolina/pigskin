package yahoo

import (
	"context"
	"encoding/json"
	"fmt"
)

// GetTeams fetches the roster of teams for a league.
//
// Yahoo endpoint: GET /league/{league_key}/teams?format=json
//
// Response shape (fantasy_content stripped):
//
//	{"league": [ {leagueMetadata},
//	             {"teams": {"0": {"team": [...]}, "count": N}} ]}
func (c *Client) GetTeams(ctx context.Context, leagueKey string) ([]Team, error) {
	raw, err := c.get(ctx, "/league/"+leagueKey+"/teams")
	if err != nil {
		return nil, err
	}

	var fc struct {
		League []json.RawMessage `json:"league"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("yahoo: parse teams response: %w", err)
	}
	if len(fc.League) < 2 {
		return nil, fmt.Errorf("yahoo: teams response missing teams element")
	}

	var wrapper struct {
		Teams json.RawMessage `json:"teams"`
	}
	if err := json.Unmarshal(fc.League[1], &wrapper); err != nil {
		return nil, fmt.Errorf("yahoo: parse teams wrapper: %w", err)
	}

	items, err := unwrapNumbered(wrapper.Teams)
	if err != nil {
		return nil, err
	}

	teams := make([]Team, 0, len(items))
	for _, item := range items {
		var envelope struct {
			Team []json.RawMessage `json:"team"`
		}
		if err := json.Unmarshal(item, &envelope); err != nil {
			return nil, fmt.Errorf("yahoo: parse team item: %w", err)
		}
		var t Team
		for _, elem := range envelope.Team {
			if err := json.Unmarshal(elem, &t); err != nil {
				return nil, fmt.Errorf("yahoo: parse team elem: %w", err)
			}
		}
		if t.TeamKey == "" {
			continue
		}
		teams = append(teams, t)
	}
	return teams, nil
}
