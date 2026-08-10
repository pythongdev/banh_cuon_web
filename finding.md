# Finding — tổng hợp toàn bộ phát hiện qua các session

> Cập nhật **2026-08-10**. Gom mọi phát hiện từ 5 session làm việc trên repo này về **một chỗ có ID cố định**,
> để [task.md](task.md) và các tài liệu khác trỏ tới bằng mã (`F-01`, `F-12`…) thay vì mô tả lại.
>
> Nguồn: [project_preparation/](project_preparation/00-scope.md) · [quality/](quality/README.md) · [status/](status/README.md) · và một lượt đối chiếu **tài liệu ↔ code thật** chạy hôm nay.

## Quy ước

| Mức | Nghĩa |
|---|---|
| 🔴 | Mất tiền thật hoặc mất dữ liệu. Đóng trước khi chạy thật. |
| 🟠 | Sai nghiệp vụ, hoặc đang chặn việc tiếp theo. |
| 🟡 | Gây hiểu nhầm / mất thời gian debug. Rẻ, nên đóng sớm. |
| 🟢 | Theo dõi, chưa cần làm gì. |

| Trạng thái | Nghĩa |
|---|---|
| 🔓 **MỞ** | Chưa xử lý |
| ⚠️ **MỞ LẠI** | Tài liệu ghi đã sửa nhưng code chưa sửa |
| ✅ **ĐÓNG** | Đã xử lý, ghi lại để không tái phát |

Session gốc: **S1** chốt phạm vi MVP · **S2** dựng `quality/` + rà soát thiết kế · **S3** kiểm kê trạng thái thực tế · **S4** đối chiếu chéo khi lập file này.

---

## Bảng tổng hợp

