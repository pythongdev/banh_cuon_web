package menu

import (
	"errors"
	"testing"
)

// ---------------------------------------------------------------------------
// Fixture khớp đúng với code/be/migrations/seed.sql.
// ID option cố định để test đọc dễ hiểu:
//
//	x1 = Chay, x2 = Thịt, x3 = Thịt + mộc nhĩ
//	x7 = Thường, x8 = Nhiều nhân
//
// ---------------------------------------------------------------------------

// withNhan dựng một món có nhân: base là giá chay, delta là phụ thu nhân
// (cũng là phụ thu "nhiều nhân" — món lẻ 1.000, combo 4.000).
func withNhan(id int64, name string, base, delta int, isCombo bool) Product {
	g1, g2 := id*10+1, id*10+2
	return Product{
		ID: id, Name: name, BasePrice: base, Unit: "suất",
		IsCombo: isCombo, Available: true,
		Groups: []OptionGroup{
			{
				ID: g1, ProductID: id, Code: GroupNhan, Name: "Nhân",
				MinSelect: 1, MaxSelect: 1,
				Options: []Option{
					{ID: id*100 + 1, GroupID: g1, Code: OptionChay, Name: "Chay", PriceDelta: 0, Available: true, IsDefault: !isCombo},
					{ID: id*100 + 2, GroupID: g1, Code: OptionThit, Name: "Thịt", PriceDelta: delta, Available: true, IsDefault: isCombo},
					{ID: id*100 + 3, GroupID: g1, Code: OptionThitMocNhi, Name: "Thịt + mộc nhĩ", PriceDelta: delta, Available: true},
				},
			},
			{
				ID: g2, ProductID: id, Code: GroupLuongNhan, Name: "Lượng nhân",
				MinSelect: 1, MaxSelect: 1,
				Options: []Option{
					{ID: id*100 + 7, GroupID: g2, Code: OptionLuongThuong, Name: "Thường", PriceDelta: 0, Available: true, IsDefault: true},
					{ID: id*100 + 8, GroupID: g2, Code: OptionLuongNhieu, Name: "Nhiều nhân", PriceDelta: delta, Available: true},
				},
			},
		},
	}
}

var (
	banhCuon   = withNhan(1, "Bánh cuốn", 3000, 1000, false)
	trungChin  = withNhan(2, "Trứng chín", 8000, 1000, false)
	trungTai   = withNhan(3, "Trứng tái", 8000, 1000, false)
	trungVang  = withNhan(4, "Trứng vàng", 8000, 1000, false)
	comboChin  = withNhan(6, "Đầy đủ trứng chín", 26000, 4000, true)
	comboTai   = withNhan(7, "Đầy đủ trứng tái", 26000, 4000, true)
	comboVang  = withNhan(8, "Đầy đủ trứng vàng", 26000, 4000, true)

	// Giò không có tuỳ chọn nhân, giá cố định 9.000đ/chiếc.
	gio = Product{ID: 5, Name: "Giò", BasePrice: 9000, Unit: "chiếc", Available: true}
)

// opt trả về ID option theo mã, giúp test đọc như thực đơn thật.
func opt(p Product, groupCode, optionCode string) int64 {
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
	panic("fixture thiếu option " + groupCode + "/" + optionCode)
}

func nhan(p Product, code string) int64  { return opt(p, GroupNhan, code) }
func luong(p Product, code string) int64 { return opt(p, GroupLuongNhan, code) }

// ---------------------------------------------------------------------------
// Bảng giá chính thức của quán — mọi thay đổi giá phải cập nhật bảng này.
// ---------------------------------------------------------------------------

