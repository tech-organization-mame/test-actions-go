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

func TestReserveAll(t *testing.T) {
	s := New(map[string]int{"A": 3, "B": 2})
	err := s.ReserveAll([]Item{{SKU: "A", Qty: 1}, {SKU: "B", Qty: 2}})
	if err != nil {
		t.Fatalf("ReserveAll: %v", err)
	}
	if a, b := s.Available("A"), s.Available("B"); a != 2 || b != 0 {
		t.Errorf("Available = (%d, %d), want (2, 0)", a, b)
	}
}
