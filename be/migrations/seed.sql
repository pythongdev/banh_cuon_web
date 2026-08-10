-- Dữ liệu thật của Bánh cuốn Bà Thanh Cao Bằng.
-- Chạy sau khi `migrate up`. An toàn khi chạy lại (xoá sạch rồi nạp lại menu).

SET FOREIGN_KEY_CHECKS = 0;
TRUNCATE TABLE product_stations;
TRUNCATE TABLE product_components;
TRUNCATE TABLE product_options;
TRUNCATE TABLE product_option_groups;
TRUNCATE TABLE products;
TRUNCATE TABLE categories;
SET FOREIGN_KEY_CHECKS = 1;

-- ============================== DANH MỤC ==============================
INSERT INTO categories (id, name, slug, sort_order) VALUES
  (1, 'Bánh cuốn', 'banh-cuon', 1),
  (2, 'Ăn kèm',    'an-kem',    2),
  (3, 'Combo',     'combo',     3);

-- ============================== MÓN ==============================
-- base_price = GIÁ CHAY. Nhân và lượng nhân cộng thêm qua option.
INSERT INTO products (id, category_id, name, slug, base_price, unit, is_combo, is_featured, sort_order, description) VALUES
  (1, 1, 'Bánh cuốn',  'banh-cuon',   3000, 'suất',  FALSE, TRUE,  1, 'Bánh cuốn tráng nóng'),
  (2, 1, 'Trứng chín', 'trung-chin',  8000, 'suất',  FALSE, TRUE,  2, 'Bánh cuốn trứng, trứng chín'),
  (3, 1, 'Trứng tái',  'trung-tai',   8000, 'suất',  FALSE, FALSE, 3, 'Bánh cuốn trứng, trứng lòng đào'),
  (4, 1, 'Trứng vàng', 'trung-vang',  8000, 'suất',  FALSE, FALSE, 4, 'Bánh cuốn trứng vàng'),
  (5, 2, 'Giò',        'gio',         9000, 'chiếc', FALSE, FALSE, 1, 'Giò lụa, 1 chiếc'),
  -- Combo = 3 bánh cuốn + 1 trứng + 1 giò.
  -- base_price = giá CHAY = 3×3.000 + 8.000 + 9.000 = 26.000
  --   + nhân (4 phần × 1.000)       → 30.000
  --   + nhiều nhân (4 phần × 1.000) → 34.000
  (6, 3, 'Đầy đủ trứng chín', 'day-du-trung-chin', 26000, 'suất', TRUE, TRUE,  1, '3 bánh cuốn + 1 trứng chín + 1 giò'),
  (7, 3, 'Đầy đủ trứng tái',  'day-du-trung-tai',  26000, 'suất', TRUE, TRUE,  2, '3 bánh cuốn + 1 trứng tái + 1 giò'),
  (8, 3, 'Đầy đủ trứng vàng', 'day-du-trung-vang', 26000, 'suất', TRUE, FALSE, 3, '3 bánh cuốn + 1 trứng vàng + 1 giò');

-- ============================== THÀNH PHẦN COMBO ==============================
-- inherits_options = FALSE cho giò: giò không nhận tuỳ chọn nhân.
INSERT INTO product_components (combo_product_id, component_product_id, quantity, inherits_options, sort_order) VALUES
  (6, 1, 3, TRUE,  1), (6, 2, 1, TRUE,  2), (6, 5, 1, FALSE, 3),
  (7, 1, 3, TRUE,  1), (7, 3, 1, TRUE,  2), (7, 5, 1, FALSE, 3),
  (8, 1, 3, TRUE,  1), (8, 4, 1, TRUE,  2), (8, 5, 1, FALSE, 3);

-- ============================== NHÓM "NHÂN" ==============================
INSERT INTO product_option_groups (id, product_id, name, code, min_select, max_select, sort_order) VALUES
  (1, 1, 'Nhân', 'nhan', 1, 1, 1),
  (2, 2, 'Nhân', 'nhan', 1, 1, 1),
  (3, 3, 'Nhân', 'nhan', 1, 1, 1),
  (4, 4, 'Nhân', 'nhan', 1, 1, 1),
  (5, 6, 'Nhân', 'nhan', 1, 1, 1),
  (6, 7, 'Nhân', 'nhan', 1, 1, 1),
  (7, 8, 'Nhân', 'nhan', 1, 1, 1);

INSERT INTO product_options (id, group_id, name, code, price_delta, is_default, sort_order) VALUES
  -- Món lẻ: +1.000
  (1,  1, 'Chay',           'chay',        0,    TRUE,  1),
  (2,  1, 'Thịt',           'thit',        1000, FALSE, 2),
  (3,  1, 'Thịt + mộc nhĩ', 'thit_mocnhi', 1000, FALSE, 3),
  (4,  2, 'Chay',           'chay',        0,    TRUE,  1),
  (5,  2, 'Thịt',           'thit',        1000, FALSE, 2),
  (6,  2, 'Thịt + mộc nhĩ', 'thit_mocnhi', 1000, FALSE, 3),
  (7,  3, 'Chay',           'chay',        0,    TRUE,  1),
  (8,  3, 'Thịt',           'thit',        1000, FALSE, 2),
  (9,  3, 'Thịt + mộc nhĩ', 'thit_mocnhi', 1000, FALSE, 3),
  (10, 4, 'Chay',           'chay',        0,    TRUE,  1),
  (11, 4, 'Thịt',           'thit',        1000, FALSE, 2),
  (12, 4, 'Thịt + mộc nhĩ', 'thit_mocnhi', 1000, FALSE, 3),
  -- Combo: +4.000 (4 phần nhận nhân)
  (13, 5, 'Chay',           'chay',        0,    FALSE, 1),
  (14, 5, 'Thịt',           'thit',        4000, TRUE,  2),
  (15, 5, 'Thịt + mộc nhĩ', 'thit_mocnhi', 4000, FALSE, 3),
  (16, 6, 'Chay',           'chay',        0,    FALSE, 1),
  (17, 6, 'Thịt',           'thit',        4000, TRUE,  2),
  (18, 6, 'Thịt + mộc nhĩ', 'thit_mocnhi', 4000, FALSE, 3),
  (19, 7, 'Chay',           'chay',        0,    FALSE, 1),
  (20, 7, 'Thịt',           'thit',        4000, TRUE,  2),
  (21, 7, 'Thịt + mộc nhĩ', 'thit_mocnhi', 4000, FALSE, 3);

