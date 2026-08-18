package shop

import (
	"context"
	"database/sql"
	"fmt"
)

// store không xuất khẩu: đó là cách Go *bắt buộc* module khác phải đi qua
// Service thay vì tự viết SQL vào bảng của module này.
type store struct{ db *sql.DB }

func (s *store) settings(ctx context.Context) (Settings, error) {
	var out Settings
	var hotline, address, logo, bankName, bankNo, bankAcc sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT store_name, hotline, address, logo_url, is_accepting_orders,
		       open_time, close_time, min_order_amount, default_ship_fee,
		       free_ship_threshold, bank_name, bank_account_no, bank_account_name
		FROM store_settings WHERE id = 1`,
	).Scan(&out.StoreName, &hotline, &address, &logo, &out.IsAcceptingOrders,
		&out.OpenTime, &out.CloseTime, &out.MinOrderAmount, &out.DefaultShipFee,
		&out.FreeShipThreshold, &bankName, &bankNo, &bankAcc)
	if err != nil {
		return Settings{}, fmt.Errorf("đọc store_settings: %w", err)
	}
	out.Hotline, out.Address, out.LogoURL = hotline.String, address.String, logo.String
	out.BankName, out.BankAccountNo, out.BankAccountName = bankName.String, bankNo.String, bankAcc.String
	return out, nil
}
