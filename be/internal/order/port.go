package order

import (
	"context"

	"banhcuon/internal/menu"
)

// Catalog và Shop là *cổng*: order khai ra thứ nó cần, không phải thứ module kia
// muốn đưa. cmd/server/main.go nối menu.Service và shop.Service vào đây.
// Nhờ vậy test của order chạy được mà không cần database.

type Catalog interface {
	ProductsByID(ctx context.Context, ids []int64) (map[int64]menu.Product, error)
}

type Shop interface {
	ShippingFee(ctx context.Context, fulfillment string, subtotal int) (int, error)
	IsOpenNow(ctx context.Context) (bool, error)
}
