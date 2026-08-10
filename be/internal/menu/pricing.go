package menu

import (
	"fmt"
	"sort"
)

// MaxQuantity giới hạn số suất trên một dòng, chặn đơn ảo kiểu "999 suất".
const MaxQuantity = 99

// PriceError là lỗi nghiệp vụ khi tính giá. Handler map nó sang HTTP 400
// và trả Msg thẳng cho người dùng, nên Msg luôn viết bằng tiếng Việt.
type PriceError struct {
	Code string
	Msg  string
}

func (e *PriceError) Error() string { return e.Msg }

func priceErr(code, format string, a ...any) *PriceError {
	return &PriceError{Code: code, Msg: fmt.Sprintf(format, a...)}
}

// ChosenOption là một lựa chọn đã được xác thực, kèm giá tại thời điểm tính.
// Nó được ghi thẳng (snapshot) vào bảng order_item_options.
type ChosenOption struct {
	GroupID    int64  `json:"group_id"`
	GroupName  string `json:"group_name"`
	GroupCode  string `json:"group_code"`
	OptionID   int64  `json:"option_id"`
	OptionName string `json:"option_name"`
	OptionCode string `json:"option_code"`
	PriceDelta int    `json:"price_delta"`
}

// ItemPrice là kết quả tính giá cho một dòng trong giỏ.
type ItemPrice struct {
	ProductID    int64          `json:"product_id"`
	ProductName  string         `json:"product_name"`
	IsCombo      bool           `json:"is_combo"`
	BasePrice    int            `json:"base_price"`
	OptionsPrice int            `json:"options_price"`
	UnitPrice    int            `json:"unit_price"`
	Quantity     int            `json:"quantity"`
	LineTotal    int            `json:"line_total"`
	Options      []ChosenOption `json:"options"`
	// Label dùng cho phiếu bếp: "Bánh cuốn × 3 — Thịt + mộc nhĩ, Nhiều nhân"
	Label string `json:"label"`
}

// CalcItemPrice là nguồn chân lý duy nhất về giá.
//
// Frontend chỉ gửi lên productID, danh sách optionID và số lượng — không bao
// giờ gửi giá. Mọi con số ở đây đều đọc từ Product đã nạp từ database.
//
// Công thức: unitPrice = BasePrice + Σ(PriceDelta của các option hợp lệ)
//
//	Bánh cuốn thịt nhiều nhân = 3.000 + 1.000 + 1.000 = 5.000
//	Đầy đủ trứng tái, thịt + mộc nhĩ, nhiều nhân = 26.000 + 4.000 + 4.000 = 34.000
func CalcItemPrice(p Product, optionIDs []int64, quantity int) (ItemPrice, error) {
	if quantity < 1 || quantity > MaxQuantity {
		return ItemPrice{}, priceErr("invalid_quantity",
			"Số lượng phải từ 1 đến %d", MaxQuantity)
	}
	if !p.Available {
		return ItemPrice{}, priceErr("product_unavailable",
			"Món %q đã hết, vui lòng chọn món khác", p.Name)
	}

	// Lập chỉ mục mọi option hợp lệ của món này.
	byID := make(map[int64]Option)
	for _, g := range p.Groups {
		for _, o := range g.Options {
			byID[o.ID] = o
		}
	}

	// Gom lựa chọn theo nhóm, loại bỏ trùng lặp.
	selected := make(map[int64][]Option, len(p.Groups))
	seen := make(map[int64]bool, len(optionIDs))
	for _, id := range optionIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		o, ok := byID[id]
		if !ok {
			return ItemPrice{}, priceErr("unknown_option",
				"Tuỳ chọn không hợp lệ cho món %q", p.Name)
		}
		if !o.Available {
			return ItemPrice{}, priceErr("option_unavailable",
				"Tuỳ chọn %q đã hết", o.Name)
		}
		selected[o.GroupID] = append(selected[o.GroupID], o)
	}

	// Nhóm "Lượng nhân" chỉ áp dụng khi đã chọn nhân khác Chay, nên phải biết
	// lựa chọn của nhóm "Nhân" trước khi duyệt các nhóm còn lại.
	nhanCode := ""
	if g := p.group(GroupNhan); g != nil {
		if opts := selected[g.ID]; len(opts) > 0 {
			nhanCode = opts[0].Code
		}
	}

	optionsPrice := 0
	chosen := make([]ChosenOption, 0, len(optionIDs))

	for _, g := range p.Groups {
		sel := selected[g.ID]

		if !groupApplicable(g, nhanCode) {
			if len(sel) > 0 {
				// Từ chối thẳng thay vì âm thầm bỏ qua: nếu bỏ qua, bếp sẽ
				// nhận phiếu mâu thuẫn kiểu "chay, nhiều nhân".
				return ItemPrice{}, priceErr("option_not_applicable",
					"Không chọn được %q khi nhân là %q", g.Name, nhanLabel(p, nhanCode))
			}
			continue
		}

		if len(sel) < g.MinSelect {
			return ItemPrice{}, priceErr("missing_option",
				"Vui lòng chọn %q cho món %q", g.Name, p.Name)
		}
		if len(sel) > g.MaxSelect {
			return ItemPrice{}, priceErr("too_many_options",
				"Nhóm %q chỉ được chọn tối đa %d lựa chọn", g.Name, g.MaxSelect)
		}

		for _, o := range sel {
			optionsPrice += o.PriceDelta
			chosen = append(chosen, ChosenOption{
				GroupID:    g.ID,
				GroupName:  g.Name,
				GroupCode:  g.Code,
				OptionID:   o.ID,
				OptionName: o.Name,
				OptionCode: o.Code,
				PriceDelta: o.PriceDelta,
			})
		}
	}

	unit := p.BasePrice + optionsPrice
	if unit < 0 {
		return ItemPrice{}, priceErr("negative_price", "Giá món không hợp lệ")
	}

	item := ItemPrice{
		ProductID:    p.ID,
		ProductName:  p.Name,
		IsCombo:      p.IsCombo,
		BasePrice:    p.BasePrice,
		OptionsPrice: optionsPrice,
		UnitPrice:    unit,
		Quantity:     quantity,
		LineTotal:    unit * quantity,
		Options:      chosen,
	}
	item.Label = buildLabel(p.Name, quantity, chosen)
	return item, nil
}

