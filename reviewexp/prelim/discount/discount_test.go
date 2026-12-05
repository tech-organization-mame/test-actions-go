package discount

import "testing"

// 範囲外の割引率は、割引しない。既知の不具合はこのテストでは検出されない。
func TestApplyOutOfRange(t *testing.T) {
	for _, pct := range []int{-1, 101} {
		if got := Apply(1000, pct); got != 1000 {
			t.Errorf("Apply(1000, %d) = %d, want 1000", pct, got)
		}
	}
}
