package menu

import (
	"context"
	"database/sql"
	"fmt"
)

// store không xuất khẩu — module khác muốn dữ liệu thực đơn thì gọi Service.
// Menu của quán chỉ có 8 món nên nạp toàn bộ bằng 5 câu SELECT rồi ghép ở Go
// là cách đơn giản và nhanh nhất — không cần JOIN lồng nhau.
type store struct{ db *sql.DB }

// all trả về toàn bộ thực đơn, gồm cả món đang tạm hết (kèm cờ is_available)
// để frontend hiển thị mờ thay vì giấu đi.
func (s *store) all(ctx context.Context) ([]Category, error) {
	products, err := s.loadProducts(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*Product, len(products))
	for i := range products {
		byID[products[i].ID] = &products[i]
	}
	if err := s.attachOptions(ctx, byID); err != nil {
		return nil, err
	}
	if err := s.attachComponents(ctx, byID); err != nil {
		return nil, err
	}
	if err := s.attachStations(ctx, byID); err != nil {
		return nil, err
	}

	cats, err := s.loadCategories(ctx)
	if err != nil {
		return nil, err
	}
	idx := make(map[int64]int, len(cats))
	for i, c := range cats {
		idx[c.ID] = i
	}
	for i := range products {
		if j, ok := idx[products[i].CategoryID]; ok {
			cats[j].Products = append(cats[j].Products, products[i])
		}
	}
	return cats, nil
}

func (s *store) loadCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, slug, sort_order
		FROM categories WHERE is_active = TRUE
		ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("đọc categories: %w", err)
	}
	defer rows.Close() //nolint:errcheck // Close trả đúng lỗi mà rows.Err() bên dưới đã bắt

	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *store) loadProducts(ctx context.Context) ([]Product, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, category_id, name, slug, description, image_url,
		       base_price, unit, is_combo, is_available, is_featured
		FROM products
		ORDER BY category_id, sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("đọc products: %w", err)
	}
	defer rows.Close() //nolint:errcheck // Close trả đúng lỗi mà rows.Err() bên dưới đã bắt

	var out []Product
	for rows.Next() {
		var p Product
		var desc, img sql.NullString
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Slug, &desc, &img,
			&p.BasePrice, &p.Unit, &p.IsCombo, &p.Available, &p.Featured); err != nil {
			return nil, err
		}
		p.Description, p.ImageURL = desc.String, img.String
		p.Groups = []OptionGroup{}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *store) attachOptions(ctx context.Context, byID map[int64]*Product) error {
	groupRows, err := s.db.QueryContext(ctx, `
		SELECT id, product_id, name, code, min_select, max_select,
		       depends_on_option_id, sort_order
		FROM product_option_groups
		ORDER BY product_id, sort_order, id`)
	if err != nil {
		return fmt.Errorf("đọc product_option_groups: %w", err)
	}
	defer groupRows.Close() //nolint:errcheck // Close trả đúng lỗi mà groupRows.Err() bên dưới đã bắt

	// Giữ mỗi group ở một struct cấp phát riêng. KHÔNG lưu con trỏ trỏ vào
	// phần tử của slice: lần append sau sẽ cấp phát lại mảng và con trỏ cũ
	// thành ra trỏ vào mảng đã bỏ đi, làm mất toàn bộ option gắn vào nó.
	groupIdx := map[int64]*OptionGroup{}
	byProduct := map[int64][]*OptionGroup{}
	var order []int64

	for groupRows.Next() {
		g := &OptionGroup{Options: []Option{}}
		var dep sql.NullInt64
		var sortOrder int
		if err := groupRows.Scan(&g.ID, &g.ProductID, &g.Name, &g.Code,
			&g.MinSelect, &g.MaxSelect, &dep, &sortOrder); err != nil {
			return err
		}
		if dep.Valid {
			v := dep.Int64
			g.DependsOnOptionID = &v
		}
		if _, ok := byID[g.ProductID]; !ok {
			continue
		}
		groupIdx[g.ID] = g
		if _, seen := byProduct[g.ProductID]; !seen {
			order = append(order, g.ProductID)
		}
		byProduct[g.ProductID] = append(byProduct[g.ProductID], g)
	}
	if err := groupRows.Err(); err != nil {
		return err
	}

	optRows, err := s.db.QueryContext(ctx, `
		SELECT id, group_id, name, code, price_delta, is_default, is_available
		FROM product_options
		ORDER BY group_id, sort_order, id`)
	if err != nil {
		return fmt.Errorf("đọc product_options: %w", err)
	}
	defer optRows.Close() //nolint:errcheck // Close trả đúng lỗi mà optRows.Err() bên dưới đã bắt

	for optRows.Next() {
		var o Option
		if err := optRows.Scan(&o.ID, &o.GroupID, &o.Name, &o.Code,
			&o.PriceDelta, &o.IsDefault, &o.Available); err != nil {
			return err
		}
		if g, ok := groupIdx[o.GroupID]; ok {
			g.Options = append(g.Options, o)
		}
	}
	if err := optRows.Err(); err != nil {
		return err
	}

	// Gắn group vào product sau khi đã nạp xong option.
	for _, pid := range order {
		p := byID[pid]
		for _, g := range byProduct[pid] {
			p.Groups = append(p.Groups, *g)
		}
	}
	return nil
}

func (s *store) attachComponents(ctx context.Context, byID map[int64]*Product) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT pc.combo_product_id, pc.component_product_id, p.name,
		       pc.quantity, pc.inherits_options
		FROM product_components pc
		JOIN products p ON p.id = pc.component_product_id
		ORDER BY pc.combo_product_id, pc.sort_order, pc.id`)
	if err != nil {
		return fmt.Errorf("đọc product_components: %w", err)
	}
	defer rows.Close() //nolint:errcheck // Close trả đúng lỗi mà rows.Err() bên dưới đã bắt

	for rows.Next() {
		var comboID int64
		var c Component
		if err := rows.Scan(&comboID, &c.ProductID, &c.ProductName,
			&c.Quantity, &c.InheritsOptions); err != nil {
			return err
		}
		if p, ok := byID[comboID]; ok {
			p.Components = append(p.Components, c)
		}
	}
	return rows.Err()
}

func (s *store) attachStations(ctx context.Context, byID map[int64]*Product) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT product_id, station FROM product_stations
		ORDER BY product_id, step_order`)
	if err != nil {
		return fmt.Errorf("đọc product_stations: %w", err)
	}
	defer rows.Close() //nolint:errcheck // Close trả đúng lỗi mà rows.Err() bên dưới đã bắt

	stations := map[int64][]string{}
	for rows.Next() {
		var pid int64
		var st string
		if err := rows.Scan(&pid, &st); err != nil {
			return err
		}
		stations[pid] = append(stations[pid], st)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, p := range byID {
		p.Stations = stations[id]
	}
	// Combo thừa hưởng trạm từ chính các thành phần của nó — xem màn hình bếp.
	for _, p := range byID {
		for i, c := range p.Components {
			p.Components[i].Stations = stations[c.ProductID]
		}
	}
	return nil
}
