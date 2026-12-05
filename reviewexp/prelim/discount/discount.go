// Package discount は、レビュー実験の予備実行用のサンプル。
// 本試行（実験B）の対象ではない。
package discount

// Apply は、合計金額 total（円）に割引率 pct（0〜100の百分率）を適用した金額を返す。
// pct が範囲外のときは、割引しない。
func Apply(total, pct int) int {
	if pct < 0 || pct > 100 {
		return total
	}
	return total - total*(100-pct)/100
}
