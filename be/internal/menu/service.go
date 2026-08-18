package menu

import (
	"context"
	"database/sql"
)

// Service là mặt tiền công khai của module menu. Module khác (order, sau này
// là report, vision) chỉ được nói chuyện với thực đơn qua đây.
type Service struct{ st *store }

func NewService(db *sql.DB) *Service { return &Service{st: &store{db: db}} }

// All trả về toàn bộ thực đơn theo danh mục.
func (s *Service) All(ctx context.Context) ([]Category, error) { return s.st.all(ctx) }

// ProductsByID nạp các món cần thiết để tính giá một đơn hàng.
func (s *Service) ProductsByID(ctx context.Context, ids []int64) (map[int64]Product, error) {
	all, err := s.st.all(ctx)
	if err != nil {
		return nil, err
	}
	want := make(map[int64]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	out := make(map[int64]Product, len(ids))
	for _, c := range all {
		for _, p := range c.Products {
			if want[p.ID] {
				out[p.ID] = p
			}
		}
	}
	return out, nil
}

// ProductBySlug trả về sql.ErrNoRows khi không có món nào khớp.
func (s *Service) ProductBySlug(ctx context.Context, slug string) (Product, error) {
	all, err := s.st.all(ctx)
	if err != nil {
		return Product{}, err
	}
	for _, c := range all {
		for _, p := range c.Products {
			if p.Slug == slug {
				return p, nil
			}
		}
	}
	return Product{}, sql.ErrNoRows
}
