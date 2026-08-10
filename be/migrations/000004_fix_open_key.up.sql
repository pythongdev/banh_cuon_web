-- F-01 — mở rộng open_key sang cả trạng thái 'billing'.
--
-- Bản cũ (000002) chỉ tính status = 'open'. Ngay khi quầy bấm thu tiền
-- (open → billing) thì open_key thành NULL, MySQL cho phép nhiều NULL trùng nhau,
-- nên ràng buộc UNIQUE nhả ra và mở được phiên thứ hai trên đúng bàn đó.
-- Kịch bản thật: 7h30 quầy đang tính tiền bàn 5, khách bàn 5 quét QR gọi thêm một
-- suất → suất đó rơi vào hoá đơn thứ hai → thu thiếu tiền.
--
-- Định nghĩa đúng: open_key = "bàn này còn một phiên CHƯA THANH TOÁN XONG",
-- tức status IN ('open','billing'). Thêm giá trị mới vào ENUM status sau này thì
-- hỏi lại: giá trị đó có nghĩa bàn còn nợ tiền không? Có thì thêm vào IN (...).
--
-- Biểu thức của cột sinh STORED không sửa tại chỗ được → bỏ index + cột rồi tạo lại.
-- Bảng còn trống nên rebuild không tốn gì; khi đã có dữ liệu thật thì ALTER này
-- khoá bảng (ALGORITHM=COPY) — chạy ngoài giờ bán 6h–11h.

ALTER TABLE table_sessions
  DROP INDEX uq_session_one_open,
  DROP COLUMN open_key;

ALTER TABLE table_sessions
  ADD COLUMN open_key BIGINT UNSIGNED
    GENERATED ALWAYS AS (IF(status IN ('open','billing'), table_id, NULL)) STORED
    AFTER closed_at,
  ADD UNIQUE KEY uq_session_one_open (open_key);
