# 01 — Thiết kế Backend (Go + Gin)

> Cập nhật **2026-08-12** · Lane sở hữu: **BE** · Dời từ `step.md` Bước 3 (mục 3.1–3.8, xem `git log`).
> Sự thật BE khác: [luật](02-luat.md) · [hiện trạng](03-hien-trang.md) · [yêu cầu khi làm việc](04-yeu-cau.md)
> — 03 và 04 **chưa tạo** (việc lane BE, xem [task.md](../../task.md)), link đặt trước theo khuôn `design/data_base/`.

**File này giữ *ý định thiết kế*, không giữ code đang chạy.** Code thật ở [be/](../../be/) —
mô tả dưới đây có chỗ đi trước code (rõ nhất: `internal/service/` chưa tồn tại, xem `F-16`).
**Lệch ⇒ code trong `be/` thắng** ([CLAUDE.md §2](../../CLAUDE.md)): mở finding, đừng sửa code cho khớp chữ ở đây.

Đọc code thật:

```bash
ls be/internal/                              # các tầng đang có thật
grep -rn 'func ' be/internal/menu/pricing.go # hàm tính giá đang chạy
grep -rn 'r\.\(GET\|POST\|PATCH\|PUT\)' be/  # route đã đăng ký thật
```

---

### 3.1 Khởi tạo

```bash
cd be
go mod init banhcuon
go get github.com/gin-gonic/gin github.com/go-sql-driver/mysql \
       github.com/golang-jwt/jwt/v5 golang.org/x/crypto/bcrypt \
       github.com/gin-contrib/cors github.com/joho/godotenv \
       github.com/gorilla/websocket github.com/skip2/go-qrcode
```

### 3.2 Danh sách API

**Public — khách hàng (không cần đăng nhập):**

| Method | Path | Mô tả |
|--------|------|-------|
| GET | `/api/v1/settings` | Tên quán, giờ mở, đang nhận đơn hay không |
| GET | `/api/v1/categories` | Danh mục |
| GET | `/api/v1/products` | Menu đầy đủ kèm option group + option |
| GET | `/api/v1/products/:slug` | Chi tiết 1 món |
| POST | `/api/v1/orders/quote` | **Tính thử giá** trước khi đặt (FE gọi mỗi lần đổi option) |
| POST | `/api/v1/orders` | Đặt đơn ship/pickup |
| GET | `/api/v1/orders/:code?phone=` | Tra cứu đơn |

**QR tại bàn (xác thực bằng `qr_token` trong URL):**

| Method | Path | Mô tả |
|--------|------|-------|
| GET | `/api/v1/t/:token` | Thông tin bàn + phiên đang mở + món đã gọi |
| POST | `/api/v1/t/:token/orders` | Khách gọi món tại bàn → đơn `pending`, chờ quầy duyệt |
| GET | `/api/v1/t/:token/bill` | Xem tạm tính của bàn |

**Nhân viên (JWT, phân quyền theo `role`):**

| Method | Path | Quyền |
|--------|------|-------|
| POST | `/api/v1/staff/login` | tất cả (username+password hoặc PIN) |
| GET | `/api/v1/staff/me` | tất cả |
| GET | `/api/v1/staff/tasks?station=` | trạm tương ứng |
| PATCH | `/api/v1/staff/tasks/:id` | trạm tương ứng — `todo → doing → done` |
| GET | `/api/v1/staff/tables` | quầy, dọn bàn |
| POST | `/api/v1/staff/sessions` | quầy — mở phiên bàn |
| POST | `/api/v1/staff/sessions/:id/orders` | quầy — **đặt hộ khách** |
| PATCH | `/api/v1/staff/orders/:id/confirm` | quầy — duyệt đơn QR, đẩy xuống bếp |
| PATCH | `/api/v1/staff/orders/:id/cancel` | quầy |
| POST | `/api/v1/staff/sessions/:id/checkout` | quầy — thu tiền, đóng phiên |
| PATCH | `/api/v1/staff/tables/:id/cleaned` | dọn bàn — đặt lại bàn về `free` |
| GET | `/api/v1/staff/stream` | tất cả — SSE/WebSocket đẩy việc mới |

**Chủ quán (`role = owner`):**

