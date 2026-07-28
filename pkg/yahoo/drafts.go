package yahoo

import (
	"context"
	"encoding/json"
	"fmt"
)

// GetDraftResults fetches the complete draft results for a league.
// For pre-draft leagues, Yahoo returns an empty array.
//
// Yahoo endpoint: GET /league/{league_key}/draftresults?format=json
//
// Response shape (fantasy_content stripped):
//
//	{"league": [ {leagueMetadata},
//	             {"draft_results": {"0": {"draft_result": {...}}, ..., "count": N}} ]}
func (c *Client) GetDraftResults(ctx context.Context, leagueKey string) ([]DraftResult, error) {
	raw, err := c.get(ctx, "/league/"+leagueKey+"/draftresults")
	if err != nil {
		return nil, err
	}

	var fc struct {
		League []json.RawMessage `json:"league"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("yahoo: parse draft results response: %w", err)
	}
	if len(fc.League) < 2 {
		return nil, fmt.Errorf("yahoo: draft results response missing draft_results element")
	}

	var wrapper struct {
		DraftResults json.RawMessage `json:"draft_results"`
	}
	if err := json.Unmarshal(fc.League[1], &wrapper); err != nil {
		return nil, fmt.Errorf("yahoo: parse draft results wrapper: %w", err)
	}

	items, err := unwrapNumbered(wrapper.DraftResults)
	if err != nil {
		return nil, err
	}

	results := make([]DraftResult, 0, len(items))
	for _, item := range items {
		var envelope struct {
			DraftResult DraftResult `json:"draft_result"`
		}
		if err := json.Unmarshal(item, &envelope); err != nil {
			return nil, fmt.Errorf("yahoo: parse draft result item: %w", err)
		}
		results = append(results, envelope.DraftResult)
	}
	return results, nil
}
