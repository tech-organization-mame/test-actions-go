package inventory

const (
	// BaseFee は、送料の基本料金（円）。
	BaseFee = 500
	// PerKgFee は、1kg を超えた分の 1kg ごとの料金（円）。
	PerKgFee = 200
	// BaseKg は、基本料金で送れる重さ（キログラム）。
	BaseKg = 1
)

// ShippingFee は、荷物の重さ（キログラム、切り上げ済みの整数）から送料（円）を返す。
// 倉庫システムが重さをキログラム単位で返すため、単位をそろえた。
// BaseKg を超えた分の 1kg ごとに PerKgFee を加える。
func ShippingFee(kg int) int {
	if kg <= BaseKg {
		return BaseFee
	}
	return BaseFee + (kg-BaseKg)*PerKgFee
}
