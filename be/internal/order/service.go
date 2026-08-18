package order

import (
	"context"
	"errors"

	"banhcuon/internal/menu"
)

// ErrProductNotFound: khách gửi lên product_id không có trong thực đơn.
var ErrProductNotFound = errors.New("món không tồn tại")

type Service struct {
	catalog Catalog
	shop    Shop
}

func NewService(catalog Catalog, shop Shop) *Service {
	return &Service{catalog: catalog, shop: shop}
}

// Quote tính thử giá. Frontend gọi mỗi lần khách đổi tuỳ chọn.
//
// Dùng CHUNG menu.CalcItemPrice với lúc đặt đơn thật, nên giá hiển thị không
// bao giờ lệch giá thu tiền. Giá luôn tính ở đây — không bao giờ nhận từ client.
func (s *Service) Quote(ctx context.Context, req QuoteRequest) (QuoteResult, error) {
	ids := make([]int64, 0, len(req.Items))
	for _, it := range req.Items {
		ids = append(ids, it.ProductID)
	}
	products, err := s.catalog.ProductsByID(ctx, ids)
	if err != nil {
		return QuoteResult{}, err
	}

	lines := make([]menu.ItemPrice, 0, len(req.Items))
	subtotal := 0
	for _, it := range req.Items {
		p, ok := products[it.ProductID]
		if !ok {
			return QuoteResult{}, ErrProductNotFound
		}
		line, err := menu.CalcItemPrice(p, it.OptionIDs, it.Quantity)
		if err != nil {
			return QuoteResult{}, err
		}
		lines = append(lines, line)
		subtotal += line.LineTotal
	}

	ship, err := s.shop.ShippingFee(ctx, req.Fulfillment, subtotal)
	if err != nil {
		return QuoteResult{}, err
	}
	open, err := s.shop.IsOpenNow(ctx)
	if err != nil {
		return QuoteResult{}, err
	}

	return QuoteResult{
		Items:       lines,
		Subtotal:    subtotal,
		ShippingFee: ship,
		Total:       subtotal + ship,
		IsOpenNow:   open,
	}, nil
}
