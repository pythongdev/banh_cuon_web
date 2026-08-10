// Package menu chứa mô hình thực đơn và toàn bộ logic tính giá.
//
// Các hàm trong package này KHÔNG chạm vào database — chúng nhận Product đã
// nạp sẵn. Nhờ vậy logic tính tiền test được bằng unit test thuần, không cần
// dựng MySQL, và cùng một hàm dùng chung cho cả /orders/quote lẫn /orders.
package menu

// Mã nhóm tuỳ chọn. Trùng với cột product_option_groups.code trong seed.sql.
const (
	GroupNhan      = "nhan"
	GroupLuongNhan = "luong_nhan"
)

// Mã lựa chọn. Trùng với cột product_options.code trong seed.sql.
const (
	OptionChay        = "chay"
	OptionThit        = "thit"
	OptionThitMocNhi  = "thit_mocnhi"
	OptionLuongThuong = "thuong"
	OptionLuongNhieu  = "nhieu"
)

// Trạm làm việc trong quán.
const (
	StationQuay      = "quay"
	StationTrangBanh = "trang_banh"
	StationGapBanh   = "gap_banh"
	StationCanh      = "canh"
	StationDonBan    = "don_ban"
)

type Option struct {
	ID         int64  `json:"id"`
	GroupID    int64  `json:"group_id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	PriceDelta int    `json:"price_delta"`
	IsDefault  bool   `json:"is_default"`
	Available  bool   `json:"is_available"`
}

type OptionGroup struct {
	ID        int64    `json:"id"`
	ProductID int64    `json:"product_id"`
	Code      string   `json:"code"`
	Name      string   `json:"name"`
	MinSelect int      `json:"min_select"`
	MaxSelect int      `json:"max_select"`
	// DependsOnOptionID là gợi ý cho frontend biết nên ẩn nhóm này khi nào.
	// Luật thực thi nằm ở groupApplicable() — xem pricing.go.
	DependsOnOptionID *int64   `json:"depends_on_option_id,omitempty"`
	Options           []Option `json:"options"`
}

// Component là một thành phần của combo, dùng để nổ combo thành việc cho bếp.
type Component struct {
	ProductID       int64  `json:"product_id"`
	ProductName     string `json:"product_name"`
	Quantity        int    `json:"quantity"`
	InheritsOptions bool   `json:"inherits_options"`
	Stations        []string
}

type Product struct {
	ID          int64         `json:"id"`
	CategoryID  int64         `json:"category_id"`
	Name        string        `json:"name"`
	Slug        string        `json:"slug"`
	Description string        `json:"description,omitempty"`
	ImageURL    string        `json:"image_url,omitempty"`
	BasePrice   int           `json:"base_price"`
	Unit        string        `json:"unit"`
	IsCombo     bool          `json:"is_combo"`
	Available   bool          `json:"is_available"`
	Featured    bool          `json:"is_featured"`
	Groups      []OptionGroup `json:"option_groups"`
	Components  []Component   `json:"components,omitempty"`
	Stations    []string      `json:"-"`
}

type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	SortOrder int       `json:"sort_order"`
	Products  []Product `json:"products,omitempty"`
}

// group trả về nhóm tuỳ chọn theo mã, nil nếu món không có nhóm đó.
func (p Product) group(code string) *OptionGroup {
	for i := range p.Groups {
		if p.Groups[i].Code == code {
			return &p.Groups[i]
		}
	}
	return nil
}
