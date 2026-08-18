// Package shop giữ mọi sự thật về *bản thân quán*: tên, giờ mở cửa, phí ship,
// tài khoản ngân hàng, và câu trả lời cho "bây giờ có nhận đơn không".
//
// Module này không biết món ăn hay đơn hàng là gì. Module khác muốn hỏi nó thì
// gọi Service, không bao giờ chạm store của nó (store là kiểu không xuất khẩu).
package shop

import "time"

type Settings struct {
	StoreName         string `json:"store_name"`
	Hotline           string `json:"hotline"`
	Address           string `json:"address"`
	LogoURL           string `json:"logo_url"`
	IsAcceptingOrders bool   `json:"is_accepting_orders"`
	OpenTime          string `json:"open_time"`  // "06:00:00"
	CloseTime         string `json:"close_time"` // "11:00:00"
	MinOrderAmount    int    `json:"min_order_amount"`
	DefaultShipFee    int    `json:"default_ship_fee"`
	FreeShipThreshold int    `json:"free_ship_threshold"`
	BankName          string `json:"bank_name"`
	BankAccountNo     string `json:"bank_account_no"`
	BankAccountName   string `json:"bank_account_name"`
}

// IsOpenAt cho biết quán có đang nhận đơn tại thời điểm now hay không.
// Nút "Tạm dừng nhận đơn" ở admin có quyền cao hơn khung giờ mở cửa.
func (s Settings) IsOpenAt(now time.Time) bool {
	if !s.IsAcceptingOrders {
		return false
	}
	open, err1 := parseClock(s.OpenTime)
	close_, err2 := parseClock(s.CloseTime)
	if err1 != nil || err2 != nil {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	if open <= close_ {
		return cur >= open && cur < close_
	}
	// Khung giờ vắt qua nửa đêm (hiện chưa dùng, nhưng để sẵn cho ca đêm).
	return cur >= open || cur < close_
}

func parseClock(v string) (int, error) {
	t, err := time.Parse("15:04:05", v)
	if err != nil {
		if t, err = time.Parse("15:04", v); err != nil {
			return 0, err
		}
	}
	return t.Hour()*60 + t.Minute(), nil
}
