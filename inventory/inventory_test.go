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

func TestRestock(t *testing.T) {
	s := New(map[string]int{"A": 1})
	if err := s.Restock("A", 2); err != nil {
		t.Fatalf("Restock: %v", err)
	}
	if err := s.Restock("B", 5); err != nil {
		t.Fatalf("Restock new SKU: %v", err)
	}
	if a, b := s.Available("A"), s.Available("B"); a != 3 || b != 5 {
		t.Errorf("Available = (%d, %d), want (3, 5)", a, b)
	}
	if err := s.Restock("A", 0); !errors.Is(err, ErrInvalidQty) {
		t.Errorf("Restock(A, 0) = %v, want ErrInvalidQty", err)
	}
	if got := s.Available("A"); got != 3 {
		t.Errorf("Available(A) = %d, want 3 (unchanged)", got)
	}
}
