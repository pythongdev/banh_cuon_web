// Package integration giữ các test hồi quy về *ràng buộc của schema* — thứ
// không thuộc riêng module nào vì nó là hợp đồng DB↔BE (CLAUDE.md §8).
// Test của một module thì nằm trong chính thư mục module đó.
package integration

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"

	"banhcuon/internal/platform/testdb"
)

// Hồi quy F-01 — ràng buộc "mỗi bàn tối đa 1 phiên chưa thanh toán xong".
//
// Bản đầu của cột sinh `open_key` chỉ tính status = 'open'. Ngay khi quầy bấm thu
// tiền (open → billing) thì open_key thành NULL, UNIQUE nhả ra, và khách quét QR
// gọi thêm sẽ mở ra phiên thứ hai → suất đó rơi vào hoá đơn khác → thu thiếu tiền.
// Bản đúng nằm ở migration 000004_fix_open_key.up.sql.
//
// Test này chạy tuần tự — đủ để chứng minh biểu thức của cột sinh đúng.
// Phần đồng thời (10 goroutine cùng mở phiên) là F-18, làm khi có tầng service.
//
// Cần TEST_DB_DSN trỏ vào database đã migrate; không có thì bỏ qua.
func TestOpenKeyChanPhienThuHaiKhiBanDangBilling(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	tableID := taoBanTam(t, db)

	moPhien := func(code string) error {
		_, err := db.ExecContext(ctx,
			`INSERT INTO table_sessions (table_id, code, status) VALUES (?, ?, 'open')`,
			tableID, code)
		return err
	}
	doiTrangThai := func(t *testing.T, code, status string) {
		t.Helper()
		if _, err := db.ExecContext(ctx,
			`UPDATE table_sessions SET status = ?, closed_at = IF(? = 'closed', NOW(), NULL) WHERE code = ?`,
			status, status, code); err != nil {
			t.Fatalf("chuyển phiên %s sang %s: %v", code, status, err)
		}
	}

	code1 := "T-" + chuoiNgauNhien(t, 8)
	code2 := "T-" + chuoiNgauNhien(t, 8)

	if err := moPhien(code1); err != nil {
		t.Fatalf("mở phiên đầu tiên: %v", err)
	}

	// Quầy bấm thu tiền. Bàn vẫn còn nợ tiền, nên vẫn phải bị khoá.
	doiTrangThai(t, code1, "billing")

	err := moPhien(code2)
	if err == nil {
		t.Fatal("mở được phiên thứ hai trên bàn đang 'billing' — lỗi F-01 quay lại. " +
			"Kiểm tra migration 000004_fix_open_key đã chạy chưa: " +
			"open_key phải là IF(status IN ('open','billing'), table_id, NULL)")
	}
	var myErr *mysqldriver.MySQLError
	if !errors.As(err, &myErr) || myErr.Number != 1062 {
		t.Fatalf("muốn lỗi duplicate key (1062) từ uq_session_one_open, nhận: %v", err)
	}

	// Đóng phiên rồi thì bàn phải mở lại được — nếu không thì ràng buộc siết quá tay
	// và quán không bán được cho lượt khách tiếp theo.
	doiTrangThai(t, code1, "closed")
	if err := moPhien(code2); err != nil {
		t.Fatalf("phiên cũ đã 'closed' mà vẫn không mở lại được bàn: %v", err)
	}

	var open_key sql.NullInt64
	if err := db.QueryRowContext(ctx,
		`SELECT open_key FROM table_sessions WHERE code = ?`, code1).Scan(&open_key); err != nil {
		t.Fatalf("đọc open_key phiên đã đóng: %v", err)
	}
	if open_key.Valid {
		t.Errorf("phiên 'closed' phải có open_key = NULL, nhận %d", open_key.Int64)
	}
}

// taoBanTam tạo một bàn riêng cho test rồi dọn sạch sau khi xong.
// Không dùng bàn có sẵn: seed.sql chưa insert bàn nào (F-12), và test không được
// đụng vào dữ liệu thật của quán.
func taoBanTam(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	ctx := context.Background()
	name := "test-" + chuoiNgauNhien(t, 8)

	res, err := db.ExecContext(ctx,
		`INSERT INTO tables (name, qr_token, is_active) VALUES (?, ?, FALSE)`,
		name, chuoiNgauNhien(t, 32))
	if err != nil {
		t.Fatalf("tạo bàn tạm: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("lấy id bàn tạm: %v", err)
	}

	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM table_sessions WHERE table_id = ?`, id); err != nil {
			t.Errorf("dọn phiên của bàn tạm %d: %v", id, err)
		}
		if _, err := db.Exec(`DELETE FROM tables WHERE id = ?`, id); err != nil {
			t.Errorf("dọn bàn tạm %d: %v", id, err)
		}
	})
	return id
}

// chuoiNgauNhien trả về chuỗi hex độ dài n (n chẵn) — dùng cho tên và qr_token tạm.
func chuoiNgauNhien(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n/2)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("sinh chuỗi ngẫu nhiên: %v", err)
	}
	return hex.EncodeToString(b)
}
