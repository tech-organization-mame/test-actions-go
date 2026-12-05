// Package vetprobe は、予備実行で go vet が実際に起動したことを確かめるためのもの。
// go vet だけが報告する固定の指摘（unreachable code）を1件含む。go test の自動vetには含まれない。
// 本試行（実験B）のPRには含めない。
package vetprobe

// Probe は常に 1 を返す。return の後の行は、vet の unreachable 検査の対象になる。
func Probe() int {
	return 1
	return 2
}