// groupApplicable quyết định một nhóm tuỳ chọn có áp dụng cho lựa chọn hiện tại không.
//
// Luật riêng của quán: "Lượng nhân" (Thường / Nhiều nhân) chỉ có nghĩa khi món
// CÓ nhân. Cột depends_on_option_id trong DB chỉ trỏ được tới một option, trong
// khi nhóm này phải hiện với cả "Thịt" lẫn "Thịt + mộc nhĩ" — nên luật thật nằm ở đây.
func groupApplicable(g OptionGroup, nhanCode string) bool {
	if g.Code == GroupLuongNhan {
		return nhanCode != "" && nhanCode != OptionChay
	}
	return true
}

func nhanLabel(p Product, code string) string {
	if code == "" {
		return "chưa chọn"
	}
	if g := p.group(GroupNhan); g != nil {
		for _, o := range g.Options {
			if o.Code == code {
				return o.Name
			}
		}
	}
	return code
}

// buildLabel sinh dòng chữ hiển thị trên màn hình trạm.
// Nhân viên đọc dòng này giữa lúc đông khách nên nó phải ngắn và đủ ý.
func buildLabel(name string, qty int, opts []ChosenOption) string {
	label := fmt.Sprintf("%s × %d", name, qty)
	if len(opts) == 0 {
		return label
	}
	parts := make([]string, 0, len(opts))
	for _, o := range opts {
		parts = append(parts, o.OptionName)
	}
	return label + " — " + joinComma(parts)
}

func joinComma(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}

// PriceRange trả về giá thấp nhất và cao nhất của một món, dùng cho thẻ menu
// ("từ 3.000đ"). Giá thấp nhất = mọi nhóm chọn option rẻ nhất.
func PriceRange(p Product) (min, max int) {
	min, max = p.BasePrice, p.BasePrice

	// Tính riêng cho từng lựa chọn nhân, vì "Lượng nhân" chỉ áp dụng với nhân
	// khác Chay — cộng gộp mù quáng sẽ ra giá không tồn tại trên thực đơn.
	nhan := p.group(GroupNhan)
	if nhan == nil {
		return min, max
	}

	first := true
	for _, o := range nhan.Options {
		if !o.Available {
			continue
		}
		total := p.BasePrice + o.PriceDelta
		if lg := p.group(GroupLuongNhan); lg != nil && groupApplicable(*lg, o.Code) {
			lo, hi := deltaRange(*lg)
			lowest, highest := total+lo, total+hi
			if first || lowest < min {
				min = lowest
			}
			if first || highest > max {
				max = highest
			}
		} else {
			if first || total < min {
				min = total
			}
			if first || total > max {
				max = total
			}
		}
		first = false
	}
	return min, max
}

func deltaRange(g OptionGroup) (lo, hi int) {
	deltas := make([]int, 0, len(g.Options))
	for _, o := range g.Options {
		if o.Available {
			deltas = append(deltas, o.PriceDelta)
		}
	}
	if len(deltas) == 0 {
		return 0, 0
	}
	sort.Ints(deltas)
	return deltas[0], deltas[len(deltas)-1]
}
