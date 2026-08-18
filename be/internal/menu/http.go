package menu

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"banhcuon/internal/platform/httpx"
)

type API struct{ svc *Service }

func NewAPI(svc *Service) *API { return &API{svc: svc} }

func (a *API) Register(r *gin.RouterGroup) {
	r.GET("/categories", a.Categories)
	r.GET("/products", a.Products)
	r.GET("/products/:slug", a.ProductBySlug)
}

func (a *API) Categories(c *gin.Context) {
	cats, err := a.svc.All(c.Request.Context())
	if err != nil {
		httpx.ServerError(c, err)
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
	Product
	PriceMin int `json:"price_min"`
	PriceMax int `json:"price_max"`
}

func view(p Product) productView {
	min, max := PriceRange(p)
	return productView{Product: p, PriceMin: min, PriceMax: max}
}

// GET /products?category=banh-cuon&featured=1
func (a *API) Products(c *gin.Context) {
	cats, err := a.svc.All(c.Request.Context())
	if err != nil {
		httpx.ServerError(c, err)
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

func (a *API) ProductBySlug(c *gin.Context) {
	p, err := a.svc.ProductBySlug(c.Request.Context(), c.Param("slug"))
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(c, "Không tìm thấy món này")
		return
	}
	if err != nil {
		httpx.ServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, view(p))
}
