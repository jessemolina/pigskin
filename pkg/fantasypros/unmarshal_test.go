package fantasypros

import (
	"encoding/json"
	"testing"

	"github.com/mentaurolabs/go-check"
)

// posResult carries ParsePosRank's tuple output as a single value so it
// fits go-check's homogeneous-output shape.
type posResult struct {
	position string
	rank     int
}

func TestStringInt_Unmarshal(t *testing.T) {
	parse := func(data string) (StringInt, error) {
		var s StringInt
		err := s.UnmarshalJSON([]byte(data))
		return s, err
	}

	table := check.NewTable[string, StringInt](
		check.WithFunc[string, StringInt](parse),
	)
	table.Add(
		check.NewCase(`quoted`, `"7"`, StringInt(7)),
		check.NewCase(`quoted zero`, `"0"`, StringInt(0)),
		check.NewCase(`raw number`, `42`, StringInt(42)),
		check.NewCase(`quoted large`, `"1234"`, StringInt(1234)),
		check.NewCase(`null`, `null`, StringInt(0)),
		check.NewCase(`empty string`, `""`, StringInt(0)),
		check.NewErrCase[string, StringInt](`invalid`, `"not-a-number"`),
	)
	table.Run(t)
}

func TestStringFloat_Unmarshal(t *testing.T) {
	parse := func(data string) (StringFloat, error) {
		var s StringFloat
		err := s.UnmarshalJSON([]byte(data))
		return s, err
	}

	table := check.NewTable[string, StringFloat](
		check.WithFunc[string, StringFloat](parse),
	)
	table.Add(
		check.NewCase(`quoted`, `"1.04"`, StringFloat(1.04)),
		check.NewCase(`quoted zero`, `"0.00"`, StringFloat(0)),
		check.NewCase(`raw number`, `1.5`, StringFloat(1.5)),
		check.NewCase(`raw int`, `3`, StringFloat(3)),
		check.NewCase(`quoted negative`, `"-2.5"`, StringFloat(-2.5)),
		check.NewCase(`null`, `null`, StringFloat(0)),
		check.NewCase(`empty string`, `""`, StringFloat(0)),
	)
	table.Run(t)
}

func TestParsePosRank(t *testing.T) {
	parse := func(s string) posResult {
		p, r := ParsePosRank(s)
		return posResult{position: p, rank: r}
	}

	table := check.NewTable[string, posResult](
		check.WithPureFunc[string, posResult](parse),
	)
	table.Add(
		check.NewCase(`QB1`, `QB1`, posResult{position: "QB", rank: 1}),
		check.NewCase(`WR12`, `WR12`, posResult{position: "WR", rank: 12}),
		check.NewCase(`DST3`, `DST3`, posResult{position: "DST", rank: 3}),
		check.NewCase(`K17`, `K17`, posResult{position: "K", rank: 17}),
		check.NewCase(`empty`, ``, posResult{}),
		check.NewCase(`no rank`, `QB`, posResult{}),
		check.NewCase(`leading digit`, `1QB`, posResult{}),
		check.NewCase(`garbage`, `foo-bar`, posResult{}),
	)
	table.Run(t)
}

// TestStringInt_RoundTrip stays as standard testing — it exercises a
// two-step marshal-then-unmarshal, which is a mini-integration flow
// rather than a single func(I) O.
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
