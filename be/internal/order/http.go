package order

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"banhcuon/internal/menu"
	"banhcuon/internal/platform/httpx"
)

type API struct{ svc *Service }

func NewAPI(svc *Service) *API { return &API{svc: svc} }

func (a *API) Register(r *gin.RouterGroup) {
	r.POST("/orders/quote", a.Quote)
}

// POST /orders/quote — tính thử giá trước khi đặt.
func (a *API) Quote(c *gin.Context) {
	var req QuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "Dữ liệu không hợp lệ")
		return
	}

	res, err := a.svc.Quote(c.Request.Context(), req)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, res)
	case errors.Is(err, ErrProductNotFound):
		httpx.BadRequest(c, "Món không tồn tại")
	default:
		var pe *menu.PriceError
		if errors.As(err, &pe) {
			httpx.BadRequestCode(c, pe.Code, pe.Msg)
			return
		}
		httpx.ServerError(c, err)
	}
}
