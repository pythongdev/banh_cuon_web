-- Gỡ đúng 4 thứ 000005 thêm, thứ tự ngược.
--
-- Cảnh báo: down xong DB lại nhận quantity=0, tổ hợp kênh sai, product_id rác
-- (F-45 F-46 F-47 mở lại). Chỉ dùng để kiểm chứng vòng up → down → up.

-- MySQL tự tạo index cùng tên khi thêm FK trên cột chưa có index —
-- gỡ FK xong phải gỡ nốt index đó, không thì down/up lần hai lệch schema.
ALTER TABLE order_items
  DROP FOREIGN KEY fk_items_product;
ALTER TABLE order_items
  DROP INDEX fk_items_product;

ALTER TABLE orders
  DROP CHECK chk_order_channel_fulfillment;

ALTER TABLE order_tasks
  DROP CHECK chk_tasks_qty;

ALTER TABLE order_items
  DROP CHECK chk_items_qty;
