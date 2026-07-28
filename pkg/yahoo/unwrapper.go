package yahoo

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

// Yahoo's JSON responses use a quirky shape where arrays are encoded as
// objects with numeric string keys plus a "count" field:
//
//	{"0": {...}, "1": {...}, "count": 2}
//
// The unwrapper extracts the ordered slice of raw JSON values so callers can
// unmarshal them into typed slices.

// unwrapNumbered extracts the ordered array of raw JSON values from Yahoo's
// numbered-key object shape. Non-numeric keys (like "count") are skipped.
// Keys are sorted numerically to preserve response order regardless of map
// iteration.
func unwrapNumbered(raw json.RawMessage) ([]json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("yahoo: unwrap numbered: %w", err)
	}

	type indexed struct {
		i int
		v json.RawMessage
	}
	items := make([]indexed, 0, len(obj))
	for k, v := range obj {
		i, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		items = append(items, indexed{i, v})
	}
	sort.Slice(items, func(a, b int) bool { return items[a].i < items[b].i })

	out := make([]json.RawMessage, len(items))
	for i, item := range items {
		out[i] = item.v
	}
	return out, nil
}

// yahooEnvelope is the outer JSON shape Yahoo wraps every response in.
//
//	{"fantasy_content": {...}}
type yahooEnvelope struct {
	FantasyContent json.RawMessage `json:"fantasy_content"`
}

// unwrapEnvelope strips Yahoo's outer "fantasy_content" wrapper and returns
// the inner payload as raw JSON.
func unwrapEnvelope(body []byte) (json.RawMessage, error) {
	var env yahooEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("yahoo: unwrap envelope: %w", err)
	}
	if len(env.FantasyContent) == 0 {
		return nil, fmt.Errorf("yahoo: envelope missing fantasy_content")
	}
	return env.FantasyContent, nil
}