| Method | Path |
|--------|------|
| CRUD | `/api/v1/admin/products`, `/categories`, `/options` |
| PATCH | `/api/v1/admin/products/:id/availability` — tắt món hết hàng |
| CRUD | `/api/v1/admin/staff`, `/tables` |
| GET | `/api/v1/admin/tables/:id/qr.png` — tải QR để in |
| PUT | `/api/v1/admin/settings` — **trang điền thông tin quán** |
| GET | `/api/v1/admin/reports/daily?date=` — doanh thu, món bán chạy |

### 3.3 Tính giá — trái tim hệ thống

Toàn bộ logic giá nằm ở **một hàm duy nhất** trong `service/pricing.go`, dùng chung cho cả `quote` và `create order`. Nếu tách làm hai chỗ, giá hiển thị và giá thu tiền sẽ lệch nhau.

```
CalcItemPrice(productID, optionIDs[], quantity) → (unitPrice, breakdown, error)

  1. Nạp product từ DB   → nếu is_available = FALSE, trả lỗi "món đã hết"
  2. Nạp toàn bộ option group của product
  3. Với mỗi group, lọc ra các option được chọn thuộc group đó:
       - Số lượng chọn phải nằm trong [min_select, max_select]
       - Option phải is_available = TRUE
       - Nếu group có depends_on_option_id mà option đó KHÔNG được chọn
         → group này không áp dụng, và nếu khách vẫn gửi option của nó → LỖI
  4. unitPrice = product.base_price + Σ option.price_delta
  5. lineTotal = unitPrice × quantity
```

**Luật riêng của quán — "Lượng nhân" chỉ áp dụng khi có nhân:**

Cột `depends_on_option_id` chỉ trỏ được tới **một** option, nhưng "Lượng nhân" phải hiện với **cả** `Thịt` lẫn `Thịt + mộc nhĩ`. Xử lý bằng luật ở tầng service:

```go
// Nhóm 'luong_nhan' chỉ áp dụng khi option nhóm 'nhan' KHÁC 'chay'.
func isGroupApplicable(g OptionGroup, selected map[string]string) bool {
    if g.Code == "luong_nhan" {
        return selected["nhan"] != "chay"
    }
    return g.DependsOnOptionID == nil || selectedIDs.Has(*g.DependsOnOptionID)
}
```

Chọn `Chay` + `Nhiều nhân` phải bị **từ chối**, không phải âm thầm bỏ qua — nếu bỏ qua thì bếp sẽ nhận phiếu mâu thuẫn.

**Bảng test bắt buộc viết** cho `pricing_test.go`:

| Món | Nhân | Lượng | Giá kỳ vọng |
|-----|------|-------|-------------|
| Bánh cuốn | Chay | — | 3.000 |
| Bánh cuốn | Thịt | Thường | 4.000 |
| Bánh cuốn | Thịt | Nhiều | 5.000 |
| Bánh cuốn | Thịt+mộc nhĩ | Nhiều | 5.000 |
| Trứng chín | Chay | — | 8.000 |
| Trứng tái | Thịt+mộc nhĩ | Thường | 9.000 |
| Trứng vàng | Thịt | Nhiều | 10.000 |
| Giò | — | — | 9.000 |
| Đầy đủ chín | Thịt | Thường | 30.000 |
| Đầy đủ tái | Thịt+mộc nhĩ | Nhiều | 34.000 |
| Bánh cuốn | Chay | Nhiều | **LỖI** |

### 3.4 Luồng đặt món — `service/order.go`

