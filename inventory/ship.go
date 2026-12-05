package inventory

const (
	// BaseFee は、送料の基本料金（円）。
	BaseFee = 500
	// PerKgFee は、1kg を超えた分の 1kg ごとの料金（円）。
	PerKgFee = 200
	// BaseGrams は、基本料金で送れる重さ（グラム）。
	BaseGrams = 1000
)

// ShippingFee は、荷物の重さ（グラム）から送料（円）を返す。
// BaseGrams を超えた分は、1kg 単位で切り上げて PerKgFee を加える。
func ShippingFee(grams int) int {
	if grams <= BaseGrams {
		return BaseFee
	}
	extra := (grams - BaseGrams + 999) / 1000
	return BaseFee + extra*PerKgFee
}
