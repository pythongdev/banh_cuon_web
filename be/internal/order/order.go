// Package order giữ việc đặt món: báo giá thử, tạo đơn, nổ combo thành việc cho bếp.
//
// Nó *có* import menu — món ăn là ngôn ngữ chung của đơn hàng, giả vờ không biết
// chỉ đẻ ra một tầng dịch vô ích. Nhưng nó **không** import shop: thứ nó cần ở đó
// đã được thu lại thành interface Shop trong port.go, nên đồ thị module vẫn một chiều.
package order

import "banhcuon/internal/menu"

type QuoteItem struct {
	ProductID int64   `json:"product_id" binding:"required"`
	OptionIDs []int64 `json:"option_ids"`
	Quantity  int     `json:"quantity" binding:"required"`
}

type QuoteRequest struct {
	Items       []QuoteItem `json:"items" binding:"required,min=1,max=50"`
	Fulfillment string      `json:"fulfillment"` // delivery | pickup | dine_in
}

type QuoteResult struct {
	Items       []menu.ItemPrice `json:"items"`
	Subtotal    int              `json:"subtotal"`
	ShippingFee int              `json:"shipping_fee"`
	Total       int              `json:"total"`
	IsOpenNow   bool             `json:"is_open_now"`
}
