package shop

import (
	"context"
	"database/sql"
	"time"
)

// Service là *toàn bộ* mặt tiền công khai của module shop.
type Service struct {
	st  *store
	loc *time.Location
}

func NewService(db *sql.DB, loc *time.Location) *Service {
	return &Service{st: &store{db: db}, loc: loc}
}

func (s *Service) Settings(ctx context.Context) (Settings, error) {
	return s.st.settings(ctx)
}

// Now là giờ quán, không phải giờ máy chủ — quán ở Asia/Ho_Chi_Minh.
func (s *Service) Now() time.Time { return time.Now().In(s.loc) }

func (s *Service) IsOpenNow(ctx context.Context) (bool, error) {
	st, err := s.st.settings(ctx)
	if err != nil {
		return false, err
	}
	return st.IsOpenAt(s.Now()), nil
}

// ShippingFee: ăn tại chỗ và tự tới lấy luôn miễn phí.
// Quán hiện để default_ship_fee = 0 (miễn phí ship), nhưng vẫn đọc từ cài đặt
// để sau này chủ quán bật phí ship ở trang Admin mà không phải sửa code.
func (s *Service) ShippingFee(ctx context.Context, fulfillment string, subtotal int) (int, error) {
	if fulfillment != "delivery" {
		return 0, nil
	}
	st, err := s.st.settings(ctx)
	if err != nil {
		return 0, err
	}
	if st.FreeShipThreshold > 0 && subtotal >= st.FreeShipThreshold {
		return 0, nil
	}
	return st.DefaultShipFee, nil
}