| ID | Mức | Finding | Khu vực | Trạng thái | Chặn việc gì |
|---|---|---|---|---|---|
| [F-01](#f-01) | 🔴 | `open_key` vẫn chỉ tính `status='open'` trong migration thật | DB | ⚠️ MỞ LẠI | Phiên bàn, POS, checkout |
| [F-22](#f-22) | 🔴 | Repo có `.git` nhưng **0 commit** | DevOps | 🔓 MỞ | Mọi thứ (không revert được, không CI được) |
| [F-27](#f-27) | 🔴 | Chưa có backup, chưa từng restore thử | DevOps | 🔓 MỞ | Chạy thật ở quán |
| [F-02](#f-02) | 🟠 | `session.total` là cache, chưa có `RecalcSession` | Thiết kế | 🔓 MỞ | `service/order.go`, checkout |
| [F-03](#f-03) | 🟠 | Bàn `free` ⟺ phiên chưa đóng — hai nguồn sự thật (I8) | Thiết kế | 🔓 MỞ | Luồng dọn bàn |
| [F-05](#f-05) | 🟠 | 3 việc trong scope chưa có thiết kế | Thiết kế | 🔓 MỞ | Luồng ship, quầy sửa/huỷ món |
| [F-06](#f-06) | 🟠 | `order_tasks.status` có `waiting` chưa ai định nghĩa | DB | 🔓 MỞ | Nổ combo thành việc bếp |
| [F-07](#f-07) | 🟠 | `orders.status` 8 giá trị, không có bảng chuyển trạng thái | BE | 🔓 MỞ | `service/order.go` |
| [F-08](#f-08) | 🟠 | Ràng buộc ẩn: BE **chỉ chạy 1 instance** vì SSE in-memory | Kiến trúc | 🔓 MỞ | Compose prod |
| [F-12](#f-12) | 🟠 | `seed.sql` thiếu `staff` và `tables` (không có `qr_token`) | DB | 🔓 MỞ | Auth, toàn bộ luồng QR |
| [F-16](#f-16) | 🟠 | Chưa có tầng `internal/service/` | BE | 🔓 MỞ | Đặt đơn (mảnh khoá) |
| [F-17](#f-17) | 🟠 | Cột snapshot đã có, **code ghi chưa có** | BE | 🔓 MỞ | Đúng đắn báo cáo doanh thu |
| [F-18](#f-18) | 🟠 | Chưa có test đồng thời chứng minh `open_key` chặn thật | BE | 🔓 MỞ | Nghiệm thu F-01 |
| [F-20](#f-20) | 🟠 | Chưa có `openapi.yaml` | BE/FE | 🔓 MỞ | Sinh type FE |
| [F-23](#f-23) | 🟠 | Chưa có `Makefile` — `make check` không tồn tại | DevOps | 🔓 MỞ | Mọi cổng chất lượng |
| [F-24](#f-24) | 🟠 | Chưa có `.golangci.yml`, chưa lint lần nào | DevOps | 🔓 MỞ | — |
| [F-25](#f-25) | 🟠 | Chưa có CI | DevOps | 🔓 MỞ | — |
| [F-26](#f-26) | 🟠 | `.down.sql` viết rồi nhưng **chưa từng chạy thử** | DevOps | 🔓 MỞ | Rollback migration |
| [F-30](#f-30) | 🟠 | Frontend 0% — chưa có thư mục `fe/` | FE | 🔓 MỞ | Toàn bộ trải nghiệm khách |
| [F-10](#f-10) | 🟡 | Ba phiên bản `open_key` khác nhau ở ba tài liệu | Tài liệu | 🔓 MỞ | — |
| [F-11](#f-11) | 🟡 | Index đề xuất trong `quality/01` lệch index thực tế | Tài liệu | 🔓 MỞ | — |
| [F-13](#f-13) | 🟡 | README ghi "26 unit test", thực tế **32 case** | Tài liệu | 🔓 MỞ | — |
| [F-14](#f-14) | 🟡 | Cổng fallback compose `3308/8081` lệch `.env`/README `3306/8080` | DevOps | 🔓 MỞ | — |
| [F-15](#f-15) | 🟡 | `FE_HOST_PORT` khai báo nhưng compose không có service `fe` | DevOps | 🔓 MỞ | Chạy FE bằng Docker |
| [F-19](#f-19) | 🟡 | `JWT_SECRET`/`QR_SECRET`/`TELEGRAM_*` đọc vào config, chưa code nào dùng | BE | 🔓 MỞ | — |
| [F-21](#f-21) | 🟡 | Chưa có rate limit và `request_id` trong log | BE | 🔓 MỞ | Chống spam QR, debug sự cố |
| [F-28](#f-28) | 🟡 | Log plaintext, chưa xoay vòng | DevOps | 🔓 MỞ | Ổ đĩa VPS |
| [F-29](#f-29) | 🟡 | Build tại chỗ, không tag theo git SHA → không rollback 30s | DevOps | 🔓 MỞ | Quy trình deploy |
| [F-31](#f-31) | 🟡 | Ràng buộc UI đã chốt là **nghiệp vụ**, dễ bị coi là gu thẩm mỹ | FE | 🔓 MỞ | Trang `menu/[slug]` |
| [F-09](#f-09) | 🟢 | Múi giờ đã đúng — giữ test case `23:30 UTC` | Thiết kế | 🔓 MỞ | — |
| [F-32](#f-32) | 🟢 | 5 mẩu dữ liệu thật còn thiếu (STK, ảnh món, logo, địa chỉ, domain) | Nội dung | 🔓 MỞ | Trang thanh toán VietQR |
| [F-04](#f-04) | 🟡 | Sơ đồ ER vẽ thiếu đường `payments → orders` | Tài liệu | ✅ ĐÓNG | — |

**Đếm:** 32 finding — 3 🔴, 16 🟠, 11 🟡, 2 🟢. Đã đóng 1, mở lại 1.

---

## A. Thiết kế & bất biến

### F-01
**🔴 `open_key` vẫn chỉ tính `status='open'` trong migration thật — ⚠️ MỞ LẠI**

*Nguồn: S2 phát hiện · S4 kiểm chứng lại thấy chưa vá ở code.*

`table_sessions.status` có 4 giá trị. Cột sinh chỉ nhìn `'open'`, nên ngay khi quầy bấm thu tiền
(`open → billing`), `open_key` thành `NULL`, **ràng buộc UNIQUE nhả ra**, mở được phiên thứ hai trên đúng bàn đó.

Kịch bản thật: 7h30 quầy đang tính tiền bàn 5, khách bàn 5 quét QR gọi thêm một suất → suất đó rơi vào
hoá đơn thứ hai → **thu thiếu tiền**, đúng lỗi mà `open_key` sinh ra để chống.

**Vì sao mở lại:** [step.md §2.3](step.md) đã sửa thành `IN ('open','billing')` và
[quality/00-system-design.md §4.1](quality/00-system-design.md) đánh dấu ✅ *đã vá 2026-08-10* —
nhưng file migration thật vẫn là bản cũ:

```sql
-- be/migrations/000002_tables_staff.up.sql:38  (thực tế đang chạy)
open_key BIGINT UNSIGNED GENERATED ALWAYS AS (IF(status = 'open', table_id, NULL)) STORED,
```

[status/01-database.md](status/01-database.md) cũng ghi ràng buộc này "chặn mỗi bàn tối đa 1 phiên" —
đúng chữ nhưng bỏ sót đúng lỗ hổng.

**Đóng bằng:**
1. Migration `000004_fix_open_key.up.sql`: drop cột sinh + unique, tạo lại với `IF(status IN ('open','billing'), table_id, NULL)`. Có `.down.sql`.
2. Sửa comment ở migration 2 để không ai copy lại bản cũ.
3. Test: mở phiên → chuyển `billing` → mở phiên thứ hai trên cùng bàn → **phải lỗi duplicate key** (xem [F-18](#f-18)).
4. Quy tắc nghiệp vụ đi kèm (đã chốt ở `step.md`): bàn `billing` thì **khoá gọi thêm món**; muốn gọi tiếp thì quầy đưa phiên về `open`.

> Nếu sau này thêm giá trị mới vào `ENUM status` (ví dụ `on_hold`), hỏi lại: giá trị đó có nghĩa "bàn còn nợ tiền" không? Nếu có, thêm vào `IN (...)`. Đây là chỗ dễ tái phát nhất.

### F-02
**🟠 `session.subtotal/total` là cache, chưa có gì đảm bảo nó đúng** *(bất biến I2 — S2)*

Hai nguồn sự thật cho cùng một con số tiền. Cache lệch khi: huỷ món sau khi đã cộng, sửa số lượng,
transaction lỗi giữa chừng, hoặc quên gọi hàm tính lại ở một nhánh code mới.

**Đóng bằng 3 lớp, làm cả ba:** ① chỉ **một hàm** `RecalcSession(ctx, tx, sessionID)` được ghi vào
`subtotal/discount/total`, gọi ở cuối mọi transaction thêm/sửa/huỷ món · ② **checkout tính lại từ đầu**,
không tin cache · ③ query đối chiếu I2 chạy mỗi tối ([quality/00 §1](quality/00-system-design.md)).

### F-03
**🟠 Bàn `free` ⟺ không có phiên chưa đóng — chưa có cơ chế bảo vệ** *(bất biến I8 — S2)*

`tables.status` và `table_sessions.status` là hai nguồn sự thật. Bàn hiện `free` trong khi vẫn còn phiên
`open` → quầy mở phiên mới, hoặc dọn bàn nhầm bàn đang có khách.

**Đóng bằng:** hoặc suy `tables.status` từ phiên (không lưu), hoặc giữ cột nhưng chỉ một hàm được ghi + query đối chiếu I8 mỗi tối.

### F-04
**🟡 Sơ đồ ER vẽ thiếu đường `payments → orders` — ✅ ĐÓNG 2026-08-10** *(S2)*

Schema vốn đã đúng (`payments` có cả `order_id` lẫn `table_session_id`, ràng buộc `chk_pay_target` bắt đúng
một cột khác `NULL`). Chỉ sơ đồ mục 2.1 vẽ `payments` treo dưới `table_sessions`, khiến người đọc — kể cả
người rà soát thiết kế — tưởng đơn ship không có chỗ ghi tiền.

**Bài học giữ lại:** sơ đồ và schema lệch nhau thì **sơ đồ là thứ người ta đọc và tin**. Sửa schema thì sửa sơ đồ trong cùng một commit.

**Hệ quả còn phải nhớ:** báo cáo doanh thu ngày phải cộng **cả hai nguồn** — `payments` theo `table_session_id`
và theo `order_id`. Query chỉ `JOIN table_sessions` sẽ báo thiếu toàn bộ doanh thu ship/pickup.

### F-05
**🟠 Ba việc trong scope chưa có thiết kế** *(S2)*

| Việc trong [scope](project_preparation/00-scope.md) | Thiếu gì | Đề xuất |
|---|---|---|
| Luồng ship có bước **"đóng gói"** | Danh sách trạm không có trạm đóng gói | Không thêm trạm. Cho `gap_banh` nhận task đóng gói, phân biệt bằng `order.channel`, nhãn "MANG ĐI" nền khác màu |
| Quầy được **"sửa / huỷ món"** | Task đã sinh, có khi trạm đã làm xong | Task `done` → **không cho huỷ món**, chỉ giảm giá trên phiên. Task `todo`/`doing` → huỷ task + ghi `order_status_history` |
| Quầy được **"gộp / tách phiếu bàn"** | `orders.table_session_id` là khoá cứng | Đổi `session_id` trong transaction + `RecalcSession` cả hai phiên + ghi log. **Đẩy sang v2** |

Chốt hai dòng đầu ngay (rẻ), đẩy gộp/tách phiếu sang roadmap v2.

### F-06
**🟠 `order_tasks.status` có cả `waiting` lẫn `todo`, chưa ai định nghĩa** *(S3)*

[000003_orders.up.sql:67](be/migrations/000003_orders.up.sql#L67) cho phép cả hai, nhưng chưa có code nào
nói khi nào dùng `waiting`. Nhiều khả năng ý định là: đơn `qr_table` chưa quầy duyệt thì task ở `waiting`.
Phải **chốt trước khi viết luồng nổ combo**, nếu không mỗi trạm hiểu một kiểu.

### F-07
**🟠 `orders.status` có 8 giá trị nhưng không có bảng chuyển trạng thái hợp lệ** *(S3)*

`order_status_history` ghi lại được lịch sử nhưng **không chặn** bước nhảy sai — ví dụ `pending → completed`
bỏ qua bếp. Luật này phải nằm ở tầng service, viết thành map `from → []to` + test.

### F-08
**🟠 Ràng buộc kiến trúc ẩn: BE chỉ được chạy đúng 1 instance** *(S2)*

SSE giữ kết nối trong bộ nhớ process. Thêm `deploy: replicas: 2` vào compose để "chạy nhanh hơn" →
màn hình trạm nối vào replica A không nhận được event sinh ở replica B → **mất việc một cách ngẫu nhiên, cực khó debug**.

**Đóng bằng:** ghi comment cảnh báo ngay trong `docker-compose.prod.yml` khi tạo file đó. Muốn scale ngang thì cần Redis pub/sub trước.

Các ràng buộc khác cùng loại (chấp nhận được ở quy mô 11 bàn, ghi ra để không vô tình phá): không hàng đợi ·
polling 20s dự phòng cho SSE · không cache · một DB · tất cả trên 1 VPS.

### F-09
**🟢 Múi giờ đã xử lý đúng — giữ nguyên và giữ test case** *(S2, S3)*

MySQL `--default-time-zone=+07:00`, `TZ` trong container, `time.Local = cfg.Location` ngay đầu `run()`.
Giữ **test `23:30 UTC` (= 06:30 VN hôm sau) → quán MỞ** — đây là case duy nhất bắt được lỗi nếu ai đó dùng
`time.Now()` thay vì giờ VN. Nếu sau này chạy MySQL ngoài Docker thì phải set múi giờ thủ công.

---

## B. Lệch giữa tài liệu và code

### F-10
**🟡 Ba phiên bản `open_key` khác nhau ở ba tài liệu** *(S4)*

| Nơi | Bản đang ghi |
|---|---|
| [be/migrations/000002:38](be/migrations/000002_tables_staff.up.sql#L38) | `BIGINT`, `IF(status = 'open', table_id, NULL)` ← đang chạy, có lỗi [F-01](#f-01) |
| [step.md §2.3](step.md) | `BIGINT`, `IF(status IN ('open','billing'), …)` ← bản đúng |
| [quality/01-database.md §2](quality/01-database.md) | `VARCHAR(64)`, `IF(closed_at IS NULL, CONCAT('T', table_id), NULL)` ← bản thứ ba, không khớp cái nào |

Ai đọc `quality/01` rồi copy sẽ tạo ra schema thứ ba. **Đóng cùng lúc với [F-01](#f-01):** sửa cả ba về một bản.

### F-11
**🟡 Index đề xuất lệch index thực tế** *(S4)*

[quality/01-database.md §5](quality/01-database.md) đề xuất `table_sessions(closed_at, table_id)`,
trong khi migration thật tạo `idx_session_table_status (table_id, status)`. Query POS lọc theo `status`,
nên index thực tế mới là index đúng — sửa tài liệu, không sửa code.

### F-12
**🟠 `seed.sql` thiếu `staff` và `tables`** *(S3)*

[step.md §2.5](step.md) có phần seed 11 bàn kèm `qr_token`, nhưng [seed.sql](be/migrations/seed.sql) thực tế
chỉ insert: `categories`, `products`, `product_components`, `product_option_groups`, `product_options`,
`product_stations`, `store_settings`. **Không có bàn nào, không có tài khoản nào.**

Hệ quả: không đăng nhập được ngay cả khi API auth viết xong; luồng QR không test được đầu-cuối.

**Đóng bằng:** thêm 1 hàng `staff` role `owner` (`password_hash` bcrypt, PIN hash) + 11 bàn với `qr_token`
sinh bằng `crypto/rand` — **không dùng số bàn**, không dùng `UUID()` của MySQL cho token thật.

### F-13
**🟡 README ghi "26 unit test", thực tế 32 case** *(S3, S4 kiểm lại)*

`go test ./internal/menu/ -v` hôm nay: **32 case pass** (13 hàm test), cộng 3 test tích hợp.
Sửa [README.md:15](README.md#L15).

### F-14
**🟡 Cổng fallback trong compose không khớp tài liệu** *(S3)*

[docker-compose.yml:16](deploy/docker-compose.yml#L16) dùng `${MYSQL_HOST_PORT:-3308}` và
[dòng 63](deploy/docker-compose.yml#L63) dùng `${BE_HOST_PORT:-8081}`, trong khi `.env`/`.env.example`/README
đều theo `3306`/`8080`. Chạy đúng `--env-file ../.env` thì không sao; quên cờ đó thì mọi lệnh `curl` trong
README đều fail — mất thời gian debug vô ích.

**Đóng bằng:** đổi fallback thành `3306`/`8080`, hoặc bỏ hẳn fallback để thiếu env là báo lỗi ngay.

### F-15
**🟡 `FE_HOST_PORT` khai báo nhưng compose không có service `fe`** *(S3)*

Biến ở [.env.example](.env.example) chờ sẵn, chưa có gì dùng. Đóng cùng lúc với [F-30](#f-30).

---

## C. Backend

### F-16
**🟠 Chưa có tầng `internal/service/`** *(S3)*

Hiện mới có `handler → store → menu`. Đặt đơn cần transaction nhiều bảng, không nhét vào handler được.
Đây là **mảnh khoá**: xong `service/order.go` + `POST /api/v1/orders` thì QR bàn, POS và màn hình bếp
đều dùng lại được cùng một service.

Trong một transaction: đọc product từ DB → `CalcItemPrice` → ghi `orders` + `order_items` +
`order_item_options` (snapshot) → nổ `order_tasks` theo `product_stations` + `product_components` →
ghi `order_status_history`.

### F-17
**🟠 Cột snapshot đã có ở DB, code ghi chưa được viết** *(S3)*

`order_items` đã có `product_name`, `base_price`, `options_price`, `unit_price`, `line_total`;
`order_item_options` đã có `group_name`, `option_name`, `price_delta`. Nhưng chưa dòng code nào ghi vào.
Đây là quy tắc #2 trong [README](README.md#quy-tắc-không-được-phá) — không snapshot thì tăng giá làm sai
toàn bộ đơn cũ và báo cáo doanh thu. Đóng cùng [F-16](#f-16).

### F-18
**🟠 Chưa có test đồng thời chứng minh ràng buộc chặn thật** *(S2, S3)*

Ràng buộc "1 phiên mở / bàn" nằm ở DB nhưng chưa ai chứng minh nó chặn được. Cần:
10 goroutine cùng `OpenSession(tableID)` → **đúng 1 thành công, 9 lỗi**, DB chỉ có 1 phiên.
BE bắt lỗi duplicate key và **trả về phiên đang mở**, không tạo mới. Chạy với `-race`.

Ba luồng đồng thời khác phải test cùng lúc: hai trạm cùng bấm "xong" một task
(`UPDATE … WHERE status='doing'` + kiểm `RowsAffected`, trả 409) · bấm đúp nút đặt đơn (idempotency key) ·
checkout hai lần (`SELECT … FOR UPDATE`).

Đây là loại bug **chỉ xuất hiện ở quán thật vào giờ cao điểm**.

### F-19
**🟡 Ba nhóm secret đọc vào config nhưng chưa code nào dùng** *(S3)*

`JWT_SECRET` (chờ auth), `QR_SECRET` (chờ sinh token bàn), `TELEGRAM_BOT_TOKEN`/`CHAT_ID` (chờ thông báo đơn ship).
Không hại gì, nhưng đừng nhầm "đã có trong env" với "đã chạy".

### F-20
**🟠 Chưa có `be/api/openapi.yaml`** *(S3)*

[quality/03-frontend.md](quality/03-frontend.md) muốn FE sinh type từ spec, không gõ tay. Chưa có spec thì
FE sẽ gõ tay và lệch BE — lỗi tích hợp phổ biến nhất. Viết tay spec cho ~25 endpoint, kèm quy tắc:
**đổi shape response mà không sửa `openapi.yaml` = PR bị từ chối.**

### F-21
**🟡 Chưa có rate limit và `request_id`** *(S3)*

`POST /t/:token/orders` cần giới hạn theo token bàn (vd 5 đơn / 5 phút / bàn) chống spam;
`/staff/login` cần giới hạn chống brute force PIN 4 số. Log hiện là plaintext không có `request_id`
([main.go:120](be/cmd/server/main.go#L120)) → không truy được một request qua nhiều dòng log khi quán đang cháy.

---

## D. DevOps

### F-22
**🔴 Repo có `.git` nhưng 0 commit** *(S3, S4 kiểm lại)*

`git rev-list --count --all` = **0**. File đã `git add` nhưng chưa commit lần nào: không có lịch sử,
không revert được, không CI được, một lệnh xoá nhầm là mất sạch. **Việc 30 giây, rủi ro cao nhất hiện tại.**

### F-23
**🟠 Chưa có `Makefile`** *(S3)*

[quality/README.md](quality/README.md) đặt `make check` làm **cổng chất lượng duy nhất** — mà file đó không tồn tại.
Tiêu chuẩn chưa thực thi được thì chưa tính là có. Bắt đầu tối thiểu:
`make check = go build ./... && go vet ./... && go test ./... -race`, thêm lint/E2E sau.

### F-24
**🟠 Chưa có `.golangci.yml`, chưa lint lần nào** *(S3)*

Code đã có sẵn `//nolint:errcheck` viết chờ linter mà linter chưa chạy bao giờ. Chạy lần đầu lúc code còn ít
(1.146 dòng) là rẻ nhất. Bộ linter tối thiểu: `errcheck`, `govet`, `staticcheck`, `gosec`, `sqlclosecheck`,
`rowserrcheck`, `bodyclose`, `contextcheck` — `errcheck` một mình bắt hết chỗ bỏ quên `err`, mà một `err`
bị bỏ quên trong transaction nghĩa là commit một transaction đã hỏng.

### F-25
**🟠 Chưa có CI** *(S3)* — không có gì chặn code hỏng vào nhánh chính. CI phải gọi đúng `make check`: một chỗ định nghĩa, hai nơi dùng.

### F-26
**🟠 `.down.sql` viết đủ nhưng chưa từng chạy thử** *(S3)*

Vòng `up → down -all → up → seed → assert 8 món` bắt được: `.down.sql` viết sai, thứ tự drop foreign key sai,
migration không idempotent. Rollback migration là thao tác lúc **7h sáng đang cháy** — không phải lúc thử lần đầu.

### F-27
**🔴 Chưa có script backup, chưa từng restore thử** *(S3)*

Chưa có `mysqldump` cron, chưa diễn tập restore. Ba việc bắt buộc khi có backup:
① `gzip -t` + kiểm size > 10KB ngay sau khi tạo (file 200 byte nghĩa là dump lỗi nhưng vẫn tạo file) ·
② diễn tập restore **hàng tháng, làm thật**, đối chiếu số đơn với sổ giấy ·
③ backup phải **rời khỏi VPS** — nằm cùng VPS với dữ liệu gốc thì không phải backup.

🔴 vì chỉ đỏ đúng lúc mất dữ liệu, nhưng chỉ thực sự cấp bách khi bắt đầu chạy thật ở quán.

### F-28
**🟡 Log plaintext, chưa xoay vòng** *(S3)* — log ăn hết ổ VPS; xem thêm [F-21](#f-21) về `request_id`.

### F-29
**🟡 Build tại chỗ, không tag image theo git SHA** *(S3)* — không rollback 30 giây được. Chỉ cần khi có production; đi kèm [F-22](#f-22) (không có commit thì không có SHA để tag).

---

## E. Frontend & nội dung

### F-30
**🟠 Frontend 0% — chưa có thư mục `fe/`** *(S3)*

Không có `package.json`, không có file `.tsx` nào. Nhưng **nhóm route `(shop)/menu` bắt đầu được ngay hôm nay**:
`/settings`, `/categories`, `/products`, `/products/:slug`, `/orders/quote` đều đã chạy. Ba nhóm còn lại
(QR bàn, staff, admin) bị backend chặn.

**Thứ tự:** `create-next-app` → thêm service `fe` vào compose ([F-15](#f-15)) → API client + hàm format tiền VN
dùng chung → `menu/` + `menu/[slug]`. Làm đúng chỗ đó thì các trang còn lại chỉ là lặp lại khuôn.

### F-31
**🟡 Ràng buộc UI đã chốt là yêu cầu nghiệp vụ, không phải gu thẩm mỹ** *(S3)*

Dễ bị người viết FE tự ý đổi:

- Chọn **Chay** → hàng "Lượng nhân" **biến mất hẳn**, không phải làm mờ. Khớp với backend: `groupApplicable`
  sẽ **từ chối** nếu FE vẫn gửi lên — không âm thầm bỏ qua, vì bỏ qua sẽ đẩy phiếu mâu thuẫn xuống bếp.
- Nhân / Lượng nhân là **2 hàng nút bấm to**, không dropdown. Giá đổi ngay khi bấm, luôn hiện trên nút.
- Màn hình trạm: tên món ≥ 24px, số lượng ≥ 40px, một task = một thẻ, **chỉ 1 nút `Xong`**,
  **màu theo thời gian chờ** (trắng < 3 phút → vàng 3–7 → đỏ > 7) — đây là thứ giúp không bỏ sót bàn.
- Chống bấm đúp: disable nút khi đang chờ (mạng quán chậm, khách bấm 2 lần).

### F-32
**🟢 Năm mẩu dữ liệu thật còn thiếu** *(S1)*

Địa chỉ đầy đủ · **số tài khoản ngân hàng cho VietQR** · ảnh 8 món · logo · domain.
Không chặn việc code (nhập ở Admin › Cài đặt), nhưng **STK ngân hàng chặn trang thanh toán QR chạy thật**.

---

## Thứ tự đóng finding

Chọn theo *rủi ro trên mỗi phút bỏ ra*, không theo độ khó:

| Ưu tiên | Finding | Vì sao trước |
|---|---|---|
| 1 | [F-22](#f-22) `git commit` | 30 giây, gỡ rủi ro mất sạch |
| 2 | [F-01](#f-01) + [F-10](#f-10) migration `open_key` | Lỗi mất tiền đang nằm trong code, tài liệu lại ghi đã sửa |
| 3 | [F-23](#f-23) `Makefile` + [F-24](#f-24) lint | Cổng chất lượng phải tồn tại trước khi code nhiều lên |
| 4 | [F-12](#f-12) seed `staff` + `tables` | Không có nó thì auth và QR không test được đầu-cuối |
| 5 | [F-06](#f-06) chốt `waiting`, [F-07](#f-07) bảng chuyển trạng thái | Phải chốt **trước** khi viết `service/order.go` |
| 6 | [F-16](#f-16) + [F-17](#f-17) + [F-02](#f-02) service đặt đơn | Mảnh khoá — mở đường cho QR bàn, POS, bếp |
| 7 | [F-18](#f-18) test đồng thời | Nghiệm thu F-01 và F-02 |
| 8 | [F-25](#f-25) CI, [F-26](#f-26) vòng up→down→up | Khoá lại mọi thứ ở trên |
| 9 | [F-14](#f-14) cổng, [F-13](#f-13) số test, [F-11](#f-11) index | Rẻ, gộp vào một commit dọn tài liệu |
| 10 | [F-20](#f-20) OpenAPI → [F-30](#f-30) FE `menu` | Spec trước, type sinh ra, rồi mới dựng trang |
| Trước khi chạy thật | [F-27](#f-27) backup, [F-08](#f-08) cảnh báo 1 instance, [F-32](#f-32) STK ngân hàng | Chỉ cần khi có production, nhưng **bắt buộc** |

## Ba thứ không bao giờ được thoả hiệp

| # | Quy tắc | Vi phạm = | Finding liên quan |
|---|---|---|---|
| 1 | **BE luôn tính lại giá từ DB**, không tin FE | Khách đặt món 0đ | ✅ đang giữ đúng — [F-17](#f-17) giữ nốt phần snapshot |
| 2 | **Backup trước mọi migration**, và backup phải restore được | Mất toàn bộ đơn hàng | [F-27](#f-27) |
| 3 | **Không deploy trong giờ bán 6h–11h** | Sự cố đúng lúc đông khách nhất | — |

---

## Cách dùng file này

- Mỗi finding có **ID cố định**. Task, commit message và tài liệu khác trỏ tới bằng ID, không mô tả lại.
- Đóng một finding: đổi trạng thái sang ✅ **ĐÓNG**, ghi **ngày** và **cách kiểm chứng** (test nào, lệnh nào).
  Không xoá dòng — finding đã đóng là thứ chống tái phát.
- Tài liệu ghi "đã sửa" mà code chưa sửa thì trạng thái là ⚠️ **MỞ LẠI**, không phải đóng.
  [F-01](#f-01) là ví dụ: đúng lỗi đó suýt trôi qua vì ba tài liệu đều ghi đã vá.
- Phát hiện mới: thêm vào cuối bảng tổng hợp với ID kế tiếp, ghi rõ session nguồn.
