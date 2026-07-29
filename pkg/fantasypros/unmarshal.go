package fantasypros

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// StringInt is an int that can unmarshal from either a JSON number or a
// JSON-quoted string. FantasyPros' consensus-rankings endpoint returns
// `rank_min`, `rank_max` as strings even though they're conceptually
// integers (ADR-012 §3 D3).
type StringInt int

// UnmarshalJSON implements json.Unmarshaler.
func (s *StringInt) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*s = 0
		return nil
	}
	// Strip surrounding quotes if the source sent a string.
	if data[0] == '"' && data[len(data)-1] == '"' {
		data = data[1 : len(data)-1]
	}
	if len(data) == 0 {
		*s = 0
		return nil
	}
	n, err := strconv.Atoi(string(data))
	if err != nil {
		return fmt.Errorf("fantasypros: parse StringInt %q: %w", string(data), err)
	}
	*s = StringInt(n)
	return nil
}

// StringFloat is a float64 that can unmarshal from either a JSON number
// or a JSON-quoted string. FantasyPros' consensus-rankings endpoint
// returns `rank_ave`, `rank_std` as strings (ADR-012 §3 D3).
type StringFloat float64

// UnmarshalJSON implements json.Unmarshaler.
func (s *StringFloat) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*s = 0
		return nil
	}
	if data[0] == '"' && data[len(data)-1] == '"' {
		data = data[1 : len(data)-1]
	}
	if len(data) == 0 {
		*s = 0
		return nil
	}
	f, err := strconv.ParseFloat(string(data), 64)
	if err != nil {
		return fmt.Errorf("fantasypros: parse StringFloat %q: %w", string(data), err)
	}
	*s = StringFloat(f)
	return nil
}

// Ensure the newtypes still marshal back cleanly when a caller wants to
// round-trip them.
var (
	_ json.Marshaler   = StringInt(0)
	_ json.Unmarshaler = (*StringInt)(nil)
	_ json.Marshaler   = StringFloat(0)
	_ json.Unmarshaler = (*StringFloat)(nil)
)

// MarshalJSON implements json.Marshaler for StringInt.
func (s StringInt) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Itoa(int(s))), nil
}

// MarshalJSON implements json.Marshaler for StringFloat.
func (s StringFloat) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatFloat(float64(s), 'f', -1, 64)), nil
}

// ParsePosRank splits FantasyPros' compound position-rank string —
// "QB1" → ("QB", 1), "WR12" → ("WR", 12), "DST3" → ("DST", 3). Returns
// empty position and zero rank if the input doesn't match the expected
// pattern.
//
// The compound field is on consensus-rankings rows (Phase 4b D3). It
// feeds internal/data/fantasypros/ when populating
// PlayerWeekView.PositionRank.
func ParsePosRank(s string) (position string, rank int) {
	if s == "" {
		return "", 0
	}
	// Split at the first digit — everything before is position, everything
	// after is the numeric rank. Positions are ASCII letters only.
	splitAt := -1
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			splitAt = i
			break
		}
	}
	if splitAt <= 0 || splitAt >= len(s) {
		return "", 0
	}
	n, err := strconv.Atoi(s[splitAt:])
	if err != nil {
		return "", 0
	}
	return s[:splitAt], n
}
