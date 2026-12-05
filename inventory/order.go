package inventory

// Item は、注文の1行。
type Item struct {
	SKU   string
	Qty   int
	Grams int // 1個あたりの重さ（グラム）
	Price int // 1個あたりの価格（円）
}

// Quote は、注文の商品の合計（円）と送料（円）を返す。
func Quote(items []Item) (subtotal, shipping int) {
	grams := 0
	for _, it := range items {
		subtotal += it.Price * it.Qty
		grams += it.Grams * it.Qty
	}
	return subtotal, ShippingFee(grams)
}