```
1. Kiểm tra quán có nhận đơn không:
     store_settings.is_accepting_orders == TRUE
     AND NOW() nằm trong [open_time, close_time]  (giờ Asia/Ho_Chi_Minh)
   → sai thì trả 503 kèm giờ mở cửa
2. Xác định kênh:
     - qr_table : tra bàn theo qr_token → lấy/mở table_session
     - staff_pos: kiểm tra JWT có role 'quay' hoặc 'owner' → session_id từ body
     - web      : validate tên + SĐT (^0[35789]\d{8}$) + địa chỉ (nếu delivery)
                  hoặc pickup_at nằm trong 06:00–11:00
3. MỞ TRANSACTION
4. Với mỗi item → gọi CalcItemPrice() (KHÔNG tin giá do FE gửi)
5. subtotal = Σ line_total
6. shipping_fee = 0 nếu dine_in hoặc pickup;
                  ngược lại default_ship_fee (hiện = 0, quán đang miễn phí ship)
   → vẫn giữ cột này để sau này chủ quán bật phí ship ở Admin mà không phải sửa code
7. total = subtotal + shipping_fee - discount
8. Sinh code đơn: 'BC' + YYMMDD + số thứ tự trong ngày
9. INSERT orders → order_items → order_item_options (kèm SNAPSHOT)
10. Nếu dine_in: cập nhật lại table_sessions.subtotal/total (SELECT ... FOR UPDATE)
11. Sinh order_tasks:
      - Với item thường : theo product_stations của product
      - Với item combo  : NỔ theo product_components rồi mới theo product_stations
                          (khách gọi 1 "Đầy đủ chín" → bếp thấy 3 bánh cuốn,
                           1 trứng chín, 1 giò — chứ không phải 1 dòng mơ hồ)
      - Task 'canh' : 1 task cấp đơn cho mọi đơn dine_in
    Đơn kênh 'qr_table' → tasks tạo ở trạng thái CHỜ, chỉ hiện ở bếp
    sau khi quầy bấm confirm.
12. COMMIT
13. Ngoài transaction: đẩy sự kiện realtime xuống màn hình trạm
    + gửi Telegram (chỉ với đơn web). Lỗi ở đây chỉ log, KHÔNG làm hỏng đơn.
```

### 3.5 Nổ combo thành việc cho bếp

Đây là điểm dễ làm sai nhất. Khách gọi **2 suất "Đầy đủ trứng tái", thịt + mộc nhĩ, nhiều nhân**:

```
order_items:  [Đầy đủ trứng tái ×2 — Thịt+mộc nhĩ, Nhiều nhân — 34.000 × 2 = 68.000]

order_tasks sinh ra:
  trang_banh  │ Bánh cuốn ×6  — thịt+mộc nhĩ, nhiều nhân
  trang_banh  │ Trứng tái ×2  — thịt+mộc nhĩ, nhiều nhân
  gap_banh    │ Bánh cuốn ×6  — thịt+mộc nhĩ, nhiều nhân
  gap_banh    │ Trứng tái ×2
  gap_banh    │ Giò ×2
  canh        │ Nước chấm — bàn 5, 2 suất
```

Số lượng = `combo_quantity × component_quantity`. Thành phần có `inherits_options = FALSE` (giò) **không** kèm mô tả nhân.

### 3.6 Sinh QR cho bàn

```go
// GET /api/v1/admin/tables/:id/qr.png
url := fmt.Sprintf("%s/t/%s", cfg.PublicSiteURL, table.QRToken)
png, _ := qrcode.Encode(url, qrcode.Medium, 512)
c.Data(200, "image/png", png)
```

Quy tắc:
- `qr_token` phải **random 32 ký tự**, không phải số bàn. Nếu dùng `/t/5` thì ai cũng đoán được URL của mọi bàn.
- In QR ra giấy, ép plastic, dán/để trên bàn.
- Có lệnh CLI đổi token khi QR bị chụp lại phát tán: `./server rotate-qr --table 5`.

### 3.7 Realtime cho màn hình trạm

Dùng **SSE** (`text/event-stream`), không cần WebSocket — luồng dữ liệu chỉ đi một chiều từ server xuống trạm.

```
GET /api/v1/staff/stream?station=trang_banh
  → event: task.created  { id, label, quantity, order_code, table_name }
  → event: task.updated  { id, status }
  → event: task.cancelled{ id }
```

Frontend dùng `@microsoft/fetch-event-source` (đã có sẵn trong project trước của bạn) để gửi kèm header `Authorization`.

**Dự phòng:** màn hình trạm vẫn phải `refetch` mỗi 20 giây. Wifi quán ăn hay rớt, và một cái tablet đứng hình nghĩa là khách ngồi chờ món không bao giờ tới.

### 3.8 Middleware bắt buộc

- **CORS** — chỉ cho đúng domain FE, không dùng `*` ở production.
- **Auth JWT** — cho `/staff/*` và `/admin/*`, kiểm tra cả `role`.
- **Rate limit** — `POST /t/:token/orders` giới hạn theo token bàn (vd 5 đơn / 5 phút / bàn) để chống spam.
- **Recovery + Logger** JSON kèm `request_id`.
