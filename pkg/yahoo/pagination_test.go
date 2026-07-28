package yahoo

import (
	"context"
	"errors"
	"testing"
)

func TestPagination_StopsWhenMoreFalse(t *testing.T) {
	var calls int
	err := Paginate(context.Background(), func(page Page) (bool, error) {
		calls++
		if calls == 2 {
			return false, nil
		}
		return true, nil
	})
	if err != nil {
		t.Fatalf("Paginate: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}

func TestPagination_PropagatesError(t *testing.T) {
	sentinel := errors.New("boom")
	err := Paginate(context.Background(), func(page Page) (bool, error) {
		return false, sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
}

func TestPagination_HonorsContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	err := Paginate(ctx, func(page Page) (bool, error) {
		cancel()
		return true, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestPage_String(t *testing.T) {
	got := Page{Start: 25, Count: 25}.String()
	want := "start=25;count=25"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
