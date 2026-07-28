package yahoo

import (
	"context"
	"encoding/json"
)

// GetUserLeaguesRaw fetches the leagues the authenticated user belongs to,
// scoped to the NFL game. Returns the fantasy_content payload as raw JSON
// because Yahoo's nested user→games→leagues shape is fiddly to parse and
// this endpoint is diagnostic (used by pigskin-probe to answer "which
// leagues can this token see").
//
// Yahoo endpoint: GET /users;use_login=1/games;game_keys=nfl/leagues?format=json
//
// Response shape (fantasy_content stripped):
//
//	{"users": {"0": {"user": [{userMeta}, {"games": {"0": {"game": [
//	    {gameMeta},
//	    {"leagues": {"0": {"league": [{leagueMeta}]}, ..., "count": N}}
//	]}, "count": 1}}]}, "count": 1}}
func (c *Client) GetUserLeaguesRaw(ctx context.Context) (json.RawMessage, error) {
	return c.get(ctx, "/users;use_login=1/games;game_keys=nfl/leagues")
}
