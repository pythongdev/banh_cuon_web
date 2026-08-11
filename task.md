# task.md — Việc tiếp theo là gì

> Cập nhật **2026-08-11**. File này nối [status/](status/) (đang có gì) với [step.md](step.md)
> (định làm gì) thành **một hàng đợi có thứ tự**.
>
> - [step.md](step.md) = kế hoạch đầy đủ, không có thứ tự thi công.
> - [status/](status/README.md) = ảnh chụp thực tế, không nói làm gì tiếp.
> - [finding.md](finding.md) = **sổ finding duy nhất**. Mọi mã `F-xx` trong file này trỏ về đó.
> - **task.md (file này)** = làm gì tiếp, theo thứ tự nào, **và phải đóng finding nào trước**.
> - [quality/05-checklist.md](quality/05-checklist.md) = định nghĩa "XONG" của mỗi task.

---

## Task tiếp theo — làm ngay

Lấy bằng lệnh, đừng chép ra đây (`T-50`, [F-39](finding.md#f-39)): `grep -n '^| \*\*T-' task.md | grep '🔺' | head -1` — `🔺` = chặn mọi session sau; rỗng thì bỏ vế `grep '🔺'`; task xong mở đầu bằng `| ~~**T-` nên tự bị bỏ qua. Session trước làm gì: [finding.md](finding.md) + `git log`.

---

## Cách đọc cột Finding

Finding = **thứ đã biết là sai/thiếu, chặn việc khác**. Toàn bộ nội dung, mức độ và trạng thái
của chúng nằm ở [finding.md](finding.md) — file này **chỉ trỏ tới bằng mã**, không mô tả lại.

- **Cần xong trước** = task khác phải `XONG` trước.
- **Finding phải đóng** = finding phải ở trạng thái ✅ **ĐÓNG** trong [finding.md](finding.md)
  **trước khi bắt đầu** task. Còn 🔓 MỞ hoặc ⚠️ MỞ LẠI thì task chưa được mở.
- **Đóng finding** ở cột đầu ra = làm xong task này thì sang [finding.md](finding.md)
  đổi trạng thái, ghi ngày + cách kiểm chứng. Không xoá dòng.

> **Hai hệ đánh số `F-xx` đã gộp làm một (2026-08-10).** Mục *Sổ Finding* cũ của file này đã bỏ;
> comment trong [Makefile](Makefile) đã đổi sang mã của finding.md (`F-24` lint, `F-26` db-test,
> `F-30` test-fe). Bảng ánh xạ số cũ → số mới nằm ở
> [cuối finding.md](finding.md#-đã-gộp-về-một-sổ-2026-08-10), dùng khi đọc lại commit hoặc ghi chú cũ.

---

## Bảng task

### Giai đoạn 0 — Nền chất lượng (làm hôm nay, ~3 giờ)

| # | Task | Context | Tham chiếu | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|---|-----------|----------------|-------------------|------------------------|
| ~~**T-01**~~ ✅ | `git commit` mốc hiện tại | DEVOPS | [04](status/04-devops.md#thứ-tự-nên-làm) | — | — | `git log --oneline` ra ≥ 1 dòng → **đã đóng [F-22](finding.md#f-22)** (2026-08-10, `b5a7e21`). Còn nợ: **chưa có remote** — 2 commit cùng một ổ cứng thì chưa chống được mất dữ liệu |
| ~~**T-02**~~ ✅ | `Makefile`: `check = go build && go vet && go test -race` | DEVOPS | [quality/04 §1](quality/04-devops.md) · [04](status/04-devops.md#chưa-có) | T-01 | — | `make check` xanh, `make help` liệt kê 14 target → đóng **[F-23](finding.md#f-23)** (2026-08-10) |
| ~~**T-03**~~ ✅ | `.golangci.yml` + sửa hết cảnh báo | BE | [quality/02](quality/02-backend.md) | T-02 | [F-23](finding.md#f-23) ✅ | `make lint` 7 issues → `0 issues.`; `make check` = build → vet → lint → test, EXIT=0 → đóng **[F-24](finding.md#f-24)** (2026-08-11, `783bbe2`) |
| ~~**T-36**~~ ✅ | **Migration `000004_fix_open_key`**: `IF(status IN ('open','billing'), table_id, NULL)` + `.down.sql` + comment "ĐỪNG COPY" ở migration 2 + ba tài liệu về **một bản duy nhất** | DB | [finding.md F-01](finding.md#f-01) | T-02 | — | Test `TestOpenKeyChanPhienThuHaiKhiBanDangBilling` PASS trên schema mới và **FAIL trên schema cũ**; `SHOW CREATE TABLE` ra `in ('open','billing')` → đóng **[F-01](finding.md#f-01)**, **[F-10](finding.md#f-10)** (2026-08-10). Phần đồng thời vẫn là [F-18](finding.md#f-18) ở T-21 |
| **T-04** | Dọn tài liệu một commit: bỏ hẳn fallback cổng compose (`${VAR:?...}`), sửa số test trong README, sửa index đề xuất trong `quality/01` cho khớp migration | DEVOPS ⚠️+NON-CODE | [finding.md F-14](finding.md#f-14) · [04](status/04-devops.md#lỗi-lệch-cần-sửa) | — | — | `docker compose up` thiếu `--env-file` → **dừng ngay kèm câu tiếng Việt**, không lên sai cổng → đóng **[F-14](finding.md#f-14)**, **[F-13](finding.md#f-13)**, **[F-11](finding.md#f-11)** |
| **T-05** | `make db-test`: `up → down -all → up → seed → assert 8 món` | DEVOPS | [quality/04](quality/04-devops.md) · [01](status/01-database.md#chưa-có) | T-02, T-36 ✅ | [F-23](finding.md#f-23) ✅ | Lệnh chạy trọn vòng, xanh → đóng **[F-26](finding.md#f-26)** |
| **T-06** | Đẩy repo lên remote riêng tư + CI GitHub Actions gọi **đúng** `make check` | DEVOPS | [quality/04 §3](quality/04-devops.md) | T-03, T-05 | [F-23](finding.md#f-23) ✅, [F-24](finding.md#f-24) | Push lên → CI xanh → đóng **[F-25](finding.md#f-25)**, và đóng nốt phần "chưa có remote" còn nợ của [F-22](finding.md#f-22) |
| ~~**T-41**~~ ✅ | **Đưa bản vá F-01 vào git**: `000004_fix_open_key.{up,down}.sql` + `session_openkey_integration_test.go` + 5 file luật lane, commit theo từng lane (`git add` đường dẫn cụ thể) | DB+BE ⚠️ | [finding.md F-35](finding.md#f-35) | — | — | `git ls-files be/migrations/000004_fix_open_key.up.sql` ra 1 dòng → đóng **[F-35](finding.md#f-35)** (2026-08-11, `c61765e`). ⚠️ **Lệch kịch bản**: gom 1 commit thay vì chia theo lane — xem [F-35](finding.md#f-35) |
| **T-42** 🔺 | Sửa **1 dòng** `CLAUDE.md:71` — phạm vi "sạch" của bước ĐIỂM LÙI bám theo lane đã khai ở §1, không phải toàn repo. Sửa tại chỗ, **không thêm dòng** (§12 trần 175 dòng) | NON-CODE | [finding.md F-36](finding.md#f-36) | — | — | `sed -n '71p' CLAUDE.md` in ra chữ mới; `wc -l < CLAUDE.md` ≤ 175; session sau chạy xong mà `git log --oneline -6 \| grep -c 'điểm lùi'` = 0 → đóng **[F-36](finding.md#f-36)** |
| **T-40** | Thay khối YAML `.golangci.yml` chép trong `quality/02 §1` bằng **link** tới `be/.golangci.yml` + lý do chọn bộ linter | NON-CODE | [finding.md F-34](finding.md#f-34) | T-03 ✅ | — | `grep -c "linters-settings" quality/02-backend.md` = 0 → đóng **[F-34](finding.md#f-34)** |
| ~~**T-48**~~ ✅ | **Trạng thái finding về một nhà**: giữ ở cột *Trạng thái* bảng tổng hợp `finding.md`; bỏ chữ trạng thái khỏi mọi dòng tiêu đề `### F-xx`, mục chi tiết chỉ còn **bằng chứng** (ngày + *"Đã đóng bằng"* + lệnh). Sửa luôn **F-35 đang lệch** | NON-CODE | [finding.md F-39](finding.md#f-39) | — | — | `awk '/^### F-/{getline; if (/✅ ĐÓNG\|🔓 MỞ\|⚠️ MỞ LẠI/) print NR}' finding.md` ra **rỗng**; trạng thái chỉ còn ở 39 dòng bảng tổng hợp; 7 ngày đóng không mất chỗ nào (2026-08-11, `f0654b5`) |
| ~~**T-49**~~ ✅ | Bỏ bảng *Đối chiếu finding → task* (32 dòng chép tay) ở cuối `task.md`, thay bằng **một dòng lệnh** dò ngược: `grep -n 'finding.md#f-' task.md` | NON-CODE | [finding.md F-39](finding.md#f-39) | T-48 | — | Bảng 43 dòng → 16 dòng; `sed -n '/Đối chiếu finding/,$p' task.md \| grep -c '^\| \[F-'` = 0; lệnh dò **BỎ RƠI** chạy thật ra rỗng = mọi finding 🔓 MỞ đều có task (2026-08-11) |
| ~~**T-50**~~ ✅ | Khối *Task tiếp theo* đầu `task.md` rút còn **1 dòng trỏ** tới dòng task chưa `✅` đầu tiên. Chuyện session trước đã nằm ở `finding.md` + `git log`, không kể lại | NON-CODE | [finding.md F-39](finding.md#f-39) | T-49 | — | Khối 39 dòng → **5 dòng**: `sed -n '/^## Task tiếp theo/,/^---/p' task.md \| wc -l` = 5 (2026-08-11) |
| ~~**T-51**~~ ✅ | Sửa **§4 `CLAUDE.md`** cho khớp §2.1: ghi **một** lần vào nhà của sự thật, nơi khác đặt link; thêm luật *suy ra được bằng lệnh thì cấm chép thành bảng* | NON-CODE | [finding.md F-39](finding.md#f-39) | T-48 ✅, T-49 ✅, T-50 ✅ | — | `wc -l < CLAUDE.md` = 157 ≤ 175; §4 = 12 dòng ≤ 14; dòng dài nhất 373 ≤ 400; `grep -c 'khối đầu file' CLAUDE.md` = 0 → đóng **[F-39](finding.md#f-39)** (2026-08-11). Vế con số còn ở **T-52** |
| **T-52** | **Đo kết quả F-39**: sau khi có 12 commit mới, chạy lại đúng lệnh ghim ở [F-39](finding.md#f-39) trên khoảng commit mới | NON-CODE | [finding.md F-39](finding.md#f-39) | T-51 ✅ | — | Tỉ lệ sổ/code **< 1,5×** (trước khi cắt: 4,0×). Đỏ ⇒ mở lại [F-39](finding.md#f-39), cấm sửa ngưỡng cho vừa số đo (§7) |
| ~~**T-53**~~ ✅ | **`finding.md` khai lane cho từng finding**: cột `Khu vực` (trộn lane với miền `Thiết kế`/`Kiến trúc`/`Nội dung`, trong khi §7 bắt cột này ghi lane) → cột `Context` = lane §1 đóng được nó; sửa 1 chữ tham chiếu ở `CLAUDE.md:106` | NON-CODE | [CLAUDE.md §1](CLAUDE.md) · [§7](CLAUDE.md) | T-48 ✅ | — | `grep -c '\| Khu vực \|' finding.md CLAUDE.md` = 0/0; 39/39 dòng có Context là lane hợp lệ (awk dò giá trị lạ ra **rỗng**); `wc -l < CLAUDE.md` = 157 ≤ 175 (2026-08-11) |
| ~~**T-43**~~ ✅ | **BE — nâng Go lên bản official mới nhất**: `go.mod` `go 1.26.0` + `toolchain go1.26.5`, `go get -u ./... && go mod tidy`, `.golangci.yml` ghi lệnh cài v2.12.2 kèm `GOTOOLCHAIN` | BE | [be/go.mod](be/go.mod) | T-03 ✅ | — | `make check` xanh: build + vet + `0 issues.` + test `-race` (2026-08-11, `05ebb9e`). 3 dep trực tiếp đã là bản mới nhất, 20 dep gián tiếp lên mới |
| ~~**T-44**~~ ✅ | **DEVOPS — nâng image lên bản official mới nhất**: `golang:1.26-alpine`, `alpine:3.24`, `mysql:8.4` LTS, `migrate/migrate:v4.19.1`, `Makefile` sửa lệnh cài linter | DEVOPS | [deploy/docker-compose.yml](deploy/docker-compose.yml) · [04](status/04-devops.md) | T-43 ✅ | — | `make up && make ps && curl -s localhost:8080/healthz` → `{"status":"ok",...}`; `SELECT VERSION()` → `8.4.11`; `/etc/alpine-release` → `3.24.1`; `make test-int` xanh (2026-08-11, `383dc91`). Mở **[F-38](finding.md#f-38)** |
| ~~**T-45**~~ ✅ | **NON-CODE — đồng bộ version trong tài liệu** với stack thật: `step.md` §Stack + §4.1 + compose mẫu, `quality/01`, `quality/03`, `quality/04` | NON-CODE | [finding.md §10](finding.md) | T-44 ✅ | — | `grep -rnE "mysql:8\.0\|golang:1\.25\|alpine:3\.20\|migrate:v4\.17\|Next\.js 14\|caddy:2-alpine\|@v2\.6\.0" --include="*.md" --include="*.yml" --include=Dockerfile --include=Makefile .` = **0 hit** (2026-08-11, `4e9575e`) |
| **T-46** | `make lint` **tự đối chiếu version** golangci-lint: đọc `GOLANGCI_VERSION` từ một chỗ duy nhất trong `Makefile`, lệch thì đỏ kèm lệnh cài đúng | DEVOPS | [finding.md F-37](finding.md#f-37) | T-44 ✅ | — | Cài cố ý bản khác → `make lint` **đỏ**; cài đúng bản → xanh. Dán cả hai output → đóng **[F-37](finding.md#f-37)** |
| **T-47** | **Diễn tập nâng MySQL 8.0 → 8.4 trên bản sao dữ liệu thật**: restore dump vào 8.0, dựng 8.4 lên đúng volume, bấm giờ, rồi chứng minh restore ngược 8.0 chạy được | DEVOPS | [finding.md F-38](finding.md#f-38) | **T-33** (F-27 backup) | [F-27](finding.md#f-27) 🔴 | Thời gian nâng đo được (phải lọt ngoài 6h–11h) + `SELECT VERSION()` cả hai chiều → đóng **[F-38](finding.md#f-38)** |
| **T-39** | Sửa **1 dòng** lý do "tự nạp" ở `project_preparation/AGENTS.md:7` — autoload `AGENTS.md` là hành vi của Codex/Cursor, **không** của Claude Code; lý do thật là định tuyến §1 | NON-CODE | [finding.md F-33](finding.md#f-33) | — | — | `grep -n "tự nạp" project_preparation/AGENTS.md` ra đúng 1 hit đã sửa; `strings -a <claude.exe> \| grep -ic 'agents\.md'` = 4, cả 4 trong prompt `/init` → đóng **[F-33](finding.md#f-33)** |

### Giai đoạn 1 — Backend đặt đơn (mảnh khoá lớn nhất)

> Xong giai đoạn này thì QR bàn, POS và màn hình bếp **đều dùng lại cùng một service**.
> Đây là tuần 3 trong [lộ trình 8 tuần](step.md#lộ-trình-8-tuần).

| # | Task | Context | Tham chiếu | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|---|-----------|----------------|-------------------|------------------------|
| **T-07** | **Chốt ngữ nghĩa trạng thái** — `waiting` vs `todo` (bảng đề xuất đã có sẵn ở [F-06](finding.md#f-06)); bảng chuyển `orders.status` hợp lệ. Ghi thẳng vào comment `ENUM` trong migration | NON-CODE ⚠️+DB | [step.md §3.4](step.md) · [01](status/01-database.md#rủi-ro-cần-theo-dõi) | — | — | Bảng chuyển trạng thái viết ra markdown + comment migration → đóng **[F-06](finding.md#f-06)**, **[F-07](finding.md#f-07)**. **Task giấy tờ, không code — nhưng bỏ qua là mỗi trạm hiểu một kiểu** |
| **T-38** | Chốt 3 việc trong scope chưa có thiết kế: trạm đóng gói cho luồng ship · quầy sửa/huỷ món · gộp/tách phiếu (**đẩy v2**) | NON-CODE | [finding.md F-05](finding.md#f-05) | — | — | Ba quyết định ghi vào [step.md](step.md) → đóng **[F-05](finding.md#f-05)** |
| **T-08** | `internal/service/order.go` — transaction: `CalcItemPrice` → `orders` + `order_items` + `order_item_options` (**snapshot tên + giá**) → `order_status_history` | BE | [step.md §3.4](step.md) · [02](status/02-backend.md#việc-tiếp-theo) | T-07, T-38 | [F-06](finding.md#f-06), [F-07](finding.md#f-07), [F-23](finding.md#f-23) ✅ | Đặt đơn bằng `curl`, `SELECT` ra `order_items` có snapshot tên+giá → đóng **[F-16](finding.md#f-16)**, **[F-17](finding.md#f-17)** |
| **T-37** | `RecalcSession(ctx, tx, sessionID)` — **một hàm duy nhất** ghi `subtotal/discount/total`; checkout tính lại từ đầu; query đối chiếu bất biến I2 + I8 chạy mỗi tối | BE | [quality/00 §1](quality/00-system-design.md) | T-08 | [F-07](finding.md#f-07) | Huỷ món → tổng phiên đúng ngay; query đối chiếu ra 0 dòng lệch → đóng **[F-02](finding.md#f-02)**, **[F-03](finding.md#f-03)** |
| **T-09** | **Nổ combo → `order_tasks`** theo `product_components` × `product_stations` | BE | [step.md §3.5](step.md) | T-08 | [F-06](finding.md#f-06) | Gọi 1 "Đầy đủ tái" → sinh đúng 6 task như bảng [§3.5](step.md); có test |
| **T-10** | `POST /api/v1/orders` + `GET /api/v1/orders/:code?phone=` | BE | [step.md §3.2](step.md) | T-08 | — | Đặt đơn ship qua `curl`, tra lại được bằng mã + SĐT |
| **T-11** | Kiểm tra giờ mở cửa + `is_accepting_orders` chặn đặt đơn | BE | [step.md §3.4 bước 1](step.md) | T-08 | — | Gọi API lúc 12h → 503 kèm giờ mở cửa; **giữ test `23:30 UTC` của [F-09](finding.md#f-09)** |
| **T-12** | Log JSON + `request_id` + middleware recovery + xoay vòng log | BE | [quality/04 §4](quality/04-devops.md) | T-02 | — | Một request truy được qua nhiều dòng log → đóng **[F-28](finding.md#f-28)** và **nửa `request_id` của [F-21](finding.md#f-21)** (nửa rate limit ở T-19) |
| **T-13** | `be/api/openapi.yaml` cho toàn bộ endpoint đang chạy | BE | [quality/03](quality/03-frontend.md) | T-10 | — | Spec validate được → đóng **[F-20](finding.md#f-20)** |
| **T-14** | Gửi Telegram khi có đơn web (ngoài transaction, lỗi chỉ log) | BE | [step.md §3.4 bước 13](step.md) | T-10 | — | Đặt đơn ship → Telegram báo ≤ 5 giây → đóng **phần `TELEGRAM_*` của [F-19](finding.md#f-19)** |

### Giai đoạn 2 — Auth, QR bàn, POS, SSE

> Tuần 4. Không bắt đầu khi giai đoạn 1 chưa `curl` được — [step.md](step.md#lộ-trình-8-tuần) nói rõ điều này.

| # | Task | Context | Tham chiếu | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|---|-----------|----------------|-------------------|------------------------|
| **T-15** | Seed `staff` + CLI `create-staff` (bcrypt + PIN hash) | DB+BE ⚠️ | [step.md §6.6](step.md) · [01](status/01-database.md#chưa-có) | T-02 | — | Có 1 hàng `owner` trong DB → **nửa `staff` của [F-12](finding.md#f-12)** |
| **T-17** | Seed `tables` + CLI `create-tables` sinh `qr_token` 32 ký tự bằng `crypto/rand` | DB+BE ⚠️ | [step.md §3.6, §6.6](step.md) · [01](status/01-database.md#chưa-có) | T-02 | — | 11 bàn có token random (không đoán được, **không phải số bàn**) → đóng nốt **[F-12](finding.md#f-12)** |
| **T-16** | `POST /staff/login` (password + PIN) + middleware JWT phân quyền `role` | BE | [step.md §3.2, §3.8](step.md) | T-08, T-15 | [F-12](finding.md#f-12) | Login ra token; gọi endpoint sai role → **403 có test** ([checklist B](quality/05-checklist.md)) → đóng **phần `JWT_SECRET` của [F-19](finding.md#f-19)** |
| **T-18** | Luồng QR bàn: `GET /t/:token`, `POST /t/:token/orders`, `GET /t/:token/bill` | BE | [step.md §3.2](step.md) | T-08, T-09, T-17 | [F-01](finding.md#f-01) ✅, [F-12](finding.md#f-12) | Đơn QR sinh task ở trạng thái `waiting`, **chưa** hiện ở bếp |
| **T-19** | Rate limit `POST /t/:token/orders` theo token bàn + `/staff/login` chống brute force PIN | BE | [step.md §3.8](step.md) | T-16, T-18 | — | Đơn thứ 6 trong 5 phút → 429, có test → đóng nốt **[F-21](finding.md#f-21)** |
| **T-20** | POS: `POST /staff/sessions`, `.../orders`, `PATCH .../confirm\|cancel`, `.../checkout`, `PATCH /tables/:id/cleaned` | BE | [step.md §3.2](step.md) | T-16, T-18, T-37 | [F-01](finding.md#f-01) ✅, [F-02](finding.md#f-02), [F-03](finding.md#f-03) | Chạy trọn luồng bàn bằng `curl`: mở phiên → gọi 2 lần → thu tiền → bàn `cần dọn` |
| **T-21** | Test đồng thời: 10 goroutine cùng mở phiên bàn 5 · 2 trạm cùng bấm "xong" 1 task · bấm đúp đặt đơn · checkout 2 lần | BE | [step.md §2.3](step.md) | T-20 | — *([F-01](finding.md#f-01) ✅ đã đóng ở T-36)* | Đúng 1 phiên được tạo, 9 lỗi duplicate key, chạy với `-race` → đóng **[F-18](finding.md#f-18)** (đây cũng là nghiệm thu của [F-01](finding.md#f-01)) |
| **T-22** | SSE `GET /staff/stream?station=`; màn hình trạm chỉ query `status IN ('todo','doing')` | BE | [step.md §3.7](step.md) | T-20 | [F-06](finding.md#f-06) | `curl -N` thấy `event: task.created` **khi quầy confirm**, không phải khi khách đặt |

### Giai đoạn 3 — Frontend

> Tuần 5–7. Nhóm `(shop)/menu` **không bị backend chặn** — có thể bắt đầu song song từ cuối giai đoạn 1.

| # | Task | Context | Tham chiếu | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|---|-----------|----------------|-------------------|------------------------|
| **T-23** | `create-next-app` + service `fe` trong compose (dùng `FE_HOST_PORT` đang treo) + `tsconfig` strict | FE ⚠️+DEVOPS | [step.md §4.1](step.md) · [03](status/03-frontend.md) — **0%** | T-04 | [F-14](finding.md#f-14) | `docker compose up` lên đủ 3 tầng → đóng **[F-15](finding.md#f-15)** và mở đường cho **[F-30](finding.md#f-30)** |
| **T-24** | API client + `npm run gen:api` từ OpenAPI + hàm format tiền VN dùng chung | FE | [step.md §5.1](step.md) | T-13, T-23 | [F-20](finding.md#f-20) | Type FE sinh tự động, **không `any`** |
| **T-25** | `(shop)/menu` + `menu/[slug]` — 2 hàng nút bấm to, ẩn **hẳn** "Lượng nhân" khi chọn Chay | FE | [step.md §4.3](step.md) | T-24 | — | Thử ở 360px và 768px; chọn Chay → hàng "Lượng nhân" **biến mất hẳn** (ràng buộc nghiệp vụ ở [F-31](finding.md#f-31), không phải gu thẩm mỹ) |
| **T-26** | `cart` + `checkout` + `orders/[code]` (Zustand, `makeKey` có sort, disable nút khi đang gửi) | FE | [step.md §4.4](step.md) | T-10, T-25 | — | Đặt đơn thật từ điện thoại; bấm đúp nút gửi không tạo 2 đơn → đóng **[F-30](finding.md#f-30)** |
| **T-27** | `t/[token]/` — menu bàn + tạm tính | FE | [step.md §4.2](step.md) | T-18, T-26 | [F-01](finding.md#f-01) ✅ | Quét QR bàn 5 bằng điện thoại thật, đặt được món |
| **T-28** | `staff/` — login PIN, POS sơ đồ bàn, màn hình trạm (tên ≥ 24px, số lượng ≥ 40px, màu theo thời gian chờ **tính từ lúc lên `todo`**), dọn bàn | FE | [step.md §4.3](step.md) | T-20, T-22, T-27 | [F-06](finding.md#f-06) | Diễn thử một bữa ăn hoàn chỉnh trong quán; màn hình trạm đọc được từ 1 mét → đóng nốt **[F-31](finding.md#f-31)** |
| **T-29** | `admin/` — settings (nhập **STK ngân hàng**, địa chỉ, logo), products, tables (tải QR), staff, reports **cộng cả 2 nguồn `payments`** | FE | [step.md §4.2](step.md) | T-28 | — | Chủ quán tự sửa được giá và thông tin quán; trang VietQR chạy thật → đóng **[F-32](finding.md#f-32)** |
| **T-30** | 3 luồng E2E (không nhiều hơn) | FE ⚠️+DEVOPS | [quality/03](quality/03-frontend.md) | T-28 | — | `make check` chạy luôn E2E, vẫn xanh |

### Giai đoạn 4 — Production

> Tuần 8. [status/04](status/04-devops.md#thứ-tự-nên-làm) khuyên **để sau**: làm sớm chỉ tạo cấu hình chờ mốc meo.

| # | Task | Context | Tham chiếu | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|------|---|-----------|----------------|-------------------|------------------------|
| **T-31** | `Caddyfile` — nhớ `flush_interval -1` cho route SSE | DEVOPS | [step.md §6.4](step.md) | T-22, T-28 | — | Màn hình bếp nhận món mới qua HTTPS thật |
| **T-32** | `docker-compose.prod.yml` — không expose 3306/8080, **comment cảnh báo BE chỉ chạy 1 instance** | DEVOPS | [step.md §6.5](step.md) | T-31 | — | `nmap` từ ngoài chỉ thấy 80/443; comment `replicas` có mặt trong file → đóng **[F-08](finding.md#f-08)** |
| **T-33** | `deploy/backup.sh` (`gzip -t` + kiểm size, đẩy **rời khỏi VPS**) + **diễn tập restore thật** | DEVOPS | [step.md §6.7](step.md) | T-32 | — | Restore vào DB tạm, số đơn và doanh thu khớp → đóng **[F-27](finding.md#f-27)** |
| **T-34** | Tag image theo git SHA + thử rollback 30 giây | DEVOPS | [quality/04 §6](quality/04-devops.md) | T-06, T-32 | [F-22](finding.md#f-22) | Rollback về SHA trước, đo đúng ≤ 30s → đóng **[F-29](finding.md#f-29)** |
| **T-35** | Đào tạo nhân viên + chạy song song sổ giấy 1 tuần | NON-CODE | [step.md §7](step.md) | T-34 | — | 3 ngày liên tiếp số hệ thống khớp sổ giấy |

---

## Phụ thuộc — nhìn nhanh

```
T-01 commit ✅
  └─ T-02 Makefile ✅ ─┬─ T-03 lint ✅ ─────────┐
                       ├─ T-36 vá open_key ✅ ┐ │
                       ├─ T-05 db-test ←──────┘ │
                       └───────────────────────┴─ T-06 remote + CI ───────── T-34 rollback
T-04 dọn tài liệu (cổng, README, index) ─ T-23 ↓
                     │
T-07 chốt trạng thái ┤
T-38 chốt 3 thiết kế ┴─→ T-08 service/order ─┬─ T-37 RecalcSession ─┐
                                             ├─ T-09 nổ combo       │
                                             ├─ T-10 POST /orders ─ T-13 OpenAPI ─┐
                                             └─ T-11 giờ mở cửa                   │
T-12 log request_id                                                               │
                                                                                  │
T-15 seed staff ─ T-16 auth ─┬─ T-20 POS ─┬─ T-21 test đồng thời (F-18)           │
T-17 seed tables ─ T-18 QR ──┘            └─ T-22 SSE ─┐                           │
                    └─ T-19 rate limit                 │                           │
                                                        │                          │
T-23 create-next-app ─ T-24 API client ←────────────────┼──────────────────────────┘
   └─ T-25 menu ─ T-26 checkout ─ T-27 QR bàn ─ T-28 staff ─ T-29 admin ─ T-30 E2E
                                                        └─ T-31 Caddy ─ T-32 prod ─ T-33 backup
```

**Đường găng (critical path):** `T-01 ✅ → T-02 ✅ → T-36 ✅ → T-07 → T-08 → T-16 → T-20 → T-28 → T-31`.
Mọi task ngoài đường này đều có thể trượt vài ngày mà không ảnh hưởng ngày lên sóng.

---

## Đối chiếu finding → task

Không còn bảng chép tay ở đây (bỏ 2026-08-11, `T-49`, [F-39](finding.md#f-39)): mọi dòng của nó
đều suy ra được từ bảng task phía trên. **Chức năng thật** của nó — dò finding bị bỏ rơi, tức
finding không task nào đóng — nay là một lệnh, chạy từ gốc repo:

```bash
for f in $(grep '^| \[F-' finding.md | grep -v '✅ ĐÓNG' | grep -o 'F-[0-9]*' | sort -u); do
  grep -q "finding.md#$(echo $f | tr 'A-Z' 'a-z'))" task.md || echo "BỎ RƠI: $f"
done
```

Ra **rỗng** = mọi finding đang mở đều có task đóng nó. Ra tên finding = lỗi của **file này**
(§7), không phải của [finding.md](finding.md) — thêm dòng task cho nó ngay.
Chiều ngược lại (một task đóng finding nào) đọc thẳng ở cột *Đầu ra kiểm chứng được*.

## Quy tắc dùng file này

1. **Một task đang làm tại một thời điểm.** Xong thì đánh dấu, mở task kế.
2. **Task chỉ được coi là xong khi qua [định nghĩa XONG](quality/05-checklist.md#a-định-nghĩa-xong--cho-mỗi-tính-năng)** — `make check` xanh, có test happy path + test lỗi, lỗi hiện tiếng Việt.
3. **Phát hiện vấn đề mới giữa chừng → thêm dòng vào [finding.md](finding.md)** với ID kế tiếp,
   rồi trỏ mã đó vào cột "Finding phải đóng" của task bị chặn. **Không mở sổ finding thứ hai
   trong file này** — đó chính là lỗi vừa dọn xong.
4. **Đóng finding thì sửa trong [finding.md](finding.md)**: đổi sang ✅ ĐÓNG, ghi ngày + commit +
   cách kiểm chứng. Không xoá dòng. Tài liệu ghi "đã sửa" mà code chưa sửa thì là ⚠️ **MỞ LẠI**.
5. Sau mỗi giai đoạn, cập nhật lại [status/](status/README.md) — status là ảnh chụp thực tế,
   task.md là hàng đợi. Hai file lệch nhau là dấu hiệu có việc làm mà không ghi lại.

> **Ba thứ không bao giờ thoả hiệp**, kể cả khi gấp ([quality/05 §G](quality/05-checklist.md#g-ba-thứ-không-bao-giờ-được-thoả-hiệp)):
> BE luôn tính lại giá từ DB · backup phải restore được · không deploy trong giờ bán 6h–11h.