-- ============================== NHÓM "LƯỢNG NHÂN" ==============================
-- depends_on_option_id trỏ tới option 'Thịt' của cùng món (gợi ý cho FE).
-- Luật đầy đủ "chỉ áp dụng khi nhân != chay" nằm ở service/pricing.go,
-- vì nhóm này phải hiện với CẢ 'Thịt' lẫn 'Thịt + mộc nhĩ'.
INSERT INTO product_option_groups (id, product_id, name, code, min_select, max_select, depends_on_option_id, sort_order) VALUES
  (8,  1, 'Lượng nhân', 'luong_nhan', 1, 1, 2,  2),
  (9,  2, 'Lượng nhân', 'luong_nhan', 1, 1, 5,  2),
  (10, 3, 'Lượng nhân', 'luong_nhan', 1, 1, 8,  2),
  (11, 4, 'Lượng nhân', 'luong_nhan', 1, 1, 11, 2),
  (12, 6, 'Lượng nhân', 'luong_nhan', 1, 1, 14, 2),
  (13, 7, 'Lượng nhân', 'luong_nhan', 1, 1, 17, 2),
  (14, 8, 'Lượng nhân', 'luong_nhan', 1, 1, 20, 2);

INSERT INTO product_options (group_id, name, code, price_delta, is_default, sort_order) VALUES
  (8,  'Thường', 'thuong', 0, TRUE, 1), (8,  'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (9,  'Thường', 'thuong', 0, TRUE, 1), (9,  'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (10, 'Thường', 'thuong', 0, TRUE, 1), (10, 'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (11, 'Thường', 'thuong', 0, TRUE, 1), (11, 'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (12, 'Thường', 'thuong', 0, TRUE, 1), (12, 'Nhiều nhân', 'nhieu', 4000, FALSE, 2),
  (13, 'Thường', 'thuong', 0, TRUE, 1), (13, 'Nhiều nhân', 'nhieu', 4000, FALSE, 2),
  (14, 'Thường', 'thuong', 0, TRUE, 1), (14, 'Nhiều nhân', 'nhieu', 4000, FALSE, 2);

-- ============================== ĐỊNH TUYẾN TRẠM ==============================
INSERT INTO product_stations (product_id, station, step_order) VALUES
  (1, 'trang_banh', 1), (1, 'gap_banh', 2),
  (2, 'trang_banh', 1), (2, 'gap_banh', 2),
  (3, 'trang_banh', 1), (3, 'gap_banh', 2),
  (4, 'trang_banh', 1), (4, 'gap_banh', 2),
  (5, 'gap_banh',   1);   -- giò: chỉ cắt & xếp đĩa

-- ============================== THÔNG TIN QUÁN ==============================
-- Số tài khoản ngân hàng + địa chỉ đầy đủ nhập sau ở Admin › Cài đặt.
INSERT INTO store_settings
  (id, store_name, hotline, address, open_time, close_time,
   default_ship_fee, free_ship_threshold, min_order_amount)
VALUES
  (1, 'Bánh cuốn Bà Thanh Cao Bằng', '0382688666', '14B6 ngõ 332',
   '06:00:00', '11:00:00', 0, 0, 0)
ON DUPLICATE KEY UPDATE
  store_name = VALUES(store_name),
  hotline    = VALUES(hotline),
  address    = VALUES(address);

-- ============================== 11 BÀN ==============================
-- qr_token random. Dùng `./server rotate-qr --table N` khi QR bị phát tán.
INSERT IGNORE INTO tables (name, qr_token, seats, sort_order) VALUES
  ('Bàn 1',  REPLACE(UUID(), '-', ''), 4, 1),
  ('Bàn 2',  REPLACE(UUID(), '-', ''), 4, 2),
  ('Bàn 3',  REPLACE(UUID(), '-', ''), 4, 3),
  ('Bàn 4',  REPLACE(UUID(), '-', ''), 4, 4),
  ('Bàn 5',  REPLACE(UUID(), '-', ''), 4, 5),
  ('Bàn 6',  REPLACE(UUID(), '-', ''), 4, 6),
  ('Bàn 7',  REPLACE(UUID(), '-', ''), 4, 7),
  ('Bàn 8',  REPLACE(UUID(), '-', ''), 4, 8),
  ('Bàn 9',  REPLACE(UUID(), '-', ''), 4, 9),
  ('Bàn 10', REPLACE(UUID(), '-', ''), 4, 10),
  ('Bàn 11', REPLACE(UUID(), '-', ''), 4, 11);
