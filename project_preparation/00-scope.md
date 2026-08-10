# Phạm vi MVP — Bánh cuốn Bà Thanh Cao Bằng (chốt 2026-08-10)

## 1. Thông tin quán

| Mục | Giá trị |
|-----|---------|
| Tên quán | **Bánh cuốn Bà Thanh Cao Bằng** |
| Hotline | **0382688666** |
| Địa chỉ | **14B6 ngõ 332** ⚠️ *cần bổ sung tên đường + phường/quận để hiện trên web và Google Maps* |
| Giờ mở cửa | **06:00 – 11:00**, tất cả các ngày |
| Số bàn | **11** |
| Phí ship | **Miễn phí** |
| Đơn tối thiểu | Không có |

## 2. Mô hình bán hàng — 4 kênh

| Kênh | Mã | Ai thao tác | Ghi chú |
|------|-----|-------------|---------|
| Ship tận nơi | `delivery` | Khách, trên web | Cần tên + SĐT + địa chỉ. Miễn phí ship |
| Đặt trước tới lấy | `pickup` | Khách, trên web | Cần SĐT + giờ hẹn (trong 06:00–11:00) |
| Ăn tại bàn — quét QR | `qr_table` | Khách | Không cần đăng nhập, không cần SĐT |
| Ăn tại bàn — đặt hộ | `staff_pos` | Nhân viên đứng quầy | Cho khách không dùng được QR |

> `qr_table` và `staff_pos` đều là ăn tại chỗ và **đều gắn với một số bàn**.
> Cùng một bàn có thể vừa có đơn khách tự quét vừa có đơn nhân viên đặt hộ → gộp vào **một phiên bàn**, tính tiền một lần.

## 3. Thanh toán

- [x] Tiền mặt tại quầy
- [x] Chuyển khoản QR (VietQR tĩnh)

Số tài khoản ngân hàng: **CHƯA CÓ — nhập sau ở Admin › Cài đặt**, không chặn việc code.

## 4. Menu — đã chốt giá

### 4.1 Công thức giá món có nhân

`giá món (chay) + phụ thu nhân + phụ thu lượng nhân`

| Nhóm tuỳ chọn | Lựa chọn | Phụ thu (món lẻ) | Phụ thu (combo) |
|---|---|---|---|
| **Nhân** (bắt buộc chọn 1) | Chay | 0đ | 0đ |
| | Thịt | +1.000đ | +4.000đ |
| | Thịt + mộc nhĩ | +1.000đ | +4.000đ |
| **Lượng nhân** (chỉ hiện khi nhân ≠ Chay) | Thường | 0đ | 0đ |
| | Nhiều nhân | +1.000đ | +4.000đ |

> Combo phụ thu ×4 vì có 4 phần nhận nhân (3 bánh cuốn + 1 trứng).
> Loại nhân (thịt hay thịt + mộc nhĩ) **không làm thay đổi giá**.

### 4.2 Bảng giá đầy đủ

| Danh mục | Món | Chay | Thịt thường | Thịt nhiều |
|---|---|---|---|---|
| Bánh cuốn | Bánh cuốn | 3.000 | 4.000 | 5.000 |
| Bánh cuốn | Trứng chín | 8.000 | 9.000 | 10.000 |
| Bánh cuốn | Trứng tái | 8.000 | 9.000 | 10.000 |
| Bánh cuốn | Trứng vàng | 8.000 | 9.000 | 10.000 |
| Ăn kèm | Giò (1 chiếc) | — | **9.000** | — |
| Combo | Đầy đủ trứng chín | 26.000 | **30.000** | 34.000 |
| Combo | Đầy đủ trứng tái | 26.000 | **30.000** | 34.000 |
| Combo | Đầy đủ trứng vàng | 26.000 | **30.000** | 34.000 |

Giò không có tuỳ chọn nhân, giá cố định 9.000đ/chiếc.

### 4.3 Thành phần combo

Mỗi combo = **3 bánh cuốn + 1 trứng + 1 giò**, khác nhau ở loại trứng (chín / tái / vàng).
Giò trong combo **không** nhận tuỳ chọn nhân.

## 5. Nhân viên & trạm làm việc

| Trạm | Mã | Việc |
|------|-----|------|
| Đứng quầy | `quay` | Nói chuyện với khách, chốt món, đặt hộ, **điều phối các trạm**, duyệt đơn QR, thu tiền |
| Tráng bánh | `trang_banh` | Tráng bánh cuốn, làm trứng |
| Gấp bánh | `gap_banh` | Gấp bánh, xếp đĩa, cắt giò |
| Lấy canh | `canh` | Múc nước chấm, canh; mang ra bàn |
| Dọn bàn | `don_ban` | Dọn bàn sau khi khách về, đặt lại bàn về trống |

**Đứng quầy là vai trò trung tâm** — quyền cao nhất trong ca: xem toàn bộ đơn, đổi trạng thái mọi trạm, sửa/huỷ món, gộp & tách phiếu bàn.

Thông báo đơn mới: **Telegram** (đơn ship/pickup) + **màn hình trạm** (đơn tại bàn).

---

## Còn thiếu — không chặn việc code

| # | Việc | Nhập ở đâu |
|---|------|-----------|
| 1 | Địa chỉ đầy đủ (tên đường, phường/quận) | Admin › Cài đặt |
| 2 | Số tài khoản ngân hàng cho VietQR | Admin › Cài đặt |
| 3 | Ảnh từng món (8 món) | Admin › Món ăn |
| 4 | Logo quán | Admin › Cài đặt |
| 5 | Domain | Khi deploy |
