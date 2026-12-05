// Package inventory は、在庫の引き当てと送料の計算を提供する。
// レビュー実験（実験A・B）用のサンプル。main へはマージしない。
package inventory

import "errors"

var (
	// ErrInvalidQty は、数量が1未満のときのエラー。
	ErrInvalidQty = errors.New("inventory: 数量は1以上")
	// ErrInsufficient は、在庫が足りないときのエラー。
	ErrInsufficient = errors.New("inventory: 在庫が足りない")
	// ErrUnknownSKU は、未登録の商品のときのエラー。
	ErrUnknownSKU = errors.New("inventory: 未登録の商品")
)

// Store は、商品（SKU）ごとの在庫数を持つ。
// ゴルーチンから同時に使わない（必要なら呼び出し側で排他する）。
type Store struct {
	stock map[string]int
}

// New は、初期在庫をコピーして Store を作る。
func New(initial map[string]int) *Store {
	s := &Store{stock: make(map[string]int, len(initial))}
	for sku, n := range initial {
		s.stock[sku] = n
	}
	return s
}

// Available は、sku の在庫数を返す。未登録なら 0 を返す。
func (s *Store) Available(sku string) int {
	return s.stock[sku]
}

// Reserve は、sku の在庫から qty を引き当てる。
// 引き当てられない場合は、在庫を変えずにエラーを返す。
func (s *Store) Reserve(sku string, qty int) error {
	if qty < 1 {
		return ErrInvalidQty
	}
	n, ok := s.stock[sku]
	if !ok {
		return ErrUnknownSKU
	}
	if n < qty {
		return ErrInsufficient
	}
	s.stock[sku] = n - qty
	return nil
}

// ReserveAll は、注文のすべての行を引き当てる。
// 1行でも引き当てられない場合は、どの行も引き当てずに、その行のエラーを返す。
func (s *Store) ReserveAll(items []Item) error {
	for _, it := range items {
		if err := s.Reserve(it.SKU, it.Qty); err != nil {
			return err
		}
	}
	return nil
}
