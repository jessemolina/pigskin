package yahoo

import (
	"context"
	"encoding/json"
	"fmt"
)

// GetLeague fetches the metadata for a single league.
//
// Yahoo endpoint: GET /league/{league_key}?format=json
//
// Response shape (fantasy_content stripped):
//
//	{"league": [ {leagueMetadata} ]}
func (c *Client) GetLeague(ctx context.Context, leagueKey string) (*League, error) {
	raw, err := c.get(ctx, "/league/"+leagueKey)
	if err != nil {
		return nil, err
	}

	var fc struct {
		League []json.RawMessage `json:"league"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("yahoo: parse league response: %w", err)
	}
	if len(fc.League) == 0 {
		return nil, fmt.Errorf("yahoo: league response missing league element")
	}

	var lg League
	if err := json.Unmarshal(fc.League[0], &lg); err != nil {
		return nil, fmt.Errorf("yahoo: parse league metadata: %w", err)
	}
	return &lg, nil
}

// GetLeagueSettings fetches the roster and scoring configuration for a
// league.
//
// Yahoo endpoint: GET /league/{league_key}/settings?format=json
//
// Response shape (fantasy_content stripped):
//
//	{"league": [ {leagueMetadata}, {"settings": [ {settings} ]} ]}
func (c *Client) GetLeagueSettings(ctx context.Context, leagueKey string) (*LeagueSettings, error) {
	raw, err := c.get(ctx, "/league/"+leagueKey+"/settings")
	if err != nil {
		return nil, err
	}

	var fc struct {
		League []json.RawMessage `json:"league"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("yahoo: parse settings response: %w", err)
	}
	if len(fc.League) < 2 {
		return nil, fmt.Errorf("yahoo: settings response missing settings element")
	}

	var wrapper struct {
		Settings []LeagueSettings `json:"settings"`
	}
	if err := json.Unmarshal(fc.League[1], &wrapper); err != nil {
		return nil, fmt.Errorf("yahoo: parse league settings: %w", err)
	}
	if len(wrapper.Settings) == 0 {
		return nil, fmt.Errorf("yahoo: settings response empty settings array")
	}
	return &wrapper.Settings[0], nil
}