func TestBangGiaChinhThuc(t *testing.T) {
	cases := []struct {
		name    string
		product Product
		options []int64
		want    int
	}{
		{"Bánh cuốn chay", banhCuon, []int64{nhan(banhCuon, OptionChay)}, 3000},
		{"Bánh cuốn thịt thường", banhCuon,
			[]int64{nhan(banhCuon, OptionThit), luong(banhCuon, OptionLuongThuong)}, 4000},
		{"Bánh cuốn thịt nhiều nhân", banhCuon,
			[]int64{nhan(banhCuon, OptionThit), luong(banhCuon, OptionLuongNhieu)}, 5000},
		{"Bánh cuốn thịt+mộc nhĩ thường", banhCuon,
			[]int64{nhan(banhCuon, OptionThitMocNhi), luong(banhCuon, OptionLuongThuong)}, 4000},
		{"Bánh cuốn thịt+mộc nhĩ nhiều nhân", banhCuon,
			[]int64{nhan(banhCuon, OptionThitMocNhi), luong(banhCuon, OptionLuongNhieu)}, 5000},

		{"Trứng chín chay", trungChin, []int64{nhan(trungChin, OptionChay)}, 8000},
		{"Trứng chín thịt nhiều nhân", trungChin,
			[]int64{nhan(trungChin, OptionThit), luong(trungChin, OptionLuongNhieu)}, 10000},
		{"Trứng tái thịt+mộc nhĩ thường", trungTai,
			[]int64{nhan(trungTai, OptionThitMocNhi), luong(trungTai, OptionLuongThuong)}, 9000},
		{"Trứng vàng thịt nhiều nhân", trungVang,
			[]int64{nhan(trungVang, OptionThit), luong(trungVang, OptionLuongNhieu)}, 10000},
		{"Trứng vàng chay", trungVang, []int64{nhan(trungVang, OptionChay)}, 8000},

		{"Giò", gio, nil, 9000},

		{"Combo đầy đủ chín — chay", comboChin, []int64{nhan(comboChin, OptionChay)}, 26000},
		{"Combo đầy đủ chín — thịt thường", comboChin,
			[]int64{nhan(comboChin, OptionThit), luong(comboChin, OptionLuongThuong)}, 30000},
		{"Combo đầy đủ tái — thịt+mộc nhĩ nhiều nhân", comboTai,
			[]int64{nhan(comboTai, OptionThitMocNhi), luong(comboTai, OptionLuongNhieu)}, 34000},
		{"Combo đầy đủ vàng — thịt thường", comboVang,
			[]int64{nhan(comboVang, OptionThit), luong(comboVang, OptionLuongThuong)}, 30000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalcItemPrice(tc.product, tc.options, 1)
			if err != nil {
				t.Fatalf("CalcItemPrice() lỗi bất ngờ: %v", err)
			}
			if got.UnitPrice != tc.want {
				t.Errorf("giá đơn vị = %d, muốn %d", got.UnitPrice, tc.want)
			}
			if got.LineTotal != tc.want {
				t.Errorf("thành tiền = %d, muốn %d", got.LineTotal, tc.want)
			}
		})
	}
}

func TestNhieuNhanKhongApDungChoChay(t *testing.T) {
	_, err := CalcItemPrice(banhCuon, []int64{
		nhan(banhCuon, OptionChay),
		luong(banhCuon, OptionLuongNhieu),
	}, 1)

	var pe *PriceError
	if !errors.As(err, &pe) {
		t.Fatalf("muốn PriceError, nhận %v", err)
	}
	if pe.Code != "option_not_applicable" {
		t.Errorf("mã lỗi = %q, muốn %q", pe.Code, "option_not_applicable")
	}
}

func TestChayKhongCanChonLuongNhan(t *testing.T) {
	got, err := CalcItemPrice(banhCuon, []int64{nhan(banhCuon, OptionChay)}, 1)
	if err != nil {
		t.Fatalf("chay lẽ ra hợp lệ mà không cần lượng nhân: %v", err)
	}
	if got.UnitPrice != 3000 {
		t.Errorf("giá = %d, muốn 3000", got.UnitPrice)
	}
	if len(got.Options) != 1 {
		t.Errorf("số tuỳ chọn = %d, muốn 1 (chỉ Nhân)", len(got.Options))
	}
}

func TestThieuLuaChonNhan(t *testing.T) {
	_, err := CalcItemPrice(banhCuon, nil, 1)
	var pe *PriceError
	if !errors.As(err, &pe) || pe.Code != "missing_option" {
		t.Fatalf("muốn missing_option, nhận %v", err)
	}
}

func TestThieuLuongNhanKhiCoNhan(t *testing.T) {
	_, err := CalcItemPrice(banhCuon, []int64{nhan(banhCuon, OptionThit)}, 1)
	var pe *PriceError
	if !errors.As(err, &pe) || pe.Code != "missing_option" {
		t.Fatalf("chọn thịt mà thiếu lượng nhân thì phải báo lỗi, nhận %v", err)
	}
}

