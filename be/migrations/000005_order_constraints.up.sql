-- F-45 F-46 F-47 — siết ba ràng buộc đơn hàng còn hở ở 000003.
--
-- ALTER ... ADD CONSTRAINT (cả CHECK lẫn FK) validate TOÀN BẢNG lúc chạy:
-- DB đang có dữ liệu vi phạm (quantity=0, tổ hợp kênh sai, product_id rác)
-- thì migration đỏ — dọn dữ liệu đó trước, đừng nới ràng buộc cho lọt.

-- F-45: quantity là SMALLINT UNSIGNED — chặn âm nhưng KHÔNG chặn 0.
-- Dòng quantity = 0 là dữ liệu rác: bếp nhận task 0 suất, báo cáo đếm sai món.
ALTER TABLE order_items
  ADD CONSTRAINT chk_items_qty CHECK (quantity > 0);

ALTER TABLE order_tasks
  ADD CONSTRAINT chk_tasks_qty CHECK (quantity > 0);

-- F-47: chỉ 4 tổ hợp kênh hợp lệ (00-scope §2):
--   web + delivery · web + pickup · qr_table + dine_in · staff_pos + dine_in.
-- Không có CHECK này thì (qr_table, delivery) đi lọt — sai cả định tuyến
-- task bếp lẫn báo cáo theo kênh. Thêm giá trị mới vào ENUM channel hoặc
-- fulfillment thì phải sửa CHECK này trong cùng migration.
ALTER TABLE orders
  ADD CONSTRAINT chk_order_channel_fulfillment CHECK (
    (channel = 'web' AND fulfillment IN ('delivery','pickup'))
    OR (channel IN ('qr_table','staff_pos') AND fulfillment = 'dine_in')
  );

-- F-46: FK cho order_items.product_id. RESTRICT (mặc định), KHÔNG CASCADE:
-- xoá món mà kéo mất order_items là mất dữ liệu tiền. Món ngừng bán dùng
-- is_active = FALSE, không DELETE (02-luat §7) — nên FK này không cản nghiệp vụ,
-- chỉ chặn product_id rác. Cột vẫn NULLable: snapshot tự đứng khi cần.
ALTER TABLE order_items
  ADD CONSTRAINT fk_items_product FOREIGN KEY (product_id) REFERENCES products(id);
