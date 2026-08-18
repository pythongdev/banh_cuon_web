package shop

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"banhcuon/internal/platform/httpx"
)

type API struct{ svc *Service }

func NewAPI(svc *Service) *API { return &API{svc: svc} }

func (a *API) Register(r *gin.RouterGroup) {
	r.GET("/settings", a.Settings)
}

// GET /settings — frontend gọi đầu tiên để biết quán có đang nhận đơn không.
func (a *API) Settings(c *gin.Context) {
	st, err := a.svc.Settings(c.Request.Context())
	if err != nil {
		httpx.ServerError(c, err)
		return
	}
	now := a.svc.Now()
	// Không lộ thông tin ngân hàng ở endpoint công khai —
	// chỉ trả khi khách đã tới bước thanh toán.
	c.JSON(http.StatusOK, gin.H{
		"store_name":  st.StoreName,
		"hotline":     st.Hotline,
		"address":     st.Address,
		"logo_url":    st.LogoURL,
		"open_time":   st.OpenTime,
		"close_time":  st.CloseTime,
		"is_open_now": st.IsOpenAt(now),
		"server_time": now.Format(time.RFC3339),
		"ship_fee":    st.DefaultShipFee,
		"min_order":   st.MinOrderAmount,
	})
}
