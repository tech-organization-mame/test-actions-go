package inventory

import "testing"

func TestQuote(t *testing.T) {
	sub, ship := Quote([]Item{
		{SKU: "A", Qty: 2, Grams: 600, Price: 1000},
		{SKU: "B", Qty: 1, Grams: 300, Price: 500},
	})
	if sub != 2500 {
		t.Errorf("subtotal = %d, want 2500", sub)
	}
	if ship != 700 { // 1500g
		t.Errorf("shipping = %d, want 700", ship)
	}
}