func TestOptionKhongThuocMon(t *testing.T) {
	// Gửi option của trứng chín cho bánh cuốn.
	_, err := CalcItemPrice(banhCuon, []int64{nhan(trungChin, OptionThit)}, 1)
	var pe *PriceError
	if !errors.As(err, &pe) || pe.Code != "unknown_option" {
		t.Fatalf("muốn unknown_option, nhận %v", err)
	}
}

func TestChonHaiNhanBiTuChoi(t *testing.T) {
	_, err := CalcItemPrice(banhCuon, []int64{
		nhan(banhCuon, OptionThit),
		nhan(banhCuon, OptionThitMocNhi),
		luong(banhCuon, OptionLuongThuong),
	}, 1)
	var pe *PriceError
	if !errors.As(err, &pe) || pe.Code != "too_many_options" {
		t.Fatalf("muốn too_many_options, nhận %v", err)
	}
}

func TestOptionTrungLapKhongCongHaiLan(t *testing.T) {
	ids := []int64{
		nhan(banhCuon, OptionThit),
		nhan(banhCuon, OptionThit), // gửi trùng
		luong(banhCuon, OptionLuongNhieu),
	}
	got, err := CalcItemPrice(banhCuon, ids, 1)
	if err != nil {
		t.Fatalf("lỗi bất ngờ: %v", err)
	}
	if got.UnitPrice != 5000 {
		t.Errorf("giá = %d, muốn 5000 (không cộng trùng phụ thu)", got.UnitPrice)
	}
}

func TestMonHetHang(t *testing.T) {
	p := banhCuon
	p.Available = false
	_, err := CalcItemPrice(p, []int64{nhan(p, OptionChay)}, 1)
	var pe *PriceError
	if !errors.As(err, &pe) || pe.Code != "product_unavailable" {
		t.Fatalf("muốn product_unavailable, nhận %v", err)
	}
}

func TestSoLuongKhongHopLe(t *testing.T) {
	for _, qty := range []int{0, -1, MaxQuantity + 1} {
		_, err := CalcItemPrice(banhCuon, []int64{nhan(banhCuon, OptionChay)}, qty)
		var pe *PriceError
		if !errors.As(err, &pe) || pe.Code != "invalid_quantity" {
			t.Errorf("qty=%d: muốn invalid_quantity, nhận %v", qty, err)
		}
	}
}

func TestThanhTienNhanSoLuong(t *testing.T) {
	got, err := CalcItemPrice(comboTai, []int64{
		nhan(comboTai, OptionThitMocNhi),
		luong(comboTai, OptionLuongNhieu),
	}, 2)
	if err != nil {
		t.Fatalf("lỗi bất ngờ: %v", err)
	}
	if got.UnitPrice != 34000 {
		t.Fatalf("giá đơn vị = %d, muốn 34000", got.UnitPrice)
	}
	if got.LineTotal != 68000 {
		t.Errorf("thành tiền = %d, muốn 68000", got.LineTotal)
	}
}

func TestLabelChoManHinhBep(t *testing.T) {
	got, _ := CalcItemPrice(banhCuon, []int64{
		nhan(banhCuon, OptionThitMocNhi),
		luong(banhCuon, OptionLuongNhieu),
	}, 3)
	want := "Bánh cuốn × 3 — Thịt + mộc nhĩ, Nhiều nhân"
	if got.Label != want {
		t.Errorf("label = %q, muốn %q", got.Label, want)
	}
}

func TestPriceRange(t *testing.T) {
	cases := []struct {
		name             string
		p                Product
		wantMin, wantMax int
	}{
		{"Bánh cuốn", banhCuon, 3000, 5000},
		{"Trứng chín", trungChin, 8000, 10000},
		{"Giò", gio, 9000, 9000},
		{"Combo", comboChin, 26000, 34000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			min, max := PriceRange(tc.p)
			if min != tc.wantMin || max != tc.wantMax {
				t.Errorf("khoảng giá = %d–%d, muốn %d–%d", min, max, tc.wantMin, tc.wantMax)
			}
		})
	}
}
