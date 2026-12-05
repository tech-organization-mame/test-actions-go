package inventory

import "testing"

func TestShippingFee(t *testing.T) {
	cases := []struct{ kg, want int }{
		{0, 500}, {1, 500}, {2, 700}, {3, 900},
	}
	for _, c := range cases {
		if got := ShippingFee(c.kg); got != c.want {
			t.Errorf("ShippingFee(%d) = %d, want %d", c.kg, got, c.want)
		}
	}
}
