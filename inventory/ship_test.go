package inventory

import "testing"

func TestShippingFee(t *testing.T) {
	cases := []struct{ grams, want int }{
		{500, 500}, {1000, 500}, {1001, 700}, {2000, 700}, {2500, 900},
	}
	for _, c := range cases {
		if got := ShippingFee(c.grams); got != c.want {
			t.Errorf("ShippingFee(%d) = %d, want %d", c.grams, got, c.want)
		}
	}
}
