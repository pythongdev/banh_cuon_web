-- Quay lại bản cũ của 000002: open_key chỉ tính status = 'open'.
--
-- Cảnh báo: bản cũ CÓ LỖI F-01 (bàn đang 'billing' mở được phiên thứ hai).
-- Down chỉ để kiểm chứng vòng up → down → up chạy được, không phải để dùng thật.
--
-- Chạy được cả khi đang có phiên 'billing': bản cũ lỏng hơn bản mới nên
-- không có dữ liệu nào làm vỡ UNIQUE.

ALTER TABLE table_sessions
  DROP INDEX uq_session_one_open,
  DROP COLUMN open_key;

ALTER TABLE table_sessions
  ADD COLUMN open_key BIGINT UNSIGNED
    GENERATED ALWAYS AS (IF(status = 'open', table_id, NULL)) STORED
    AFTER closed_at,
  ADD UNIQUE KEY uq_session_one_open (open_key);
