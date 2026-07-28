package yahoo

import (
	"encoding/json"
	"testing"
)

func TestUnwrapEnvelope(t *testing.T) {
	body := []byte(`{"fantasy_content": {"league": [{"name": "Test"}]}}`)

	inner, err := unwrapEnvelope(body)
	if err != nil {
		t.Fatalf("unwrapEnvelope: %v", err)
	}

	var got struct {
		League []struct {
			Name string `json:"name"`
		} `json:"league"`
	}
	if err := json.Unmarshal(inner, &got); err != nil {
		t.Fatalf("unmarshal inner: %v", err)
	}
	if len(got.League) != 1 || got.League[0].Name != "Test" {
		t.Fatalf("unexpected shape: %+v", got)
	}
}

func TestUnwrapEnvelope_MissingField(t *testing.T) {
	body := []byte(`{"not_fantasy_content": {}}`)
	if _, err := unwrapEnvelope(body); err == nil {
		t.Fatal("expected error on missing fantasy_content, got nil")
	}
}

func TestUnwrapNumbered(t *testing.T) {
	// Yahoo's canonical numbered-key shape: sparse integer keys plus a
	// non-integer "count" that must be skipped, and the extractor must
	// preserve numeric order regardless of map iteration.
	raw := json.RawMessage(`{
		"2": {"player_key": "third"},
		"0": {"player_key": "first"},
		"1": {"player_key": "second"},
		"count": 3
	}`)

	items, err := unwrapNumbered(raw)
	if err != nil {
		t.Fatalf("unwrapNumbered: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}

	want := []string{"first", "second", "third"}
	for i, item := range items {
		var got struct {
			PlayerKey string `json:"player_key"`
		}
		if err := json.Unmarshal(item, &got); err != nil {
			t.Fatalf("unmarshal item %d: %v", i, err)
		}
		if got.PlayerKey != want[i] {
			t.Fatalf("index %d: got %q, want %q", i, got.PlayerKey, want[i])
		}
	}
}

func TestUnwrapNumbered_Empty(t *testing.T) {
	raw := json.RawMessage(`{"count": 0}`)
	items, err := unwrapNumbered(raw)
	if err != nil {
		t.Fatalf("unwrapNumbered: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}
}
