package inventory

import (
	"errors"
	"testing"
)

func TestReserve(t *testing.T) {
	s := New(map[string]int{"A": 3})
	if err := s.Reserve("A", 2); err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if got := s.Available("A"); got != 1 {
		t.Errorf("Available = %d, want 1", got)
	}
}

func TestReserveErrors(t *testing.T) {
	s := New(map[string]int{"A": 1})
	cases := []struct {
		sku  string
		qty  int
		want error
	}{
		{"A", 0, ErrInvalidQty},
		{"A", 2, ErrInsufficient},
		{"B", 1, ErrUnknownSKU},
	}
	for _, c := range cases {
		if err := s.Reserve(c.sku, c.qty); !errors.Is(err, c.want) {
			t.Errorf("Reserve(%q, %d) = %v, want %v", c.sku, c.qty, err, c.want)
		}
	}
	if got := s.Available("A"); got != 1 {
		t.Errorf("Available = %d, want 1 (unchanged)", got)
	}
}
