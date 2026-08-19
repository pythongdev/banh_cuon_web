# Phạm vi MVP — Bánh cuốn Bà Thanh Cao Bằng (chốt 2026-08-10 · bổ sung §4.4 ngày 2026-08-14 · ba câu thành phần chốt 2026-08-19)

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
> Phụ thu là **con số đã chốt theo món**, không phải phép nhân theo số phần bếp làm: suất trứng có
> 5 phần nhận nhân (4 bánh + 1 trứng) nhưng vẫn phụ thu ×1 — xem 4.4.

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

Combo nằm **chung một bảng** với món lẻ ở §4.4 — bốn suất bán một nhà, để không ai phải sửa hai chỗ
([CLAUDE.md §2](../CLAUDE.md)).

### 4.4 Thành phần một suất — bếp phải làm ra cái gì (owner chốt 2026-08-14, ba câu còn lại chốt 2026-08-19)

Đây là **thành phần bếp** — thứ quyết định phiếu xuống trạm, **không** phải thứ quyết định tiền.
Bảng giá 4.2 giữ nguyên **từng chữ**.

| Suất bán | Bếp phải làm ra | Phần **nhận** tuỳ chọn nhân | Phần **không** nhận nhân |
|---|---|---|---|
| Suất **bánh cuốn** | **1 cái** bánh cuốn | cái bánh đó | — |
| Suất **trứng** (chín / tái / vàng) | **1 quả trứng + 4 cái bánh cuốn** | 4 cái bánh **và** quả trứng | — |
| Suất **giò** | **1 chiếc giò + 4 cái bánh cuốn** | 4 cái bánh | chiếc giò |
| **Combo "Đầy đủ"** (chín / tái / vàng) | **3 cái bánh cuốn + 1 quả trứng + 1 chiếc giò** | 3 cái bánh **và** quả trứng | chiếc giò |

**Một lựa chọn nhân cho cả suất.** Khách chọn **một** loại nhân (chay / thịt / thịt + mộc nhĩ) và **một**
lượng nhân (thường / nhiều) cho cả dòng đơn; mọi phần *nhận nhân* của suất đó làm theo đúng lựa chọn ấy —
không có chuyện 4 cái bánh mỗi cái một kiểu. **Mặc định khi khách không chọn: nhân thịt, lượng thường**
(cột *Thịt thường* của 4.2) — giao diện đặt món mở sẵn ở lựa chọn này, khách đổi được sang chay hoặc
nhiều nhân. Phụ thu vẫn tính theo 4.1 — món lẻ ×1, combo ×4 — **không** nhân theo số phần ở bảng trên.

**Ba câu đã hỏi owner ngày 2026-08-19 và câu trả lời** (ca hỏi bằng đơn cụ thể; ba ca này về sau dựng thành test):

| # | Câu hỏi | Owner trả lời |
|---|---|---|
| 1 | 4 cái bánh trong suất trứng / suất giò có nhận tuỳ chọn nhân không, hay luôn chay? | **Có nhận nhân**, mặc định **nhân thịt, lượng thường**; khách chọn được loại nhân và nhiều hay ít nhân. **Giò không có tuỳ chọn nhân.** |
| 2 | "3 bánh cuốn" trong combo là 3 **suất** hay 3 **cái**? | **3 cái** bánh cuốn — không phải 3 suất. Ba cái đó nhận tuỳ chọn nhân, mặc định nhân thịt thường. |
| 3 | "1 trứng" / "1 giò" của combo là **cả suất** (kèm 4 bánh) hay chỉ quả trứng / chiếc giò? | **Chỉ quả trứng và chiếc giò.** Nguyên văn: *"suất đầy đủ bao gồm 1 quả trứng, 1 cái giò và 3 cái bánh cuốn, khách hàng có thể tuỳ chọn nhân và lượng nhân nhiều hay ít."* |

**Hệ quả 1 — ví dụ nổ combo không phải tính lại.** Câu 3 chốt combo là **5 phần** (3 + 1 + 1), không phải
3 + 4 + 4. Nên ví dụ *2 combo ⇒ bánh cuốn ×6* ở [design/backend/01 §3.5](../design/backend/01-thiet-ke.md)
và ở [prompt-fullstack §9.4](prompt-fullstack.md) **đúng như đang viết** — nỗi lo ghi trong câu hỏi 3 đã được bác.

**Hệ quả 2 — [F-68](../finding.md#f-68) vẫn 🔓 MỞ, phần còn lại thuộc lane DB.**
[seed.sql](../code/be/migrations/seed.sql) mới chỉ khai `product_components` cho **combo**, nên suất trứng và
suất giò vẫn nổ **thiếu 4 bánh**. Vế người-chưa-trả-lời đã gỡ; vế còn lại là migration + test ở `T-94`,
và `inherits_options` của 4 cái bánh đi kèm đặt **TRUE** theo câu 1, của giò đặt **FALSE**.

**Bẫy — đừng suy thành phần ngược từ giá.** Combo chay 26.000 = 8.000 + 9.000 + 3×3.000, tức **đúng bằng**
giá suất trứng + giá giò + 3 cái bánh lẻ. Con số trùng khít đó **không** chứng minh combo chứa cả hai suất:
owner đã chốt combo chỉ có 5 phần. Giá là hợp đồng với khách (bảng 4.2), thành phần là bảng trên — hai đại
lượng khác nhau, và đây đúng là chỗ một session sau dễ "tính ra" một kết luận sai mà không lệnh nào cãi được.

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
