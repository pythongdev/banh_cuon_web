# task.md — Việc tiếp theo là gì

> Cập nhật **2026-08-10**. File này nối [status/](status/) (đang có gì) với [step.md](step.md)
> (định làm gì) thành **một hàng đợi có thứ tự**.
>
> - [step.md](step.md) = kế hoạch đầy đủ, không có thứ tự thi công.
> - [status/](status/README.md) = ảnh chụp thực tế, không nói làm gì tiếp.
> - **task.md (file này)** = làm gì tiếp, theo thứ tự nào, **và phải đóng finding nào trước**.
> - [quality/05-checklist.md](quality/05-checklist.md) = định nghĩa "XONG" của mỗi task.

---

## Task tiếp theo — làm ngay

```
┌──────────────────────────────────────────────────────────────────┐
│  T-03  `.golangci.yml` + sửa hết cảnh báo                        │
│  T-02 XONG: có Makefile, `make check` = build → vet → test,      │
│  chạy xanh. F-02 ĐÓNG. Nhưng `check` CHƯA có lint — `lint` là    │
│  target rời, thiếu golangci-lint thì báo lỗi rõ ràng.            │
│  Finding phải đóng trước: F-02 ✅                                │
│  Mất: ~1 giờ (1.146 dòng code chưa từng qua linter)              │
└──────────────────────────────────────────────────────────────────┘
```

Sau T-01, ba task nền (T-02 → T-04) phải xong **trước khi viết dòng code nghiệp vụ nào**,
vì [quality/](quality/README.md) lấy `make check` làm cổng chất lượng duy nhất mà file đó chưa tồn tại.

---

## Sổ Finding

Finding = **thứ đã biết là sai/thiếu, chặn việc khác**. Task nào có finding trong cột
"Finding phải đóng" thì **không được bắt đầu** cho tới khi finding đó `ĐÓNG`.

