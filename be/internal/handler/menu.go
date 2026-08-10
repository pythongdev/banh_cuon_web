package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"banhcuon/internal/config"
	"banhcuon/internal/menu"
	"banhcuon/internal/store"
)

type Handler struct {
	store *store.Store
	cfg   config.Config
}

func New(s *store.Store, cfg config.Config) *Handler {
	return &Handler{store: s, cfg: cfg}
}

func (h *Handler) Register(r *gin.RouterGroup) {
	r.GET("/settings", h.Settings)
	r.GET("/categories", h.Categories)
	r.GET("/products", h.Products)
	r.GET("/products/:slug", h.ProductBySlug)
	r.POST("/orders/quote", h.Quote)
}

func (h *Handler) now() time.Time { return time.Now().In(h.cfg.Location) }

// ---------------------------------------------------------------------------
// GET /settings — frontend gọi đầu tiên để biết quán có đang nhận đơn không.
// ---------------------------------------------------------------------------

func (h *Handler) Settings(c *gin.Context) {
	st, err := h.store.Settings(c.Request.Context())
	if err != nil {
		serverError(c, err)
		return
	}
	// Không lộ thông tin ngân hàng ở endpoint công khai —
	// chỉ trả khi khách đã tới bước thanh toán.
	c.JSON(http.StatusOK, gin.H{
		"store_name":  st.StoreName,
		"hotline":     st.Hotline,
		"address":     st.Address,
		"logo_url":    st.LogoURL,
		"open_time":   st.OpenTime,
		"close_time":  st.CloseTime,
		"is_open_now": st.IsOpenAt(h.now()),
		"server_time": h.now().Format(time.RFC3339),
		"ship_fee":    st.DefaultShipFee,
		"min_order":   st.MinOrderAmount,
	})
}

func (h *Handler) Categories(c *gin.Context) {
	cats, err := h.store.Menu(c.Request.Context())
	if err != nil {
		serverError(c, err)
		return
	}
	out := make([]gin.H, 0, len(cats))
	for _, cat := range cats {
		out = append(out, gin.H{
			"id": cat.ID, "name": cat.Name, "slug": cat.Slug,
			"sort_order": cat.SortOrder, "product_count": len(cat.Products),
		})
	}
	c.JSON(http.StatusOK, gin.H{"categories": out})
}

// productView bọc thêm khoảng giá để thẻ menu hiện "từ 3.000đ".
type productView struct {
	menu.Product
	PriceMin int `json:"price_min"`
	PriceMax int `json:"price_max"`
}

func view(p menu.Product) productView {
	min, max := menu.PriceRange(p)
	return productView{Product: p, PriceMin: min, PriceMax: max}
}

// GET /products?category=banh-cuon&featured=1
func (h *Handler) Products(c *gin.Context) {
	cats, err := h.store.Menu(c.Request.Context())
	if err != nil {
		serverError(c, err)
		return
	}
	wantCat := c.Query("category")
	onlyFeatured := c.Query("featured") == "1"

	out := make([]gin.H, 0, len(cats))
	for _, cat := range cats {
		if wantCat != "" && cat.Slug != wantCat {
			continue
		}
		items := make([]productView, 0, len(cat.Products))
		for _, p := range cat.Products {
			if onlyFeatured && !p.Featured {
				continue
			}
			items = append(items, view(p))
		}
		if len(items) == 0 && onlyFeatured {
			continue
		}
		out = append(out, gin.H{
			"id": cat.ID, "name": cat.Name, "slug": cat.Slug, "products": items,
		})
	}
	c.JSON(http.StatusOK, gin.H{"categories": out})
}

func (h *Handler) ProductBySlug(c *gin.Context) {
	p, err := h.store.ProductBySlug(c.Request.Context(), c.Param("slug"))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy món này"})
		return
	}
	if err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, view(p))
}

// ---------------------------------------------------------------------------
// POST /orders/quote — tính thử giá.
//
// Frontend gọi mỗi lần khách đổi tuỳ chọn. Dùng CHUNG hàm CalcItemPrice với
// lúc đặt đơn thật, nên giá hiển thị không bao giờ lệch giá thu tiền.
// ---------------------------------------------------------------------------

type quoteItem struct {
	ProductID int64   `json:"product_id" binding:"required"`
	OptionIDs []int64 `json:"option_ids"`
	Quantity  int     `json:"quantity" binding:"required"`
}

type quoteRequest struct {
	Items       []quoteItem `json:"items" binding:"required,min=1,max=50"`
	Fulfillment string      `json:"fulfillment"` // delivery | pickup | dine_in
}

func (h *Handler) Quote(c *gin.Context) {
	var req quoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ"})
		return
	}

	ctx := c.Request.Context()
	ids := make([]int64, 0, len(req.Items))
	for _, it := range req.Items {
		ids = append(ids, it.ProductID)
	}
	products, err := h.store.ProductsByID(ctx, ids)
	if err != nil {
		serverError(c, err)
		return
	}
	settings, err := h.store.Settings(ctx)
	if err != nil {
		serverError(c, err)
		return
	}

	lines := make([]menu.ItemPrice, 0, len(req.Items))
	subtotal := 0
	for _, it := range req.Items {
		p, ok := products[it.ProductID]
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Món không tồn tại"})
			return
		}
		line, err := menu.CalcItemPrice(p, it.OptionIDs, it.Quantity)
		if err != nil {
			var pe *menu.PriceError
			if errors.As(err, &pe) {
				c.JSON(http.StatusBadRequest, gin.H{"error": pe.Msg, "code": pe.Code})
				return
			}
			serverError(c, err)
			return
		}
		lines = append(lines, line)
		subtotal += line.LineTotal
	}

	ship := shippingFee(settings, req.Fulfillment, subtotal)

	c.JSON(http.StatusOK, gin.H{
		"items":        lines,
		"subtotal":     subtotal,
		"shipping_fee": ship,
		"total":        subtotal + ship,
		"is_open_now":  settings.IsOpenAt(h.now()),
	})
}

// shippingFee: ăn tại chỗ và tự tới lấy luôn miễn phí.
// Quán hiện để default_ship_fee = 0 (miễn phí ship), nhưng vẫn đọc từ cài đặt
// để sau này chủ quán bật phí ship ở trang Admin mà không phải sửa code.
func shippingFee(s store.Settings, fulfillment string, subtotal int) int {
	if fulfillment != "delivery" {
		return 0
	}
	if s.FreeShipThreshold > 0 && subtotal >= s.FreeShipThreshold {
		return 0
	}
	return s.DefaultShipFee
}

func serverError(c *gin.Context, err error) {
	c.Error(err) //nolint:errcheck // gin gom lỗi để middleware logger ghi lại
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi hệ thống, vui lòng thử lại"})
}
