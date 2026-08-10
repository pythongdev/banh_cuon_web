package store_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"banhcuon/internal/menu"
	"banhcuon/internal/store"
)

// Test tích hợp: cần MySQL đã chạy migration và nạp seed.
//
//	cd deploy && docker compose --env-file ../.env up -d
//	docker compose --env-file ../.env --profile tools run --rm seed
//	TEST_DB_DSN='banhcuon:changeme_app@tcp(127.0.0.1:3306)/banhcuon?parseTime=true&charset=utf8mb4' \
//	  go test ./internal/store/
//
// Không có TEST_DB_DSN thì bỏ qua, để `go test ./...` vẫn chạy được offline.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("bỏ qua: chưa đặt TEST_DB_DSN")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("mở database: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func loadMenu(t *testing.T) map[string]menu.Product {
	t.Helper()
	s := store.New(openTestDB(t))
	cats, err := s.Menu(context.Background())
	if err != nil {
		t.Fatalf("Menu(): %v", err)
	}
	out := map[string]menu.Product{}
	for _, c := range cats {
		for _, p := range c.Products {
			out[p.Slug] = p
		}
	}
	return out
}

// Hồi quy: từng có bug làm nhóm tuỳ chọn đầu tiên của mỗi món bị mất sạch
// option — do giữ con trỏ trỏ vào phần tử của slice đang append. Món nào cũng
// còn nhóm "Nhân" rỗng, nên giá luôn ra bằng giá chay.
func TestMoiNhomTuyChonDeuCoOption(t *testing.T) {
	products := loadMenu(t)
	if len(products) == 0 {
		t.Fatal("không nạp được món nào — đã chạy seed chưa?")
	}
	for slug, p := range products {
		for _, g := range p.Groups {
			if len(g.Options) == 0 {
				t.Errorf("%s: nhóm %q (%s) không có option nào", slug, g.Name, g.Code)
			}
		}
	}
}

// Bảng giá đọc thẳng từ database phải khớp bảng giá chính thức của quán.
func TestBangGiaTuDatabase(t *testing.T) {
	products := loadMenu(t)

	pick := func(t *testing.T, p menu.Product, groupCode, optionCode string) int64 {
		t.Helper()
		for _, g := range p.Groups {
			if g.Code != groupCode {
				continue
			}
			for _, o := range g.Options {
				if o.Code == optionCode {
					return o.ID
				}
			}
		}
		t.Fatalf("%s: không tìm thấy %s/%s", p.Slug, groupCode, optionCode)
		return 0
	}

	cases := []struct {
		slug, nhan, luong string
		want              int
	}{
		{"banh-cuon", "chay", "", 3000},
		{"banh-cuon", "thit", "thuong", 4000},
		{"banh-cuon", "thit", "nhieu", 5000},
		{"banh-cuon", "thit_mocnhi", "thuong", 4000},
		{"banh-cuon", "thit_mocnhi", "nhieu", 5000},
		{"trung-chin", "chay", "", 8000},
		{"trung-chin", "thit", "nhieu", 10000},
		{"trung-tai", "thit_mocnhi", "thuong", 9000},
		{"trung-vang", "thit", "nhieu", 10000},
		{"gio", "", "", 9000},
		{"day-du-trung-chin", "thit", "thuong", 30000},
		{"day-du-trung-tai", "thit_mocnhi", "nhieu", 34000},
		{"day-du-trung-vang", "chay", "", 26000},
	}

	for _, tc := range cases {
		t.Run(tc.slug+"/"+tc.nhan+"/"+tc.luong, func(t *testing.T) {
			p, ok := products[tc.slug]
			if !ok {
				t.Fatalf("thiếu món %q trong database", tc.slug)
			}
			var opts []int64
			if tc.nhan != "" {
				opts = append(opts, pick(t, p, menu.GroupNhan, tc.nhan))
			}
			if tc.luong != "" {
				opts = append(opts, pick(t, p, menu.GroupLuongNhan, tc.luong))
			}
			got, err := menu.CalcItemPrice(p, opts, 1)
			if err != nil {
				t.Fatalf("CalcItemPrice(): %v", err)
			}
			if got.UnitPrice != tc.want {
				t.Errorf("giá = %d, muốn %d", got.UnitPrice, tc.want)
			}
		})
	}
}

// Combo phải nạp đủ 3 thành phần để bếp nổ ra việc.
func TestComboCoDuThanhPhan(t *testing.T) {
	products := loadMenu(t)
	combo, ok := products["day-du-trung-tai"]
	if !ok {
		t.Fatal("thiếu combo đầy đủ trứng tái")
	}
	if len(combo.Components) != 3 {
		t.Fatalf("số thành phần = %d, muốn 3", len(combo.Components))
	}
	want := map[string]struct {
		qty      int
		inherits bool
	}{
		"Bánh cuốn": {3, true},
		"Trứng tái": {1, true},
		"Giò":       {1, false}, // giò không nhận tuỳ chọn nhân
	}
	for _, c := range combo.Components {
		w, ok := want[c.ProductName]
		if !ok {
			t.Errorf("thành phần lạ: %q", c.ProductName)
			continue
		}
		if c.Quantity != w.qty {
			t.Errorf("%s: số lượng = %d, muốn %d", c.ProductName, c.Quantity, w.qty)
		}
		if c.InheritsOptions != w.inherits {
			t.Errorf("%s: inherits_options = %v, muốn %v", c.ProductName, c.InheritsOptions, w.inherits)
		}
	}
}