| ID | Finding | Nguồn | Mức | Đóng khi |
|----|---------|-------|-----|----------|
| **F-01** | Repo chưa có commit nào (`git log` báo *does not have any commits yet*) | [status/04](status/04-devops.md#chưa-có) | ✅ ĐÓNG (2026-08-10, `b5a7e21`) | `git log --oneline` ra ≥ 1 dòng — 37 file đã vào git; message commit là `sdfg`, xấu nhưng **không rewrite** vì đó là gốc lịch sử |
| **F-02** | Không có `Makefile` — `make check` được nhắc khắp [quality/](quality/README.md) nhưng không tồn tại | [status/04](status/04-devops.md#chưa-có) | ✅ ĐÓNG (2026-08-10) | `make check` chạy được và xanh — [Makefile](Makefile) ở gốc repo, `check = build → vet → test -race`. **Chưa gồm** `lint` (T-03), `db-test` (T-05), `test-fe` (T-23); mỗi task đó gắn thêm một bước vào `check` |
| **F-03** | Không có `.golangci.yml`; code đã viết sẵn `//nolint:errcheck` chờ linter chưa từng chạy | [status/04](status/04-devops.md#chưa-có) | 🟠 Cao | `golangci-lint run` sạch, gắn vào `make check` |
| **F-04** | Cổng fallback compose là `3308`/`8081`, trong khi `.env` và README dùng `3306`/`8080` | [status/04](status/04-devops.md#lỗi-lệch-cần-sửa) | 🟡 Vừa | Fallback trong [docker-compose.yml](deploy/docker-compose.yml) khớp README, hoặc bỏ hẳn fallback |
| **F-05** | README ghi "26 unit test", thực tế **32 case** pass | [status/README](status/README.md#hai-điểm-lệch-nhỏ-giữa-tài-liệu-và-thực-tế) | 🟢 Thấp | Sửa số trong [README.md](README.md) |
| **F-06** | `order_tasks.status` có **cả `waiting` lẫn `todo`** ([000003:67](be/migrations/000003_orders.up.sql#L67)) nhưng chưa ai định nghĩa khi nào dùng cái nào | [status/01](status/01-database.md#rủi-ro-cần-theo-dõi) | 🔴 Chặn | Chốt bằng văn bản: đơn `qr_table` chưa duyệt → `waiting`; sau khi quầy confirm → `todo`. Ghi vào [step.md §3.4](step.md) |
| **F-07** | `orders.status` có 8 giá trị nhưng **không có bảng chuyển trạng thái hợp lệ** ở đâu cả — DB không chặn `pending → completed` | [status/01](status/01-database.md#rủi-ro-cần-theo-dõi) | 🔴 Chặn | Có bảng chuyển trạng thái viết ra + hàm `canTransition()` ở tầng service + test ca nhảy sai |
| **F-08** | Chưa seed `staff` — không có tài khoản `owner` nào, kể cả khi API auth viết xong cũng không đăng nhập được | [status/01](status/01-database.md#chưa-có) | 🟠 Cao | `seed.sql` hoặc CLI `create-staff` tạo được 1 hàng `owner` với `password_hash` bcrypt |
| **F-09** | Chưa seed `tables` — [seed.sql](be/migrations/seed.sql) **không có** `INSERT INTO tables`, chưa có `qr_token` nào | [status/01](status/01-database.md#chưa-có) | 🟠 Cao | 11 bàn tồn tại, mỗi bàn có `qr_token` random 32 ký tự (không phải số bàn) |
| **F-10** | Chưa có tầng `internal/service/` — hiện chỉ `handler → store`, không có chỗ đặt transaction nhiều bảng | [status/02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | 🔴 Chặn | Thư mục tồn tại, `order.go` bọc transaction đúng |
| **F-11** | Chưa có `be/api/openapi.yaml`; [quality/03](quality/03-frontend.md) cấm gõ tay type FE | [status/02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | 🟠 Cao | Spec mô tả đủ endpoint đang chạy, FE `npm run gen:api` sinh được type |
| **F-12** | Chưa có thư mục `fe/`, và compose khai báo `FE_HOST_PORT` nhưng **không có service `fe`** | [status/03](status/03-frontend.md) | 🟠 Cao | `fe/package.json` tồn tại + service `fe` trong [docker-compose.yml](deploy/docker-compose.yml) |
| **F-13** | File `.down.sql` đã viết nhưng **chưa từng chạy thử** — rollback là thao tác lúc 7h sáng đang cháy | [status/04](status/04-devops.md#chưa-có) | 🟠 Cao | `make db-test` chạy trọn `up → down → up → seed` và xanh |
| **F-14** | Logger là plaintext, **không có `request_id`** ([main.go:120](be/cmd/server/main.go#L120)) | [status/04](status/04-devops.md#chưa-có) | 🟡 Vừa | Log JSON có `request_id`, và có `order_id`/`session_id` ở đường ghi đơn ([checklist A](quality/05-checklist.md)) |
| **F-15** | Không có script backup, **chưa từng restore thử** | [status/04](status/04-devops.md#chưa-có) | 🟠 Cao | `deploy/backup.sh` chạy ra file, **và** đã restore file đó vào DB tạm, đối chiếu số đơn khớp |
| **F-16** | Không có CI — không có gì chặn code hỏng vào nhánh chính | [status/04](status/04-devops.md#chưa-có) | 🟡 Vừa | GitHub Actions gọi **đúng** `make check` (một chỗ định nghĩa, hai nơi dùng) |
| **F-17** | Chưa có rate limit — `POST /t/:token/orders` mở toang cho spam | [status/02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | 🟠 Cao | Giới hạn theo token bàn (vd 5 đơn / 5 phút) + test trả 429 |
| **F-18** | Chưa có test đồng thời chứng minh `open_key` chặn thật 2 phiên/bàn | [status/02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | 🟡 Vừa | Test 2 goroutine cùng mở phiên bàn 5 → đúng 1 thành công, 1 lỗi duplicate key |
| **F-19** | `TELEGRAM_BOT_TOKEN` đã đọc vào config nhưng **chưa có code gửi** | [status/02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | 🟡 Vừa | Đặt đơn ship → Telegram báo trong 5 giây; lỗi gửi chỉ log, không làm hỏng đơn |
| **F-20** | **Hai hệ mã ID đụng nhau**: `F-01` ở file này = "chưa có commit", còn [F-01 trong finding.md](finding.md) = lỗi `open_key` migration. Cùng mã, khác nội dung — nói "làm F-01" là mơ hồ | phát hiện 2026-08-10 khi làm T-01 | 🟠 Cao | Chốt **một** sổ finding duy nhất (đề xuất: `finding.md` là nguồn gốc, task.md chỉ trỏ tới), hoặc đổi tiền tố một bên (vd `T-F-01`) |

**Trạng thái finding:** tất cả đang `MỞ` trừ các dòng đã ghi `✅ ĐÓNG`. Khi đóng, sửa cột Mức thành `✅ ĐÓNG (ngày, commit)` — **không xoá dòng**, để còn biết vì sao từng quyết định như vậy.

---

## Bảng task

Cột **Finding phải đóng** là điều kiện tiên quyết: còn finding nào ở đó chưa `ĐÓNG` thì task chưa được bắt đầu.

### Giai đoạn 0 — Nền chất lượng (làm hôm nay, ~2 giờ)

| # | Task | Kế hoạch | Trạng thái hiện tại | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|----------|---------------------|-------------------|------------------------|
| ~~**T-01**~~ ✅ | `git commit` mốc hiện tại | — | [04](status/04-devops.md#thứ-tự-nên-làm) | — | `git log --oneline` ra 1 dòng → **đã đóng F-01** (2026-08-10) |
| ~~**T-02**~~ ✅ | `Makefile`: `check = go build && go vet && go test` | [quality/04 §1](quality/04-devops.md) | [04](status/04-devops.md#chưa-có) | F-01 ✅ | `make check` xanh → **đã đóng F-02** (2026-08-10). `make help` liệt kê 14 target |
| **T-03** | `.golangci.yml` + sửa hết cảnh báo trên 1.146 dòng | [quality/02](quality/02-backend.md) | [04](status/04-devops.md#chưa-có) | F-02 | `make check` gồm cả lint, vẫn xanh → đóng **F-03** |
| **T-04** | Sửa cổng fallback compose về `3306`/`8080` | — | [04](status/04-devops.md#lỗi-lệch-cần-sửa) | F-01 | `docker compose up` **không** `--env-file` vẫn ra đúng cổng README → đóng **F-04**, **F-05** |
| **T-05** | `make db-test`: `up → down → up → seed` | [quality/04](quality/04-devops.md) | [01](status/01-database.md#chưa-có) | F-02 | Lệnh chạy trọn vòng, xanh → đóng **F-13** |
| **T-06** | CI GitHub Actions gọi `make check` | [quality/04 §3](quality/04-devops.md) | [04](status/04-devops.md#chưa-có) | F-02, F-03 | Push lên → CI xanh → đóng **F-16** |

### Giai đoạn 1 — Backend đặt đơn (mảnh khoá lớn nhất)

> Xong giai đoạn này thì QR bàn, POS và màn hình bếp **đều dùng lại cùng một service**.
> Đây là tuần 3 trong [lộ trình 8 tuần](step.md#lộ-trình-8-tuần).

| # | Task | Kế hoạch | Trạng thái hiện tại | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|----------|---------------------|-------------------|------------------------|
| **T-07** | **Chốt ngữ nghĩa trạng thái** — `waiting` vs `todo`; bảng chuyển `orders.status` hợp lệ | [step.md §3.4](step.md) | [01](status/01-database.md#rủi-ro-cần-theo-dõi) | F-01 | Một bảng chuyển trạng thái viết ra giấy/markdown → đóng **F-06**, **F-07**. **Task giấy tờ, không code — nhưng bỏ qua là mỗi trạm hiểu một kiểu** |
| **T-08** | `internal/service/order.go` — transaction: `CalcItemPrice` → `orders` + `order_items` + `order_item_options` (snapshot) → `order_status_history` | [step.md §3.4](step.md) | [02](status/02-backend.md#việc-tiếp-theo) | F-02, F-06, F-07 | Đặt đơn bằng `curl`, `SELECT` ra `order_items` có snapshot tên+giá → đóng **F-10** |
| **T-09** | **Nổ combo → `order_tasks`** theo `product_components` × `product_stations` | [step.md §3.5](step.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | F-06 (đã đóng ở T-07) | Gọi 1 "Đầy đủ tái" → sinh đúng 6 task như bảng [§3.5](step.md); có test |
| **T-10** | `POST /api/v1/orders` + `GET /api/v1/orders/:code?phone=` | [step.md §3.2](step.md) | [02](status/02-backend.md#api--còn-thiếu-25-endpoint-trên-tổng-số-30) | T-08 | Đặt đơn ship qua `curl`, tra lại được bằng mã + SĐT |
| **T-11** | Kiểm tra giờ mở cửa + `is_accepting_orders` chặn đặt đơn | [step.md §3.4 bước 1](step.md) | chưa có | T-08 | Gọi API lúc 12h → 503 kèm giờ mở cửa; test có mock đồng hồ |
| **T-12** | Log JSON + `request_id` + middleware recovery | [quality/04 §4](quality/04-devops.md) | [04](status/04-devops.md#chưa-có) | F-02 | Một request truy được qua nhiều dòng log → đóng **F-14** |
| **T-13** | `be/api/openapi.yaml` cho toàn bộ endpoint đang chạy | [quality/03](quality/03-frontend.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | T-10 | Spec validate được → đóng **F-11** |
| **T-14** | Gửi Telegram khi có đơn web (ngoài transaction, lỗi chỉ log) | [step.md §3.4 bước 13](step.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | T-10 | Đặt đơn ship → Telegram báo ≤ 5 giây → đóng **F-19** |

### Giai đoạn 2 — Auth, QR bàn, POS, SSE

> Tuần 4. Không bắt đầu khi giai đoạn 1 chưa `curl` được — [step.md](step.md#lộ-trình-8-tuần) nói rõ điều này.

| # | Task | Kế hoạch | Trạng thái hiện tại | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|----------|---------------------|-------------------|------------------------|
| **T-15** | Seed `staff` + CLI `create-staff` (bcrypt) | [step.md §6.6](step.md) | [01](status/01-database.md#chưa-có) | F-02 | Có 1 hàng `owner` trong DB → đóng **F-08** |
| **T-16** | `POST /staff/login` (password + PIN) + middleware JWT phân quyền `role` | [step.md §3.2, §3.8](step.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | F-08, T-08 | Login ra token; gọi endpoint sai role → **403 có test** ([checklist B](quality/05-checklist.md)) |
| **T-17** | Seed `tables` + CLI `create-tables` sinh `qr_token` random 32 ký tự | [step.md §3.6, §6.6](step.md) | [01](status/01-database.md#chưa-có) | F-02 | 11 bàn có token random (không đoán được) → đóng **F-09** |
| **T-18** | Luồng QR bàn: `GET /t/:token`, `POST /t/:token/orders`, `GET /t/:token/bill` | [step.md §3.2](step.md) | [02](status/02-backend.md#api--còn-thiếu-25-endpoint-trên-tổng-số-30) | F-09, T-08, T-09 | Đơn QR sinh task ở trạng thái `waiting`, **chưa** hiện ở bếp |
| **T-19** | Rate limit `POST /t/:token/orders` theo token bàn | [step.md §3.8](step.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | T-18 | Đơn thứ 6 trong 5 phút → 429, có test → đóng **F-17** |
| **T-20** | POS: `POST /staff/sessions`, `.../orders`, `PATCH .../confirm\|cancel`, `.../checkout`, `PATCH /tables/:id/cleaned` | [step.md §3.2](step.md) | [02](status/02-backend.md#api--còn-thiếu-25-endpoint-trên-tổng-số-30) | T-16, T-18 | Chạy trọn luồng bàn bằng `curl`: mở phiên → gọi 2 lần → thu tiền → bàn `cần dọn` |
| **T-21** | Test đồng thời 2 goroutine cùng mở phiên bàn 5 | [step.md §2.3](step.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | T-20 | Đúng 1 phiên được tạo, 1 lỗi duplicate key → đóng **F-18** |
| **T-22** | SSE `GET /staff/stream?station=` | [step.md §3.7](step.md) | [02](status/02-backend.md#tầng-và-cơ-chế-còn-thiếu) | T-20 | `curl -N` thấy `event: task.created` khi quầy confirm đơn |

### Giai đoạn 3 — Frontend

> Tuần 5–7. Nhóm `(shop)/menu` **không bị backend chặn** — có thể bắt đầu song song từ cuối giai đoạn 1.

| # | Task | Kế hoạch | Trạng thái hiện tại | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|----------|---------------------|-------------------|------------------------|
| **T-23** | `create-next-app` + service `fe` trong compose + `tsconfig` strict | [step.md §4.1](step.md) | [03](status/03-frontend.md) — **0%** | F-02, F-04 | `docker compose up` lên đủ 3 tầng → đóng **F-12** |
| **T-24** | API client + `npm run gen:api` từ OpenAPI + hàm format tiền VN | [step.md §5.1](step.md) | [03](status/03-frontend.md#đề-xuất) | F-11, T-23 | Type FE sinh tự động, **không `any`** |
| **T-25** | `(shop)/menu` + `menu/[slug]` — 2 hàng nút, ẩn "Lượng nhân" khi chọn Chay | [step.md §4.3](step.md) | [03](status/03-frontend.md#đề-xuất) | T-24 | Thử ở 360px và 768px; chọn Chay → hàng "Lượng nhân" **biến mất hẳn** |
| **T-26** | `cart` + `checkout` + `orders/[code]` (Zustand, `makeKey` có sort) | [step.md §4.4](step.md) | [03](status/03-frontend.md) | T-10, T-25 | Đặt đơn thật từ điện thoại; bấm đúp nút gửi không tạo 2 đơn |
| **T-27** | `t/[token]/` — menu bàn + tạm tính | [step.md §4.2](step.md) | [03](status/03-frontend.md) | T-18 | Quét QR bàn 5 bằng điện thoại thật, đặt được món |
| **T-28** | `staff/` — login PIN, POS sơ đồ bàn, màn hình trạm, dọn bàn | [step.md §4.3](step.md) | [03](status/03-frontend.md) | T-20, T-22 | Diễn thử một bữa ăn hoàn chỉnh trong quán; màn hình trạm đọc được từ 1 mét |
| **T-29** | `admin/` — settings, products, tables (tải QR), staff, reports | [step.md §4.2](step.md) | [03](status/03-frontend.md) | T-28 | Chủ quán tự sửa được giá và thông tin quán |
| **T-30** | 3 luồng E2E (không nhiều hơn) | [quality/03](quality/03-frontend.md) | [03](status/03-frontend.md) | T-28 | `make check` chạy luôn E2E, vẫn xanh |

### Giai đoạn 4 — Production

> Tuần 8. [status/04](status/04-devops.md#thứ-tự-nên-làm) khuyên **để sau**: làm sớm chỉ tạo cấu hình chờ mốc meo.

| # | Task | Kế hoạch | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|----------|-------------------|------------------------|
| **T-31** | `Caddyfile` — nhớ `flush_interval -1` cho route SSE | [step.md §6.4](step.md) | T-22, T-28 | Màn hình bếp nhận món mới qua HTTPS thật |
| **T-32** | `docker-compose.prod.yml` — không expose 3306/8080 | [step.md §6.5](step.md) | T-31 | `nmap` từ ngoài chỉ thấy 80/443 |
| **T-33** | `deploy/backup.sh` + **diễn tập restore thật** | [step.md §6.7](step.md) | T-32 | Restore vào DB tạm, số đơn và doanh thu khớp → đóng **F-15** |
| **T-34** | Tag image theo git SHA + thử rollback 30 giây | [quality/04 §6](quality/04-devops.md) | T-32 | Rollback về SHA trước, đo đúng ≤ 30s |
| **T-35** | Đào tạo nhân viên + chạy song song sổ giấy 1 tuần | [step.md §7](step.md) | T-34 | 3 ngày liên tiếp số hệ thống khớp sổ giấy |

---

## Phụ thuộc — nhìn nhanh

```
T-01 commit
  └─ T-02 Makefile ──┬─ T-03 lint ─┐
                     ├─ T-05 db-test│
                     └──────────────┴─ T-06 CI
                     │
T-07 chốt trạng thái ┴─→ T-08 service/order ─┬─ T-09 nổ combo ─┐
   (F-06, F-07)                              ├─ T-10 POST /orders ─ T-13 OpenAPI ─┐
                                             └─ T-11 giờ mở cửa                    │
                                                                                   │
T-15 seed staff ─ T-16 auth ─┬─ T-20 POS ─┬─ T-21 test race                        │
T-17 seed tables ─ T-18 QR ──┘            └─ T-22 SSE ─┐                            │
                    └─ T-19 rate limit                 │                            │
                                                       │                            │
T-23 create-next-app ─ T-24 API client ←───────────────┼────────────────────────────┘
   └─ T-25 menu ─ T-26 checkout ─ T-27 QR bàn ─ T-28 staff ─ T-29 admin ─ T-30 E2E
                                                       └─ T-31 Caddy ─ T-32 prod ─ T-33 backup
```

**Đường găng (critical path):** `T-01 → T-02 → T-07 → T-08 → T-16 → T-20 → T-28 → T-31`.
Mọi task ngoài đường này đều có thể trượt vài ngày mà không ảnh hưởng ngày lên sóng.

---

## Quy tắc dùng file này

1. **Một task đang làm tại một thời điểm.** Xong thì đánh dấu, mở task kế.
2. **Task chỉ được coi là xong khi qua [định nghĩa XONG](quality/05-checklist.md#a-định-nghĩa-xong--cho-mỗi-tính-năng)** — `make check` xanh, có test happy path + test lỗi, lỗi hiện tiếng Việt.
3. **Phát hiện vấn đề mới giữa chừng → thêm dòng vào Sổ Finding**, đừng sửa lén rồi quên.
   Finding mới có thể chặn task đang làm; đó là mục đích của cột "Finding phải đóng".
4. **Đóng finding thì ghi ngày + commit**, không xoá dòng.
5. Sau mỗi giai đoạn, cập nhật lại [status/](status/README.md) — status là ảnh chụp thực tế,
   task.md là hàng đợi. Hai file lệch nhau là dấu hiệu có việc làm mà không ghi lại.

> **Ba thứ không bao giờ thoả hiệp**, kể cả khi gấp ([quality/05 §G](quality/05-checklist.md#g-ba-thứ-không-bao-giờ-được-thoả-hiệp)):
> BE luôn tính lại giá từ DB · backup phải restore được · không deploy trong giờ bán 6h–11h.
</content>
</invoke>
