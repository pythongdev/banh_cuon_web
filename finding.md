# Finding — tổng hợp toàn bộ phát hiện qua các session

> Cập nhật **2026-08-19**. Gom mọi phát hiện từ 5 session làm việc trên repo này về **một chỗ có ID cố định**,
> để [task.md](task.md) và các tài liệu khác trỏ tới bằng mã (`F-01`, `F-12`…) thay vì mô tả lại.
>
> Nguồn: [project_preparation/](project_preparation/00-scope.md) · [quality/](quality/README.md) · [status/](status/README.md) · và một lượt đối chiếu **tài liệu ↔ code thật** chạy hôm nay.

## Quy ước

**Cái gì được vào sổ này.** Phép thử *finding hay task* ở [CLAUDE.md §7](CLAUDE.md) — sổ này chỉ nhận thứ
**đang sai ngay bây giờ**; *"chưa có X"* là việc chưa tới lượt, nhà của nó là [task.md](task.md) + [step.md](step.md).
Số dòng hiện đang sai nhà đếm bằng lệnh ghim ở [mục F-65](#f-65); phân loại chúng là `T-90`, dời đi là `T-91`.
**Một dòng chỉ được gỡ khỏi bảng khi đã có mã task nhận nó** — gỡ trước là mất việc, không phải dọn sổ.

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

| ID | Mức | Finding | Lane | Trạng thái | Chặn việc gì | Context |
|---|---|---|---|---|---|---|
| [F-01](#f-01) | 🔴 | `open_key` vẫn chỉ tính `status='open'` trong migration thật | DB | ✅ ĐÓNG | — | — |
| [F-22](#f-22) | 🔴 | Repo có `.git` nhưng **0 commit** | DEVOPS | ✅ ĐÓNG | — | — |
| [F-27](#f-27) | 🔴 | Chưa có backup, chưa từng restore thử | DEVOPS | 🔓 MỞ | Chạy thật ở quán | **Nạp:** [quality/04](quality/04-devops.md) · [step.md Bước 6](step.md) · **Đã chốt:** 3 việc bắt buộc khi có backup, liệt kê ở [mục F-27](#f-27) · **Đóng đúng:** restore **thật** vào DB tạm rồi đối chiếu số đơn + doanh thu với sổ giấy; dump `gzip -t` xanh, size > 10KB, **nằm ngoài VPS** · **Bẫy:** viết xong script mà chưa restore lần nào = chưa đóng |
| [F-02](#f-02) | 🟠 | `session.total` là cache, chưa có `RecalcSession` | BE | 🔓 MỞ | `service/order.go`, checkout | **Nạp:** [quality/00 §1 bất biến I2](quality/00-system-design.md) · [F-16](#f-16) · **Đã chốt:** 3 lớp phải làm **cả ba**, mô tả ở [mục F-02](#f-02) · **Đóng đúng:** đúng **một** hàm `RecalcSession(ctx, tx, sessionID)` ghi `subtotal/discount/total`, checkout tính lại từ đầu không tin cache, query đối chiếu I2 ra **0 phiên lệch** sau test huỷ/sửa món |
| [F-03](#f-03) | 🟠 | Bàn `free` ⟺ phiên chưa đóng — hai nguồn sự thật (I8) | NON-CODE+BE ⚠️ | 🔓 MỞ | Luồng dọn bàn | **Nạp:** [quality/00 §1 bất biến I8](quality/00-system-design.md) · [000002_tables_staff.up.sql](code/be/migrations/000002_tables_staff.up.sql) · **Đã chốt:** hai hướng đã liệt kê ở [mục F-03](#f-03), việc còn lại là **chọn một** · **Đóng đúng:** hướng đã chọn ghi vào [design/data_base/01-thiet-ke.md](design/data_base/01-thiet-ke.md), code theo đúng nó, query đối chiếu I8 ra **0 bàn lệch** |
| [F-05](#f-05) | 🟠 | 3 việc trong scope chưa có thiết kế | NON-CODE | 🔓 MỞ | Luồng ship, quầy sửa/huỷ món | **Nạp:** [00-scope.md](project_preparation/00-scope.md) · bảng 3 dòng ở [mục F-05](#f-05) · **Đã chốt:** cả 3 việc đã có đề xuất sẵn — không phải nghĩ lại từ đầu · **Đóng đúng:** 2 việc đầu (đóng gói, sửa/huỷ món) thành mục thật trong [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md) đủ chi tiết để code thẳng; việc gộp/tách phiếu ghi rõ **hoãn sang v2** |
| [F-06](#f-06) | 🟠 | `order_tasks.status` có `waiting` chưa ai định nghĩa | NON-CODE+DB ⚠️ | 🔓 MỞ *(đã có đề xuất chốt)* | Nổ combo thành việc bếp | **Nạp:** [README quy tắc #5](README.md#quy-tắc-không-được-phá) · [000003_orders.up.sql:67](code/be/migrations/000003_orders.up.sql#L67) · **Đã chốt:** bảng `channel → task sinh ở đâu` + 2 hệ quả nằm sẵn ở [mục F-06](#f-06) · **Đóng đúng:** bảng đó thành **comment của `ENUM` trong migration**, kèm màn trạm query `IN ('todo','doing')` và đồng hồ chờ đếm từ lúc lên `todo` · **Bẫy:** chốt xong chỉ ghi vào tài liệu thì người viết code không thấy |
| [F-07](#f-07) | 🟠 | `orders.status` 8 giá trị, không có bảng chuyển trạng thái | BE | 🔓 MỞ | `service/order.go` | **Nạp:** [000003_orders.up.sql](code/be/migrations/000003_orders.up.sql) (8 giá trị `ENUM`) · [status/02](status/02-backend.md) · **Đóng đúng:** map `from → []to` ở tầng service + test chứng minh bước nhảy sai bị **chặn** (`pending → completed` phải lỗi) · **Bẫy:** `order_status_history` chỉ ghi lịch sử, không chặn — ghi log rồi cho qua là chưa đóng |
| [F-08](#f-08) | 🟠 | Ràng buộc ẩn: BE **chỉ chạy 1 instance** vì SSE in-memory | DEVOPS | 🔓 MỞ | Compose prod | **Nạp:** [step.md Bước 6](step.md) · code SSE ở [code/be/internal/handler](code/be/internal/handler) · **Đã chốt:** muốn scale ngang phải có Redis pub/sub trước — không thương lượng lại ở đây · **Đóng đúng:** `docker-compose.prod.yml` có comment cảnh báo **ngay cạnh service `be`**, cấm `replicas > 1` · **Bẫy:** ghi trong tài liệu là chưa đóng, người thêm `replicas` không đọc tài liệu |
| [F-12](#f-12) | 🟠 | `seed.sql` thiếu `staff` và `tables` (không có `qr_token`) | DB | 🔓 MỞ | Auth, toàn bộ luồng QR | **Nạp:** [code/be/migrations/seed.sql](code/be/migrations/seed.sql) · [000002_tables_staff.up.sql](code/be/migrations/000002_tables_staff.up.sql) · **Đóng đúng:** `make test-int` trên DB vừa seed đếm ra ≥ 1 `staff` có PIN hash + 11 `tables`, **mỗi bàn một `qr_token`** · **Bẫy:** test của [F-01](#f-01) đang phải tự tạo bàn tạm vì thiếu seed — đóng đúng thì gỡ được đoạn đó |
| [F-16](#f-16) | 🟠 | Chưa có tầng `internal/service/` | BE | 🔓 MỞ | Đặt đơn (mảnh khoá) | **Nạp:** [code/be/AGENTS.md](code/be/AGENTS.md) · [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md) · [design/backend/02-luat](design/backend/02-luat.md) · **Đã chốt:** chuỗi 5 việc trong **một** transaction, viết sẵn ở [mục F-16](#f-16) · **Đóng đúng:** `make check` xanh + test đi trọn transaction đó (product → `CalcItemPrice` → `orders`/`order_items`/`order_item_options` → nổ `order_tasks` → `order_status_history`), lỗi giữa chừng rollback sạch · **Bẫy:** nhét logic vào handler ⇒ QR/POS/bếp mỗi nơi chép lại một bản |
| [F-17](#f-17) | 🟠 | Cột snapshot đã có, **code ghi chưa có** | BE | 🔓 MỞ | Đúng đắn báo cáo doanh thu | **Nạp:** [README quy tắc #2](README.md#quy-tắc-không-được-phá) · [000003_orders.up.sql](code/be/migrations/000003_orders.up.sql) · **Đóng đúng:** test đặt đơn → đổi `base_price` sản phẩm → đọc lại đơn cũ, `product_name`/`unit_price`/`line_total` **không đổi**. Đóng cùng [F-16](#f-16) |
| [F-18](#f-18) | 🟠 | Chưa có test đồng thời chứng minh `open_key` chặn thật | BE | 🔓 MỞ | Nghiệm thu F-01 | **Nạp:** [session_openkey_integration_test.go](code/be/internal/store/session_openkey_integration_test.go) — phần tuần tự đã xong · 4 luồng đồng thời ở [mục F-18](#f-18) · **Đóng đúng:** 10 goroutine cùng `OpenSession(tableID)` chạy `-race` → **đúng 1 thành công, 9 nhận lại phiên đang mở**, DB chỉ 1 phiên · **Bẫy:** khai 4 luồng thì đóng 4, hoặc đóng 1 và ghi rõ còn nợ 3 (§7) |
| [F-20](#f-20) | 🟠 | Chưa có `openapi.yaml` | BE | 🔓 MỞ | Sinh type FE | **Nạp:** [code/be/internal/handler](code/be/internal/handler) — các endpoint **đang chạy thật** · [design/frontend/02-luat.md](design/frontend/02-luat.md) · **Đóng đúng:** `code/be/api/openapi.yaml` validate được và FE sinh type từ nó **không sửa tay dòng nào** · **Bẫy:** tả endpoint chưa tồn tại = lời hứa, không phải hợp đồng kiểm chứng được (§8) |
| [F-23](#f-23) | 🟠 | Chưa có `Makefile` — `make check` không tồn tại | DEVOPS | ✅ ĐÓNG | — | — |
| [F-24](#f-24) | 🟠 | Chưa có `.golangci.yml`, chưa lint lần nào | BE | ✅ ĐÓNG | — | — |
| [F-35](#f-35) | 🟠 | Migration + test đóng [F-01](#f-01) **chưa vào git**, chỉ nằm trên working tree | DB+BE ⚠️ | ✅ ĐÓNG | — | — |
| [F-25](#f-25) | 🟠 | Chưa có CI | DEVOPS | 🔓 MỞ | — | **Nạp:** [quality/04 §3](quality/04-devops.md) · [Makefile](Makefile) · **Đã chốt:** CI **gọi lại** `make check` — một chỗ định nghĩa, hai nơi dùng · **Đóng đúng:** workflow gọi đúng `make check` + **1 lần chạy xanh trên remote** · **Bẫy:** chép lệnh sang YAML là đẻ nhà thứ hai (§2.1); **hết bị chặn 2026-08-12** — remote đã mang `main` thật, nhưng `.github/workflows/` vẫn **chưa tồn tại** ⇒ có chỗ chạy ≠ đã chạy, đừng đóng theo [F-22](#f-22); repo đang **public** ⇒ log CI công khai, xem [F-56](#f-56) |
| [F-26](#f-26) | 🟠 | `.down.sql` viết rồi nhưng **chưa từng chạy thử** | DEVOPS | 🔓 MỞ | Rollback migration | **Nạp:** [Makefile](Makefile) · [code/be/migrations/](code/be/migrations/) — 4 cặp up/down · **Đóng đúng:** `up → down -all → up → seed` chạy trọn vòng trên DB sạch, assert **8 món** · **Bẫy:** đây là thao tác của 7h sáng đang cháy, phải xanh ngay lần bấm đầu; seed hiện chỉ có menu ([F-12](#f-12)) nên đừng assert bàn |
| [F-30](#f-30) | 🟠 | Frontend 0% — chưa có thư mục `fe/` | FE | 🔓 MỞ | Toàn bộ trải nghiệm khách | **Nạp:** [design/frontend/04-yeu-cau.md](design/frontend/04-yeu-cau.md) · [design/frontend/02-luat.md](design/frontend/02-luat.md) · [design/frontend/01-thiet-ke.md](design/frontend/01-thiet-ke.md) · **Đã chốt:** thứ tự 4 bước ở [mục F-30](#f-30); nhóm route `(shop)/menu` làm được ngay, 3 nhóm còn lại bị BE chặn · **Đóng đúng:** `npm run build` + `tsc --noEmit` xanh và trang `menu` gọi **API thật** · **Bẫy:** mock BE cho xong là cấm (§8) — type phải sinh từ [F-20](#f-20) |
| [F-36](#f-36) | 🟠 | Bước ĐIỂM LÙI (§3) không thi hành được: §3 đòi sạch toàn repo, §11 cấm dọn hộ lane khác | NON-CODE | ✅ ĐÓNG *(vế nguyên nhân; vế kết quả đo ở `T-60`)* | — | **Nạp:** [CLAUDE.md §3](CLAUDE.md) + [§11](CLAUDE.md) — đúng 2 mục, đừng đọc cả file · **Đã chốt:** mâu thuẫn và 2 cách lách đã dùng đều mô tả sẵn ở [mục F-36](#f-36) · **Đóng đúng:** phạm vi "sạch" bám theo lane đã khai ở §1, sửa **tại chỗ không thêm dòng**, `wc -l < CLAUDE.md` ≤ 175, và 6 commit sau không session nào phải tự chế cách lách |
| [F-42](#f-42) | 🟠 | **Nhiều session cùng ghi một cây làm việc** — ~~không luật nào cấm, không lệnh nào bắt~~ luật + lệnh gác đã có (`T-57`), còn cửa sổ quan sát | NON-CODE | 🔓 MỞ | Mọi session: điểm lùi (§3) và `git add` từng đường dẫn (§11) đều mất tác dụng | **Nạp:** [CLAUDE.md §6](CLAUDE.md) + [§11](CLAUDE.md) — đúng 2 mục · các ca đã đo ở [mục F-42](#f-42) (đếm: `grep -c '^> \*\*Ca thứ' finding.md`) · **Đã chốt:** đây là **nguyên nhân** của `F-35` và của tỉ lệ sổ/code, không phải hệ quả — chẩn đoán ở [project_issue.md](project_preparation/project_issue.md) `P-14` · **Đóng đúng:** ~~một luật thi hành được **và** một lệnh phát hiện vi phạm~~ **xong `T-57` 2026-08-13** (chọn *một cây một session*, bác worktree — lý do + biên nhận ở [mục F-42](#f-42)); còn **1 vế**: 10 commit liên tiếp không ca mới, đếm từ `1260f4d` — vế miễn trừ **xong `T-86` 2026-08-13** (bỏ hẳn cổng chặn `lsof`, xem [mục F-42](#f-42)); vế ca 4 + ca 5-`T-63` tách sang [F-64](#f-64) · **Bẫy:** luật tự giác không đóng được finding này — chính §6/§11 đã cấm sẵn mà các ca vẫn xảy ra |
| [F-39](#f-39) | 🟠 | §4 bắt chép **một** sự thật vào 4–7 nơi, mâu thuẫn §2.1 — sổ ăn 80% mọi thay đổi | NON-CODE | ✅ ĐÓNG | — | — |
| [F-10](#f-10) | 🟡 | Ba phiên bản `open_key` khác nhau ở ba tài liệu | NON-CODE | ✅ ĐÓNG | — | — |
| [F-11](#f-11) | 🟡 | Index đề xuất trong `design/data_base/02-luat.md` lệch index thực tế | NON-CODE | 🔓 MỞ | — | **Nạp:** [02-luat](design/data_base/02-luat.md) · `SHOW INDEX FROM <bảng>` trên DB đang chạy · **Đóng đúng:** mỗi index trong tài liệu khớp migration thật, **hoặc** bị thay bằng lệnh đọc ra index · **Bẫy:** danh sách chép tay hỏng ngay ở migration sau (§10) |
| [F-13](#f-13) | 🟡 | README ghi "26 unit test", thực tế **32 case** | NON-CODE | 🔓 MỞ | — | **Nạp:** [README §Test](README.md#test) · số thật lấy bằng lệnh đếm · **Đóng đúng:** README ghi **lệnh đếm** thay cho con số (§10) · **Bẫy:** sửa 26 → 32 là đóng sai — tuần sau lại lệch và finding phải mở lại |
| [F-14](#f-14) | 🟡 | Cổng fallback compose `3308/8081` lệch `.env`/README `3306/8080` | DEVOPS | ✅ ĐÓNG | — | — |
| [F-15](#f-15) | 🟡 | `FE_HOST_PORT` khai báo nhưng compose không có service `fe` | DEVOPS | 🔓 MỞ | Chạy FE bằng Docker | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) · [.env.example:17](.env.example#L17) · **Đóng đúng:** có service `fe` dùng thật biến đó và `make up` mở được trang, **hoặc** gỡ biến khỏi `.env.example` · **Bẫy:** chặn bởi [F-30](#f-30) — chưa có FE thì chọn vế gỡ biến, đừng viết service rỗng |
| [F-19](#f-19) | 🟡 | `JWT_SECRET`/`QR_SECRET`/`TELEGRAM_*` đọc vào config, chưa code nào dùng | BE | 🔓 MỞ | — | **Nạp:** [code/be/internal/config](code/be/internal/config) · **Đóng đúng:** cả 3 nhóm secret có code dùng thật (auth · sinh token bàn · báo đơn ship), **hoặc** bị gỡ khỏi config · **Bẫy:** "đã có trong env" ≠ "đã chạy" |
| [F-21](#f-21) | 🟡 | Chưa có rate limit và `request_id` trong log | BE | 🔓 MỞ | Chống spam QR, debug sự cố | **Nạp:** [code/be/cmd/server/main.go:120](code/be/cmd/server/main.go#L120) · [design/backend/02-luat](design/backend/02-luat.md) · **Đóng đúng:** một `request_id` truy được qua **nhiều dòng log** của cùng request; test bắn quá hạn mức theo token bàn (vd 6 đơn/5 phút) → **429**; `/staff/login` chặn brute force PIN 4 số |
| [F-28](#f-28) | 🟡 | Log plaintext, chưa xoay vòng | DEVOPS | 🔓 MỞ | Ổ đĩa VPS | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) mục `logging:` · **Đóng đúng:** log có trần dung lượng + số file, đọc ra được từ container đang chạy · **Bẫy:** đi kèm [F-21](#f-21) — xoay vòng mà log không có `request_id` thì vẫn không truy được sự cố |
| [F-29](#f-29) | 🟡 | Build tại chỗ, không tag theo git SHA → không rollback 30s | DEVOPS | 🔓 MỞ | Quy trình deploy | **Nạp:** [quality/04 §6](quality/04-devops.md) · **Đóng đúng:** image mang tag = git SHA và **bấm giờ rollback thật** về SHA trước ≤ 30 giây · **Bẫy:** chỉ cần khi đã có production; cần [F-22](#f-22) trước — không có commit thì không có SHA để tag |
| [F-31](#f-31) | 🟡 | Ràng buộc UI đã chốt là **nghiệp vụ**, dễ bị coi là gu thẩm mỹ | FE | 🔓 MỞ | Trang `menu/[slug]` | **Nạp:** 4 ràng buộc ở [mục F-31](#f-31) · [design/frontend/01-thiet-ke.md](design/frontend/01-thiet-ke.md) · **Đã chốt:** cả 4 là **yêu cầu nghiệp vụ**, không mở lại bằng lý do thẩm mỹ · **Đóng đúng:** cả 4 thành **test tự động** (chọn Chay ⇒ hàng "Lượng nhân" biến mất hẳn; nút to không dropdown; task quá 7 phút đổi đỏ; nút disable khi đang gửi) · **Bẫy:** ghi vào checklist review là chưa đóng |
| [F-33](#f-33) | 🟡 | `AGENTS.md` được khai là "tự nạp" — Claude Code 2.1.131 **không** nạp tên file đó | NON-CODE | 🔓 MỞ | Mọi quyết định dựa trên "luật lane tự vào context" | **Nạp:** [CLAUDE.md §1](CLAUDE.md) · 5 file `AGENTS.md` của các lane · **Đóng đúng:** chứng minh bằng **một session thật** rằng luật lane vào được context, **hoặc** sửa chữ cho khớp hành vi thật (§1 bắt mở tay) · **Bẫy:** đóng bằng "đọc lại thấy ổn" là cấm (§7) — phải có phiên chạy thật |
| [F-34](#f-34) | 🟡 | [design/backend/02-luat §1](design/backend/02-luat.md) chép mẫu `.golangci.yml` **schema v1**, file thật là v2 | NON-CODE | 🔓 MỞ | Ai chép theo thước sẽ được config linter không chạy | **Nạp:** [design/backend/02-luat §1](design/backend/02-luat.md) · [code/be/.golangci.yml](code/be/.golangci.yml) · **Đóng đúng:** `grep -c "linters-settings" design/backend/02-luat.md` = 0 — khối YAML chép tay thay bằng **link tới file thật** + lý do chọn bộ linter · **Bẫy:** cập nhật khối YAML cho đúng v2 là đóng sai, nó sẽ lệch lần nữa (§2.1) |
| [F-37](#f-37) | 🟡 | `make lint` chỉ kiểm golangci-lint **có tồn tại**, không ghim version → hai máy "lint xanh" bằng hai bộ linter khác nhau | DEVOPS | 🔓 MỞ | Ý nghĩa của `make check` | **Nạp:** target `lint` trong [Makefile](Makefile) · [code/be/.golangci.yml](code/be/.golangci.yml) — version cài đã ghi ở đó · **Đóng đúng:** `make lint` in ra version đang dùng và **dừng có báo lỗi** khi lệch version đã ghim |
| [F-38](#f-38) | 🟡 | Nâng `mysql:8.0` → `8.4` là **một chiều**; mới diễn tập trên volume dev, chưa trên dữ liệu thật | DEVOPS | 🔓 MỞ | Ngày nâng MySQL trên VPS | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) · ghi chú ở [mục F-38](#f-38) · **Đóng đúng:** diễn tập nâng trên **bản sao dữ liệu thật**, giữ dump 8.0 làm đường lùi, chạy ngoài giờ bán 6h–11h · **Bẫy:** volume dev rỗng nâng trơn tru không chứng minh được gì; hạ cấp ngược thì không có đường |
| [F-40](#f-40) | 🟡 | Hiện trạng BE ghi cứng phiên bản stack ở dòng header, lệch `code/be/go.mod` chỉ vài giờ sau `T-45` | BE | ✅ ĐÓNG | — | — |
| [F-41](#f-41) | 🟡 | Biên nhận dạng *"grep ra 0 hit danh sách chuỗi cũ"* không chứng minh được đồng bộ — nó là **allowlist**, chỉ phủ những chuỗi đã nghĩ ra | NON-CODE | 🔓 MỞ | Mọi task dọn tài liệu hàng loạt | **Nạp:** biên nhận `T-45` trong [task.md](task.md) · [scripts/status.sh](scripts/status.sh) mục *LỆCH PHIÊN BẢN* · **Đã chốt:** ca cụ thể là [F-40](#f-40) — `T-45` grep `golang:1\.25` (chuỗi image) nên `Go 1.25` (văn xuôi) sống sót, biên nhận vẫn báo **0 hit** · **Đóng đúng:** hai kiểm tra của `make status` (*lời khai* + *lệch phiên bản*) chạy trong `make check` và **đỏ được**: cố ý ghi sai một dòng → `make check` exit ≠ 0 · **Bẫy:** thêm chuỗi mới vào danh sách grep là vá đúng cái đang hỏng — phải đổi sang **derive từ nguồn thật** |
| [F-43](#f-43) | 🟡 | Gói làm việc lane BE trỏ `migrations/AGENTS.md` — file đã dời sang [design/data_base/04-yeu-cau.md](design/data_base/04-yeu-cau.md), link **gãy** | BE | ✅ ĐÓNG | — | — |
| [F-44](#f-44) | 🟡 | Dời 4 file DB xong nhưng `code/be/migrations/` **không còn `AGENTS.md`** — mất cơ chế "vào thư mục nào nạp luật thư mục đó" | NON-CODE | ✅ ĐÓNG | — | — |
| [F-45](#f-45) | 🟡 | [02-luat §2](design/data_base/02-luat.md) đòi `CHECK (quantity > 0)` cho `order_items`/`order_tasks` — migration thật không có, `UNSIGNED` chỉ chặn âm, **không chặn 0** | DB | ✅ ĐÓNG | — | — |
| [F-46](#f-46) | 🟡 | `order_items.product_id` **không có FK** — mâu thuẫn [02-luat §2](design/data_base/02-luat.md) "FK đầy đủ tất cả bảng con", trong khi §7 cùng file đã cấm `DELETE FROM products` | DB | ✅ ĐÓNG | — | — |
| [F-47](#f-47) | 🟡 | `orders.channel` × `fulfillment` không có CHECK chéo — DB nhận tổ hợp vô nghĩa như `(qr_table, delivery)` | DB | ✅ ĐÓNG | — | — |
| [F-48](#f-48) | 🟡 | Luật "Lượng nhân hiện khi nhân **≠ Chay**" chỉ nằm trong [groupApplicable()](code/be/internal/menu/pricing.go#L171) — `depends_on_option_id` chỉ trỏ được option `thit`; FE đọc cột này sẽ **ẩn nhầm** nhóm khi khách chọn `thit_mocnhi` | FE | 🔓 MỞ | Trang `menu/[slug]` ([F-30](#f-30)) | **Nạp:** [pricing.go:166-176](code/be/internal/menu/pricing.go#L166-L176) — comment trên hàm tự khai hạn chế · [F-31](#f-31) · **Đóng đúng:** hợp đồng [F-20](#f-20) mang luật hiển thị (server tính sẵn, hoặc spec ghi thành quy tắc) + test FE chọn Thịt + mộc nhĩ → hàng Lượng nhân **vẫn hiện** · **Bẫy:** không lệnh nào đỏ — BE chỉ từ chối option **thừa**, không ai bắt lỗi option bị FE **giấu**; khách không gọi được "nhiều nhân", thu thiếu 1.000–4.000đ/suất im lặng |
| [F-49](#f-49) | 🟡 | Dòng khai lane (§1) bị bỏ qua **im lặng** — session `T-64` định tuyến đúng nhưng không khai, không lệnh nào đỏ | NON-CODE | 🔓 MỞ | Owner mất chốt chặn định tuyến ở dòng đầu; người chấm mất chỉ báo — [F-44](#f-44) phải đo lại vì đúng vụ này | **Nạp:** mục [F-49](#f-49) · [CLAUDE.md §1](CLAUDE.md) đoạn *"Mở lời bằng một dòng khai báo"* · **Đóng đúng:** cơ chế **đỏ được** khi session thiếu dòng khai (lệnh dò ghim ở mục [F-49](#f-49)), rồi 10 session liền không ca nào thiếu — vế cơ chế chốt cùng `T-57` ([F-42](#f-42)), không phủ được thì tách task riêng · **Bẫy:** viết thêm câu luật nhắc nhở là vô ích — §1 đã bắt sẵn mà session vẫn bỏ qua |
| [F-50](#f-50) | 🟡 | Sau đợt dời BE về `design/backend/` (`T-67`): con trỏ lane khác còn trỏ nhà cũ, `03/04` chưa tạo — **BE xong `T-68`, DB xong `T-69`** | BE+DB ⚠️ | ✅ ĐÓNG 2026-08-12 | `make status` mục *LỜI KHAI* hết cả 6 dòng BE + 1 dòng DB | **Nạp:** [mục F-50](#f-50) — liệt kê từng dòng kèm lệnh đọc lại · **Đã chốt:** 6 dòng ⛔ phần BE đã hết ở `T-68` (2026-08-12); còn đúng [design/data_base/03-hien-trang.md:52](design/data_base/03-hien-trang.md#L52) — lane DB, `T-69` · **Đóng đúng:** `make status` mục *KIỂM TRA LỜI KHAI* hết nốt dòng DB đó · **Bẫy:** sửa hộ từ lane khác là tái diễn đúng ca [F-42](#f-42)/[F-43](#f-43) đã ghi — `T-68` cố ý để lại, xem [F-52](#f-52) |
| [F-51](#f-51) | 🟡 | 3 con trỏ sót lại từ đợt dời `T-61` — trỏ nhà cũ ở `step.md`, cộng một số dòng chết trong `CLAUDE.md` | NON-CODE | 🔓 MỞ | Session đọc `T-38`/`T-21` bị dẫn tới mục đã dời đi | **Nạp:** [mục F-51](#f-51) — 3 dòng kèm bản vá và lệnh đọc lại · **Đã chốt:** bản vá đã viết ở `1da4623` rồi **lùi lại** ở commit sau (owner bắt tách, §7 cấm sửa kèm) — `git show 1da4623 -- task.md CLAUDE.md` lấy nguyên · **Đóng đúng:** 3 lệnh đọc lại ở [mục F-51](#f-51) đều đạt, trong **một** commit của `T-70` · **Bẫy:** `CLAUDE.md:32` bỏ hẳn số, thay số mới là đẻ [F-13](#f-13) lần nữa |
| [F-52](#f-52) | 🟡 | `T-68` dời hiện trạng + yêu cầu BE ⇒ 5 con trỏ ở 4 file NON-CODE còn trỏ nhà cũ (`status/02-backend.md`, `code/be/AGENTS.md`) | NON-CODE | 🔓 MỞ | `make status` mục *LỜI KHAI* còn 5 dòng ⛔ không thuộc lane nào đang mở | **Nạp:** [mục F-52](#f-52) — 5 dòng ⛔ kèm lệnh đọc lại · **Đã chốt:** lane BE **cố ý không sửa hộ** (§2.4), đúng khuôn [F-50](#f-50) mà `T-67` đã đặt · **Đóng đúng:** `make status` mục *KIỂM TRA LỜI KHAI* hết 5 dòng ghi ở [mục F-52](#f-52), trong **một** commit của `T-71` · **Bẫy:** 2 dòng `project_preparation/project_issue.md` **không** thuộc finding này — gãy từ `c61765e`, tài liệu nguồn giữ nguyên trạng |
| [F-53](#f-53) | 🟡 | Kiểm tra *LỆCH PHIÊN BẢN* không phân biệt **lời khai** với **bằng chứng trích dẫn** ⇒ không bao giờ ra `✅` khi finding còn ghi chuỗi phiên bản cũ | DEVOPS | 🔓 MỞ | `T-59` đã bỏ số khỏi tài liệu mà mục đó vẫn ⛔ — biên nhận của [F-40](#f-40) không đạt được bằng việc sửa tài liệu | **Nạp:** [mục F-53](#f-53) · [scripts/status.sh:132-140](scripts/status.sh#L132-L140) — đúng 1 khối · **Đã chốt:** `grep -rnoE 'Go 1\.[0-9]+' --include='*.md'` quét cả `finding.md`, nơi **bắt buộc** phải trích chuỗi sai để ghi lịch sử · **Đóng đúng:** bỏ hẳn số version khỏi `design/backend/03-hien-trang.md` mà mục *LỆCH PHIÊN BẢN* ra `✅`, và cố ý ghi sai 1 dòng tài liệu thật → vẫn ⛔ (đỏ được) · **Bẫy:** loại trừ trọn `finding.md` là mở cửa cho lời khai sai nấp trong đó — loại theo **khối trích dẫn**, không theo tên file |
| [F-55](#f-55) | 🟡 | `git remote -v` đã có `origin` và branch đã là `main`, 4 chỗ tài liệu vẫn khai **"chưa có remote"** — trong đó có [CLAUDE.md §11](CLAUDE.md) | DEVOPS | 🔓 MỞ | Không chặn code; chặn việc đọc đúng hiện trạng điểm lùi (§11 đang khai sai) | **Nạp:** [mục F-55](#f-55) — 4 dòng kèm lệnh đọc lại · **Đã chốt:** ~~remote rỗng~~ — **2026-08-12 đã push thật**, `git ls-remote --heads origin` ra `main` ⇒ vế *"đẩy lên remote"* của [F-22](#f-22) **đóng nốt**, nay 4 dòng kia sai theo chiều ngược lại · **Còn 3/4 dòng:** [mục F-22](#f-22) đã sửa; chưa sửa `CLAUDE.md:151`, `status/04-devops.md:20`, `task.md:62` — mỗi dòng thuộc lane khác, không sửa kèm (§2.4, §7) · **Đóng đúng:** `grep -rn 'chưa có remote' --include='*.md' .` chỉ còn hit trong mục F-42/F-55/F-56 kể lại lịch sử · **Bẫy:** đừng coi việc sửa chữ là xong — chữ chỉ đúng vì `git ls-remote` đã đo, không phải ngược lại |
| [F-56](#f-56) | 🟠 | Remote đã push nhưng là repo **public**, trong khi `T-06` chốt *"remote **riêng tư**"* — chưa ai quyết đổi, chỉ là chưa ai đo | DEVOPS | 🔓 MỞ | Không chặn code; mã nguồn + log CI tương lai công khai, và `.env.example` là bản đồ biến môi trường thật | **Nạp:** [mục F-56](#f-56) · [task.md:68](task.md#L68) `T-06` · **Đã đo:** `gh api repos/pythongdev/banh_cuon_web --jq .private` → `false`; `git ls-files` chỉ track `.env.example`, `.env` đã trong `.gitignore` ⇒ **chưa lộ secret**, nên 🟠 không 🔴 · **Đóng đúng:** owner chọn một trong hai — đổi repo sang private, **hoặc** sửa `T-06` bỏ chữ *"riêng tư"* — rồi lệnh đo và chữ khai cùng một kết quả · **Bẫy:** đổi sang private là việc **owner** (§11), agent không tự chạy; và đừng sửa chữ cho khớp mà không hỏi — đó là chọn hộ owner |
| [F-54](#f-54) | 🟡 | Gói làm việc lane BE nói `lint` **chưa** nằm trong `make check`, [Makefile:29](Makefile#L29) là `check: build vet lint test` — doc ≠ code | BE | 🔓 MỞ | Session BE tin lời khai, bỏ qua lint hoặc đi gắn lại thứ đã có | **Nạp:** [design/backend/04-yeu-cau.md](design/backend/04-yeu-cau.md) mục *Biên nhận của lane này* — 2 dòng (khối `bash` + câu dưới) · [Makefile:29](Makefile#L29) · **Đã chốt:** `T-03` đã bật lint và [F-24](#f-24) đã ✅ ĐÓNG — chữ ở đây là tàn dư, code thắng (§2.2) · **Đóng đúng:** `make -n check` và khối `bash` trong file khai **cùng một chuỗi bước**, chứng minh bằng 2 output dán cạnh nhau · **Bẫy:** `T-68` thấy nhưng không sửa kèm (§7) — đừng gộp tiếp vào commit dời nhà |
| [F-57](#f-57) | 🟡 | `T-74` dời thiết kế + luật FE về `design/frontend/` ⇒ 3 con trỏ ở 2 lane khác còn trỏ nhà cũ `quality/03-frontend.md` / `step.md` Bước 4 | FE+BE ⚠️ | ✅ **ĐÓNG 2026-08-13** (`T-77`) | Session FE đọc gói của mình bị dẫn tới file không tồn tại | **Nạp:** [mục F-57](#f-57) — từng dòng kèm lệnh đọc lại · **Đã chốt:** NON-CODE **cố ý không sửa hộ** (§2.4), đúng khuôn [F-50](#f-50)/[F-52](#f-52); 5 dòng *sử liệu* (`project_issue.md`, mục [F-42](#f-42)) **không** thuộc finding này · **Phần FE ✅ 2026-08-12** (`T-75`+`T-76` gộp một commit): `grep -c 'step\.md §4' design/frontend/03-hien-trang.md` → `0`, `make status \| grep -c 'quality/03-frontend.md'` xuống `3`→`1` · **Phần BE ✅ 2026-08-13** (`T-77`): `make status 2>&1 \| grep -c 'design/backend/.*quality/03-frontend'` **`1`→`0`** và `grep -c '03-frontend' design/backend/02-luat.md` **`1`→`0`**; lệnh gốc `make status \| grep -c 'quality/03-frontend.md'` nay **`0`**, `make check` **EXIT=0** · **Bẫy:** 3 dòng `status/03-frontend.md` trỏ `step.md §4.x` **không đỏ** (file còn sống, ruột đã đi) — đóng theo `make status` là bỏ sót chúng |
| [F-58](#f-58) | 🟡 | `design/frontend/` mới có `01`+`02`; `03-hien-trang.md` và `04-yeu-cau.md` chưa tạo, 4 link đặt trước đang gãy | FE | ✅ ĐÓNG 2026-08-12 | `make status 2>&1 \| grep -c 'design/frontend/.*KHÔNG TỒN TẠI'` → `4` trước, **`0`** sau (`T-76`) | **Nạp:** [mục F-58](#f-58) · khuôn `T-68` (`857561b`) đã làm y hệt cho BE · **Đã chốt:** `T-74` **cố ý không tạo file rỗng giữ chỗ** — file rỗng là điều hướng, §2.3 cấm; link đặt trước theo khuôn `design/data_base/` · **Đã đóng:** `git mv` hai file vào nhà mới, 4 dòng ⛔ hết sạch · **Đẻ ra:** [F-59](#f-59) (biên nhận lane FE không chạy được) và [F-60](#f-60) (7 con trỏ lane khác gãy theo) — đúng cơ chế [F-52](#f-52)/[F-57](#f-57) |
| [F-59](#f-59) | 🟠 | [CLAUDE.md §1](CLAUDE.md) cấp cho lane FE biên nhận `npm run build` + `tsc --noEmit`, nhưng **không lệnh nào chạy được** — `fe/` rỗng, không `package.json`/`tsconfig.json`/`node_modules` | FE | 🔓 MỞ | **Mọi task lane FE** từ nay tới `T-23` không có biên nhận thật ⇒ §4 không đánh ✅ được, hoặc đánh ✅ bằng lời khai | **Nạp:** [mục F-59](#f-59) · [design/frontend/04-yeu-cau.md](design/frontend/04-yeu-cau.md) mục *Biên nhận của lane này* · **Đã chốt:** tạm **vay biên nhận lane NON-CODE** = lệnh đọc lại (§8), và **phải ghi rõ là vay** ở dòng task · **Đóng đúng:** `T-23` dựng `fe/` + gắn `make test-fe`, rồi `make test-fe` **chạy thật và xanh**, dán output · **Bẫy:** vay mà không khai là khai sai biên nhận — đúng loại lệch [F-40](#f-40)/[F-53](#f-53) đã dạy; và đừng "đóng" bằng cách sửa §1 cho khớp, chữ phải chạy theo phép đo ([F-55](#f-55)) |
| [F-60](#f-60) | 🟡 | `T-76` dời `status/03-frontend.md` + `fe/AGENTS.md` đi ⇒ **5 dòng ⛔ ở 4 file NON-CODE** + 1 dòng sống trong `finding.md` còn trỏ nhà cũ | NON-CODE | ✅ **ĐÓNG 2026-08-13** (`T-78`) | Session đọc `CLAUDE.md §1` được dẫn tới `fe/AGENTS.md` — file không còn; lối vào lane FE mất | **Nạp:** [mục F-60](#f-60) — từng dòng kèm 2 lệnh đọc lại · **Đã chốt:** lane FE **cố ý không sửa hộ** (§2.4), đúng khuôn [F-50](#f-50)/[F-52](#f-52)/[F-57](#f-57) — lần thứ tư · **Đóng đúng:** 2 lệnh ở mục dưới cùng ra `0`, trong **một** commit của `T-78` · **Bẫy:** dòng `finding.md` trong mục [F-58](#f-58) là **sử liệu**, không thuộc finding này ⇒ `make status` vẫn còn ⛔ `finding.md` sau khi đóng; đếm cả nó là rơi đúng bẫy [F-53](#f-53) |
| [F-61](#f-61) | 🟡 | Dòng task **không khai file sẽ chạm** ⇒ §9 (≤ 3 file) chỉ kiểm được **sau** khi làm, ở bước TỰ RÀ; 6 dòng đang mở khai 2 lane mà chưa chẻ | NON-CODE | 🔓 MỞ | Không chặn task nào — làm §9 mất răng ở tầng bảng | **Nạp:** [quality/prompt_guiline.md](quality/prompt_guiline.md) · số đo 2026-08-13 ở [mục F-61](#f-61) · **Đã chốt:** vế *"task này chạm file nào"* **chưa có nhà nào** ⇒ thêm nhãn `Chạm:` không phải chép (§2.1); nhãn `Khuôn:` chỉ chuẩn hoá cái 4 dòng đã tự dùng · **Đóng đúng:** `T-80` khai 2 nhãn, lệnh đếm `·` trong `Chạm:` > 3 ra **rỗng**, **và** `git diff --stat` của một session làm sau đó là **tập con** của mẩu `Chạm:` đã khai — khai xong mà không đối chiếu là chưa đóng · **Bẫy:** backfill 48 dòng đang mở làm nhiễu phép đo `T-52` ([F-39](#f-39)) |
| [F-62](#f-62) | 🟡 | [design/backend/02-luat.md:4](design/backend/02-luat.md#L4) khai *"03 và 04 chưa tạo (lane BE), link đặt trước"* — **sai từ `T-68`**: cả hai file đã tồn tại, link không còn là đặt trước | BE | 🔓 MỞ | Lời khai sai **không đỏ** ở `make status` (link trỏ đúng file có thật) — session BE đọc header tin là chưa có hiện trạng/yêu cầu, bỏ qua đúng 2 file gói nạp của lane mình (§1) | **Nạp:** [mục F-61](#f-61) — 1 dòng, 1 lệnh · **Đã chốt:** `T-77` phát hiện khi sửa cùng file nhưng **cố ý không sửa kèm** (§7 — sửa kèm là cách diff nuốt việc ngoài kế hoạch); nhà mới đã có từ `T-68` (`857561b`) · **Đóng đúng:** bỏ mệnh đề *"— 03 và 04 chưa tạo (lane BE), link đặt trước"*, `grep -c 'chưa tạo (lane BE)' design/backend/02-luat.md` → **`0`**, kèm `make check` EXIT=0 và đổi ngày *Cập nhật* cùng commit (§10) · **Bẫy:** đây là **lời khai sai**, không phải con trỏ gãy — `make status` không bao giờ bắt được, đừng lấy nó làm biên nhận |
| [F-64](#f-64) | 🟡 | **Hai session cùng lane đụng nhau khi cả hai còn chưa commit** — hai phép đo ở [CLAUDE.md §11](CLAUDE.md) (HEAD đổi · `status` mọc dòng lạ) chỉ thấy va chạm **đã ghi vào cây**; ca 4 và ca 5-`T-63` của [F-42](#f-42) hỏng ở *nội dung file* lúc chưa ai commit ⇒ lọt cả hai | NON-CODE | 🔓 MỞ | Cấp trùng mã task, hoặc hai session làm cùng một mã — chỉ lộ ra **sau khi** commit đã đôi | **Nạp:** ca 4 + ca 5-`T-63` ở [mục F-42](#f-42) · [CLAUDE.md §11](CLAUDE.md) 2 phép đo + §3 ô ĐỊNH VỊ · **Đã chốt:** tách khỏi `F-42` lúc `T-86` đóng vế lối thoát — `F-42` giữ vế cửa sổ 10 commit, vế này sang đây (§7: khai 5 vế thì đóng 5 vế) · **Đóng đúng:** một lệnh chạy thật bắt được ca trùng **trước** khi session sửa file — mầm sẵn có: `grep -o '^\| ~*\**T-[0-9]*' task.md \| grep -o 'T-[0-9]*' \| sort \| uniq -d` · **Bẫy:** đây là bước ĐỊNH VỊ không nguyên tử, không phải chuyện cây làm việc — chia cây hay `git worktree` đều không chặn |
| [F-63](#f-63) | 🟡 | Cột *Finding phải đóng* của [task.md](task.md) mang **hai nghĩa ngược nhau**: mục *Cách đọc* định nghĩa là **điều kiện trước khi mở task**, nhưng 8 dòng đang mở điền chính finding mà task đó **sẽ đóng** ⇒ đọc đúng luật thì 8 task ấy không bao giờ được mở | NON-CODE | 🔓 MỞ | Không chặn ai (vì không ai đọc đúng luật) — nhưng cột này vô dụng khi dò thứ tự ưu tiên | **Nạp:** [task.md](task.md) mục *Cách đọc cột Finding* · lệnh dò + danh sách 8 dòng ở [mục F-63](#f-63) · **Đã chốt:** nghĩa đúng là **điều kiện**; vế *"task này đóng finding nào"* đã có nhà ở cột *Đầu ra* (§2.1) · **Đóng đúng:** lệnh dò ra **rỗng** (trừ `T-21` đã ghi là dương tính giả) **và** mục *Cách đọc* nói rõ điền gì khi task vừa bị chặn vừa đóng finding khác · **Bẫy:** đừng sửa định nghĩa cho khớp 8 dòng — thế là bỏ mất cổng chặn duy nhất của bảng |
| [F-09](#f-09) | 🟢 | Múi giờ đã đúng — giữ test case `23:30 UTC` | BE | 🔓 MỞ | — | **Nạp:** test giờ mở cửa hiện có trong [code/be/internal](code/be/internal) · **Đây là finding canh gác**, không phải việc phải làm · **Đóng đúng:** chỉ khi ràng buộc hết ý nghĩa (vd bỏ MySQL khỏi Docker) · **Bẫy:** ai xoá case `23:30 UTC` (= 06:30 VN hôm sau) → quán **MỞ** thì mở lại finding, đừng sửa test cho vừa code |
| [F-32](#f-32) | 🟢 | 5 mẩu dữ liệu thật còn thiếu (STK, ảnh món, logo, địa chỉ, domain) | owner | 🔓 MỞ | Trang thanh toán VietQR | **Nạp:** — **không lane nào tự đóng được**, phải chờ owner cấp 5 mẩu · **Đóng đúng:** đã nhập qua Admin › Cài đặt và trang thanh toán sinh QR **quét được bằng app ngân hàng thật** · **Bẫy:** chỉ STK chặn thật; 4 mẩu còn lại không chặn code, đừng lấy chúng làm cớ dừng việc |
| [F-04](#f-04) | 🟡 | Sơ đồ ER vẽ thiếu đường `payments → orders` | NON-CODE | ✅ ĐÓNG | — | — |
| [F-65](#f-65) | 🟡 | Sổ này gánh **hai việc**: ~23/64 dòng là *"chưa có X"* — nợ xây dựng, không phải lỗi ⇒ không bao giờ đóng được, kéo cột MỞ lên 43 và làm sổ mất khả năng báo động | NON-CODE | 🔓 MỞ *(vế định nghĩa ✅ 2026-08-14, `T-89`)* | Đọc đúng mức khẩn của sổ | **Nạp:** [quality/06-lich-su-du-an.md §3.1](quality/06-lich-su-du-an.md) (phân loại + lệnh đếm) · [CLAUDE.md §7](CLAUDE.md) (phép thử) · **Đóng đúng:** mỗi dòng `nợ` đã có dòng task tương ứng và bị gỡ khỏi bảng này, lệnh đếm ở [mục F-65](#f-65) giảm về ≤ 5 · **Bẫy:** đừng xoá dòng khi chưa có task nhận — làm thế là mất việc, không phải dọn sổ |
| [F-68](#f-68) | 🟠 | **Suất trứng = 1 trứng + 4 bánh, suất giò = 1 giò + 4 bánh** (owner chốt 2026-08-14, [00-scope §4.4](project_preparation/00-scope.md)) — nhưng [seed.sql](code/be/migrations/seed.sql) chỉ khai `product_components` cho **combo** ⇒ gọi 1 suất trứng, bếp nhận phiếu **thiếu 4 bánh**, và không lệnh nào báo đỏ | DB | 🔓 MỞ (đã đóng vế người) | Nổ việc xuống trạm đúng cho món lẻ; ví dụ nổ combo ở [design/backend/01 §3.5](design/backend/01-thiet-ke.md) **đúng như đang viết** | **Nạp:** [00-scope §4.4](project_preparation/00-scope.md) (bảng thành phần, owner chốt 2026-08-19) · [mục F-68](#f-68) · **Đã chốt:** thành phần bếp **không** đổi giá — bảng giá 4.2 giữ nguyên, chỉ `product_components` + phiếu bếp đổi · **Đóng đúng:** ~~owner trả lời 3 câu~~ (xong `T-BA-02` 2026-08-19), migration mới thêm components cho suất trứng/giò, test nổ việc: 1 suất trứng ⇒ đúng 2 dòng (`trang_banh` trứng + bánh) với **số bánh = 4** · **Bẫy:** đừng tự đoán "4 bánh luôn chay" để code chạy tiếp — đoán sai là bếp làm sai **mỗi đơn**, mà hoá đơn vẫn đúng nên rất lâu mới lộ |
| [F-67](#f-67) | 🟡 | [project_preparation/prompt-fullstack.md](project_preparation/prompt-fullstack.md) **chép** bảng giá, schema, danh sách API và route ra khỏi nhà thật ([00-scope](project_preparation/00-scope.md) · [design/*/01](design/data_base/01-thiet-ke.md)) ⇒ nhà thứ hai, đổi giá ở seed là bản chép sai **im lặng** | NON-CODE | 🔓 MỞ | Không chặn code; chặn việc tin file đó sau lần đổi giá/schema đầu tiên | **Nạp:** [mục F-67](#f-67) (2 lệnh dò) · [CLAUDE.md §2.1](CLAUDE.md) · **Đã chốt:** chép là **cố ý** — file là bản xuất khẩu cho agent **ngoài** repo, không link được về đây; vì thế phải có lệnh dò chứ không phải lời hứa · **Đóng đúng:** một lệnh so bản chép ↔ nhà thật (giá từ [seed.sql](code/be/migrations/seed.sql), số bảng từ `code/be/migrations/*.up.sql`) nằm trong [Makefile](Makefile), chạy EXIT=0 · **Bẫy:** đừng đóng bằng cách xoá file — owner cần nó; và đừng đọc lại bằng mắt ([F-41](#f-41)) |
| [F-66](#f-66) | 🟡 | Trần *mỗi mục ≤ 14 dòng* của [§12](CLAUDE.md) **chưa từng đúng với chính CLAUDE.md** — §1/§2/§3/§4 vượt từ trước `T-89`, và không target nào của [Makefile](Makefile) đo nó | NON-CODE | 🔓 MỞ | Không chặn code; chặn việc tin §12 khi sửa CLAUDE.md | **Nạp:** [CLAUDE.md §12](CLAUDE.md) · [mục F-66](#f-66) (lệnh `awk` + 2 vế) · **Đã chốt:** không nâng trần cho hết đỏ — chọn giữa *(a) trần áp cho văn xuôi, bảng đếm riêng* và *(b) chẻ §1/§2*, ưu tiên (a) · **Đóng đúng:** lệnh gác nằm trong [Makefile](Makefile) chạy EXIT=0, **không** phải một lượt `awk` chạy tay ([F-41](#f-41)) · **Bẫy:** đo bằng tay rồi đóng = tái phát đúng vế thứ hai |
| [F-69](#f-69) | 🟠 | **Sổ finding tách theo lane nhưng lệnh đếm thì không**: [scripts/status.sh:92](scripts/status.sh) chỉ đọc `finding.md`, nên [design/BA/finding_BA.md](design/BA/finding_BA.md) — và mọi sổ lane tách sau này — **vô hình với `make status`**; [Makefile:6](Makefile) còn khai *"sổ finding duy nhất của repo"*, nay đã sai | DEVOPS | 🔓 MỞ | Không chặn code; chặn việc tin con số finding của `make status` | **Nạp:** [mục F-69](#f-69) · [CLAUDE.md §2](CLAUDE.md) (luật mới) · **Đã chốt:** tách sổ là quyết định của owner (2026-08-18, `T-BA-01`); finding này là **giá phải trả đã biết trước**, không phải tai nạn · **Đóng đúng:** `make status` quét cả sổ lane và tổng khớp lệnh đếm tay ở [mục F-69](#f-69); dòng khai ở `Makefile:6` sửa cùng commit · **Bẫy:** `scripts/` + `Makefile` thuộc lane DEVOPS — session BA **không** được sửa hộ (§2.4) |
| [F-70](#f-70) | 🟡 | **4 file của 4 lane trỏ vào đường dẫn code đã chết** sau khi `code/be/internal/` dời sang module-first (2026-08-18, `d03abc1`): [README.md](README.md) dạy `go test ./internal/store/`, [quality/00-system-design.md](quality/00-system-design.md) + [design/data_base/01-thiet-ke.md](design/data_base/01-thiet-ke.md) trỏ `code/be/internal/store/…`, [status/04-devops.md](status/04-devops.md) khai `ok banhcuon/internal/store` và `code/be/internal/config/config.go` | NON-CODE | 🔓 MỞ | Không chặn code; chặn việc **chạy theo lệnh trong README** — nó fail ngay | **Nạp:** [mục F-70](#f-70) (1 lệnh dò) · [design/backend/01 §3.0](design/backend/01-thiet-ke.md) (đường dẫn mới) · **Đã chốt:** lane BE **không** được sửa hộ 4 file kia (§2.4) ⇒ đã chẻ thành `T-95` (DEVOPS, lệnh gác) · `T-96` (NON-CODE) · `T-97` (DB) · `T-98` (DEVOPS) · **Đóng đúng:** lệnh dò ở mục F-70 ra **rỗng** và lệnh `go test` trong README chạy thật · **Bẫy:** sửa 4 link rồi đóng là **bóp nhỏ finding** (§7) — vế thứ 5 là *chưa có lệnh nào bắt được lệch này*, đó là `T-95` |
| [F-71](#f-71) | 🔴 | **`sed` hàng loạt `be/` → `code/be/` chạy đè lên `finding.md`, sửa cả bằng chứng git đã trích dẫn** — Ca 11 của [F-42](#f-42) trích `git show --name-status e6f8303` ra `R100 be/internal/config/config.go`, nay thành `code/be/…`, tức **commit đó chưa bao giờ nói thế**. Sổ finding mất đúng thứ nó tồn tại để giữ: bằng chứng đọc lại được | NON-CODE | 🔓 MỞ | Ghi sổ trung thực | **Nạp:** [mục F-71](#f-71) · **Đóng đúng:** mọi chuỗi trong **khối trích dẫn/bằng chứng** trả về nguyên văn lúc đo, **và** có lệnh gác phân biệt *link sống* với *trích dẫn lịch sử* · **Bẫy:** cấm sed ngược — nó đụng cả link đúng ra phải đổi |
| [F-72](#f-72) | 🔴 | **`qr_token` của 11 bàn sinh bằng `REPLACE(UUID(),'-','')`** ([seed.sql:123](code/be/migrations/seed.sql)) — `UUID()` của MySQL là **v1: thời gian + MAC**, tài liệu MySQL ghi thẳng *"not necessarily unguessable or unpredictable"*. 11 bàn seed trong **một câu lệnh** ⇒ chung 12 ký tự MAC, chỉ khác vài ký tự timestamp ⇒ **có 1 token là suy ra 10 token còn lại** | DB | 🔓 MỞ | Chặn chạy thật: khách đoán token bàn khác để gọi món và xem hoá đơn | **Nạp:** [mục F-72](#f-72) · [nghien-cuu §2.1](design/data_base/nghien-cuu.md) · **Đã chốt:** [01-thiet-ke §2.5](design/data_base/01-thiet-ke.md) **đã** có comment *"qr_token phải RANDOM"* — tức đã biết, nhưng comment không phải ràng buộc · **Đóng đúng:** seed dùng `HEX(RANDOM_BYTES(16))` **và** có đường xoay token khi lộ · **Bẫy:** đổi seed mà không xoay token của 11 bàn đã in QR = chưa đóng |
| [F-73](#f-73) | 🔴 | **`utf8mb4_unicode_ci` cho cả 16 bảng** trong khi MySQL 8.4 manual cảnh báo đích danh: *"`_xxx_unicode_ci` collations have only partial support for the UCA… combining marks are not fully supported. **This affects languages such as Vietnamese**"*. Nó bám UCA **4.0.0 (2003)**; MySQL 8 có `utf8mb4_vi_0900_ai_ci`. Kèm theo: `pin_hash`/`password_hash` đang nằm dưới collation **case-insensitive** | DB | 🔓 MỞ | Chặn: sắp xếp tên món sai tiếng Việt; `UNIQUE` chạy dưới luật so sánh lỏng hơn ta tưởng | **Nạp:** [mục F-73](#f-73) · [nghien-cuu §2.2](design/data_base/nghien-cuu.md) · **Đã chốt:** `utf8mb4` (charset) là **đúng**, không bàn lại — sai nằm ở **collation**, [02-luat §1](design/data_base/02-luat.md) đang gộp hai thứ làm một · **Đóng đúng:** collation chia theo **vai trò cột** (văn bản người đọc / định danh máy đọc / hash), không một collation cho tất cả · **Bẫy:** hoãn tới khi có dữ liệu thật thì `CONVERT TO CHARACTER SET` thành rebuild bảng + rebuild mọi index |
| [F-74](#f-74) | 🟠 | **Ba nơi dạy dùng cột `products.is_active` — cột đó không tồn tại.** [02-luat §7](design/data_base/02-luat.md), [03-hien-trang](design/data_base/03-hien-trang.md), và comment trong [000005](code/be/migrations/000005_order_constraints.up.sql) đều ghi *"món ngừng bán dùng `is_active`"*; `CREATE TABLE products` chỉ có `is_available` | DB | 🔓 MỞ | Chặn: luật chống xoá cứng món đang trỏ vào cột không có | **Nạp:** [mục F-74](#f-74) · [nghien-cuu §2.9 + §4.1](design/data_base/nghien-cuu.md) · **Đã chốt:** *chưa* — đây là finding cần **owner quyết** giữa (a) thêm cột thật, (b) sửa chữ thành `is_available` · **Đóng đúng:** (a) đúng hơn vì "hết món hôm nay" và "ngừng bán" là **hai khái niệm khác nhau**, gộp một cột thì bật lại "hết món" sẽ làm món đã bỏ menu sống lại · **Bẫy:** sửa 3 dòng chữ rồi đóng = bỏ mất vế thiết kế |
| [F-75](#f-75) | 🟠 | **`design/data_base` lệch `code/be/migrations` ở 2 chỗ đọc được bằng lệnh**: (a) [01-thiet-ke:159](design/data_base/01-thiet-ke.md) ghi `pin_code`, migration là `pin_hash`; (b) [03-hien-trang:69](design/data_base/03-hien-trang.md) ghi *"Seed `tables` — chưa có bàn nào, chưa sinh `qr_token`"* trong khi [seed.sql](code/be/migrations/seed.sql) insert **đủ 11 bàn** | DB | 🔓 MỞ | Chặn việc tin `03-hien-trang` khi lập kế hoạch | **Nạp:** [mục F-75](#f-75) · **Đã chốt:** vế *"chưa seed `staff`"* của cùng bảng đó **đúng** (`grep -c 'INSERT INTO staff'` = 0) — chỉ 2 chỗ trên sai · **Đóng đúng:** cả 2 vế, kèm lệnh đọc lại · **Bẫy:** vế (b) **che mất [F-72](#f-72)** — ai đọc tài liệu tưởng token chưa sinh nên chưa cần lo, trong khi seed đang sinh token yếu |
| [F-76](#f-76) | 🟠 | **`TEST_DB_DSN` mẫu thiếu `loc=` ⇒ test đọc `TIMESTAMP` lệch đúng 7 tiếng so với production.** [testdb.go:7](code/be/internal/platform/testdb/testdb.go) ghi `?parseTime=true&charset=utf8mb4`; [.env.example:9](.env.example) có `&loc=Asia%2FHo_Chi_Minh`. `go-sql-driver` mặc định `loc=UTC`, server chạy `--default-time-zone=+07:00` | BE | 🔓 MỞ | Chặn: test đầu tiên kiểm luật giờ bán 6h–11h sẽ đỏ — hoặc **xanh nhầm** | **Nạp:** [mục F-76](#f-76) · [nghien-cuu §4.4](design/data_base/nghien-cuu.md) · **Đã chốt:** `+07:00` cố định ở compose là **đúng** (VN không có DST từ 1975), sai chỉ nằm ở DSN của test · **Đóng đúng:** sửa cả `testdb.go` lẫn `TEST_DB_DSN` mẫu ở [Makefile](Makefile), **và** có 1 test so mốc giờ tuyệt đối · **Bẫy:** chưa cháy vì chưa test nào so giờ — sửa chữ mà không thêm test thì lần sau vẫn không ai bắt được |
| [F-77](#f-77) | 🟠 | **Luật "Lượng nhân chỉ hiện khi nhân ≠ Chay" chỉ được mô tả một nửa trong dữ liệu.** `depends_on_option_id` là **một** FK nên chỉ trỏ được `thit`, không trỏ nổi tập {`thit`,`thit_mocnhi`}; [seed.sql:78-80](code/be/migrations/seed.sql) tự khai cột này là *"gợi ý cho FE"* và đẩy nửa còn lại sang `service/pricing.go` — **đường dẫn đã chết** sau module-first, file thật là [code/be/internal/menu/pricing.go](code/be/internal/menu/pricing.go) | DB | 🔓 MỞ | Chặn: [prompt-fullstack §4.6](project_preparation/prompt-fullstack.md) coi *"Chay + Nhiều nhân phải bị TỪ CHỐI"* là vi phạm phải làm lại | **Nạp:** [mục F-77](#f-77) · [nghien-cuu §2.5](design/data_base/nghien-cuu.md) · **Đã chốt:** vỡ đúng câu mở đầu [02-luat](design/data_base/02-luat.md): *"mọi ràng buộc quan trọng phải nằm ở DB, không chỉ ở Go"* · **Đóng đúng:** bảng `option_group_dependencies` (N:N, ngữ nghĩa ANY) — **hoặc** tối thiểu 1 test đóng đinh **cả hai** vế `(chay,nhieu)` bị từ chối *và* `(thit_mocnhi,nhieu)` được nhận · **Bẫy:** chỉ sửa đường dẫn trong comment rồi đóng = bỏ mất vế mô hình |
| [F-78](#f-78) | 🟡 | **[02-luat §3](design/data_base/02-luat.md) khai sẵn query `information_schema` chặn cột tiền kiểu float và ghi "thêm vào CI" — không target `make` nào gọi nó** (`grep -c information_schema Makefile` = **0**). Luật tiền-là-số-nguyên hiện chỉ được gác bằng thói quen | DB | 🔓 MỞ | Không chặn code; chặn việc tin rằng luật tiền đang được gác | **Nạp:** [mục F-78](#f-78) · **Đã chốt:** hiện **chưa** cột tiền nào sai — finding đo *chỗ hở của lệnh gác*, không đo dữ liệu sai · **Đóng đúng:** query nằm trong một target `make` chạy EXIT≠0 khi có dòng trả về ([F-41](#f-41): chạy tay không tính) · **Bẫy:** cùng họ [F-66](#f-66)/[F-69](#f-69) — luật viết ra mà không lệnh nào đo |

**Hai cột dành cho session mới, đọc một dòng là đủ bắt tay vào việc** — cùng bộ nhãn với
[task.md](task.md) để hai sổ đọc giống nhau:

- **`Lane`** = lane ([CLAUDE.md §1](CLAUDE.md)) đóng được finding này. Đây là **khoá tra**: §1 mới
  giữ gói nạp + biên nhận của lane, file này không chép lại (§2.1). Chỉ nhận `DB` · `BE` · `FE` ·
  `DEVOPS` · `NON-CODE`, cộng `owner` cho thứ không lane nào đóng được vì chờ dữ liệu người thật.
  `A+B ⚠️` = chạm 2 lane ⇒ **chẻ thành 2 task** (§9), lane đứng trước là lane chốt.
  Lọc việc của lane mình: `grep '^| \[F-' finding.md | grep '| BE |' | grep -v '✅'`.
- **`Context`** = đủ để một session **chưa từng đọc repo** mở finding này ra làm, bốn mẩu:
  - **Nạp:** file + đúng mục phải đọc, đường dẫn cụ thể (ngoài gói lane thì §1.3 bắt nói lý do trước khi mở file thứ 4).
  - **Đã chốt:** quyết định **đã có nhà**, chỉ trỏ tới. Quyết lại lần nữa là đẻ nhà thứ hai (§2.1).
  - **Đóng đúng:** bằng chứng chạy được sẽ phải dán ra (§7) — vế mà [task.md](task.md) để ở cột
    *Đầu ra kiểm chứng được*, còn file này không có cột nào giữ.
  - **Bẫy:** cách **đóng sai** đã gặp hoặc chắc chắn sẽ gặp — sửa số cho vừa ([F-13](#f-13)), ghi
    tài liệu thay vì chặn thật ([F-08](#f-08)), mock cho xong ([F-30](#f-30)).

  Cột này chỉ đặt **link**, không chép nội dung: chi tiết vẫn ở mục `### F-xx`. Dòng ✅ ĐÓNG để
  `—`, vì bằng chứng đã nằm ở mục chi tiết rồi.

**Đếm:** `grep -c '^| \[F-' finding.md` cho tổng; `grep '^| \[F-' finding.md | grep -c '✅ ĐÓNG'` cho số đã đóng.
**Bảng này là nhà duy nhất của trạng thái** (§2.1) — mục `### F-xx` chỉ giữ *bằng chứng* (ngày,
commit, lệnh kiểm chứng), không chép lại trạng thái. Dò vi phạm:
`awk '/^### F-/{getline; if (/✅ ĐÓNG|🔓 MỞ|⚠️ MỞ LẠI/) print NR}' finding.md` phải ra **rỗng**.
Còn **2 🔴 mở**: [F-27](#f-27) backup — và [F-02](#f-02) tuy 🟠 nhưng cùng họ "tiền sai" với F-01.

*Lần cập nhật gần nhất (S10, 2026-08-11): session nâng stack (`T-43`/`T-44`/`T-45`) **đóng
[F-35](#f-35)** — bản vá F-01 + toàn bộ file luật lane đã vào git ở commit `c61765e`; mở
[F-37](#f-37) + [F-38](#f-38). [F-36](#f-36) cắn thêm một lần nữa, xem ghi chú cuối mục đó.
Trước đó S9 mở [F-36](#f-36); S8 đóng [F-24](#f-24), mở [F-34](#f-34) + [F-35](#f-35).
Ưu tiên tiếp theo: [F-36](#f-36) (`T-42`, sửa 1 dòng, chặn mọi session) rồi [F-12](#f-12).*

---

## A. Thiết kế & bất biến

### F-01
**🔴 `open_key` vẫn chỉ tính `status='open'` trong migration thật**

*Nguồn: S2 phát hiện · S4 kiểm chứng lại thấy chưa vá ở code · S5 vá ở code và nghiệm thu.*

`table_sessions.status` có 4 giá trị. Cột sinh chỉ nhìn `'open'`, nên ngay khi quầy bấm thu tiền
(`open → billing`), `open_key` thành `NULL`, **ràng buộc UNIQUE nhả ra**, mở được phiên thứ hai trên đúng bàn đó.

Kịch bản thật: 7h30 quầy đang tính tiền bàn 5, khách bàn 5 quét QR gọi thêm một suất → suất đó rơi vào
hoá đơn thứ hai → **thu thiếu tiền**, đúng lỗi mà `open_key` sinh ra để chống.

**Vì sao từng mở lại:** [step.md §2.3](step.md) đã sửa thành `IN ('open','billing')` và
[quality/00-system-design.md §4.1](quality/00-system-design.md) đánh dấu ✅ *đã vá 2026-08-10* —
nhưng file migration thật vẫn là bản cũ:

```sql
-- code/be/migrations/000002_tables_staff.up.sql:38  (bản cũ, có lỗi)
open_key BIGINT UNSIGNED GENERATED ALWAYS AS (IF(status = 'open', table_id, NULL)) STORED,
```

[design/data_base/03-hien-trang.md](design/data_base/03-hien-trang.md) cũng ghi ràng buộc này "chặn mỗi bàn tối đa 1 phiên" —
đúng chữ nhưng bỏ sót đúng lỗ hổng.

**Đã đóng bằng** (2026-08-10):
1. [000004_fix_open_key.up.sql](code/be/migrations/000004_fix_open_key.up.sql) — bỏ `UNIQUE` + cột sinh, tạo lại với
   `IF(status IN ('open','billing'), table_id, NULL)`. Biểu thức cột sinh STORED không sửa tại chỗ được nên phải
   drop rồi add. Có [`.down.sql`](code/be/migrations/000004_fix_open_key.down.sql) quay về bản cũ.
2. Comment cảnh báo "ĐỪNG COPY DÒNG DƯỚI" ngay tại
   [000002:38](code/be/migrations/000002_tables_staff.up.sql#L38) — dòng SQL giữ nguyên vì migration đó đã chạy ở máy khác.
3. Test `TestOpenKeyChanPhienThuHaiKhiBanDangBilling`
   ([code/be/internal/store](code/be/internal/store/session_openkey_integration_test.go)): mở phiên → `billing` →
   mở phiên thứ hai **phải** lỗi 1062, rồi `closed` → mở lại **phải** được. Test tự tạo bàn tạm và dọn sau
   (`seed.sql` chưa có bàn nào — [F-12](#f-12)). Đây là phần tuần tự; phần đồng thời vẫn là [F-18](#f-18).
4. Ba tài liệu về một bản duy nhất → đóng luôn [F-10](#f-10).
5. Quy tắc nghiệp vụ đi kèm (đã chốt ở `step.md`): bàn `billing` thì **khoá gọi thêm món**; muốn gọi tiếp thì quầy đưa phiên về `open`.
   Phần này chưa có code vì chưa có tầng service ([F-16](#f-16)) — nhưng DB đã chặn, nên quên làm ở FE cũng không mất tiền, chỉ là báo lỗi xấu.

**Kiểm chứng** (2026-08-10, MySQL 8.0 trong `banhcuon-mysql-1`):

| Việc | Lệnh | Kết quả |
|---|---|---|
| Migration lên DB dev | `docker compose --env-file .env -f deploy/docker-compose.yml run --rm migrate` | `4/u fix_open_key (78ms)`, `schema_migrations = 4, dirty = 0` |
| Biểu thức thật trong DB | `SHOW CREATE TABLE table_sessions` | `if((status in ('open','billing')), table_id, NULL)` |
| Vòng rollback | up → down → up trên DB nháp | schema đổi đúng hai chiều, dữ liệu còn nguyên |
| Test | `make test-int TEST_DB_DSN=…` | PASS |
| **Chứng minh test bắt được lỗi** | chạy đúng test đó trên DB đã `down` về bản cũ | **FAIL** đúng câu "mở được phiên thứ hai trên bàn đang 'billing'" |

Dòng cuối là thứ đáng giá nhất: test xanh trên schema mới chưa chứng minh gì cả nếu nó cũng xanh trên schema cũ.

> Nếu sau này thêm giá trị mới vào `ENUM status` (ví dụ `on_hold`), hỏi lại: giá trị đó có nghĩa "bàn còn nợ tiền" không? Nếu có, thêm vào `IN (...)`. Đây là chỗ dễ tái phát nhất.
>
> Còn một việc chưa làm, không chặn ai: `ALTER` này rebuild bảng (`ALGORITHM=COPY`). Bảng đang trống nên chạy 78ms;
> khi quán đã chạy thật và bảng có vài chục nghìn phiên thì nó **khoá bảng** — migration kiểu này chạy ngoài giờ bán 6h–11h.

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
**🟡 Sơ đồ ER vẽ thiếu đường `payments → orders`** *(S2 · đóng 2026-08-10)*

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
**🟠 `order_tasks.status` có cả `waiting` lẫn `todo`, chưa ai định nghĩa** *(S3, S5 bổ sung đề xuất chốt)*

[000003_orders.up.sql:67](code/be/migrations/000003_orders.up.sql#L67) cho phép cả hai, nhưng chưa có code nào
nói khi nào dùng `waiting`. Phải **chốt trước khi viết luồng nổ combo** ([F-16](#f-16)), nếu không mỗi
trạm hiểu một kiểu — và đây là loại lệch **không có test nào bắt được**, vì cả hai cách hiểu đều chạy.

**Đề xuất chốt** — suy ra từ quy tắc #5 trong [README](README.md#quy-tắc-không-được-phá)
(*"Đơn từ QR phải được quầy duyệt trước khi xuống bếp"*), là quy tắc duy nhất trong repo cần tới
một trạng thái "đã sinh việc nhưng chưa được làm":

| `orders.channel` | `orders.status` | Task sinh ra ở | Khi nào lên `todo` |
|---|---|---|---|
| `qr_table` | `pending` (chờ quầy duyệt) | **`waiting`** | Quầy bấm duyệt → `PATCH /staff/orders/:id/confirm` chuyển **toàn bộ** task của đơn `waiting → todo` |
| `web` (ship/pickup) | `confirmed` | `todo` ngay | — |
| `staff_pos` (quầy đặt hộ) | `confirmed` | `todo` ngay | — |

Hai hệ quả bắt buộc đi kèm, thiếu một cái là hỏng cả luật:

1. **Màn hình trạm chỉ query `status IN ('todo','doing')`.** Nếu lỡ query `!= 'done'` thì task `waiting`
   hiện lên bếp — tức là đơn QR xuống bếp mà chưa ai duyệt, phá đúng quy tắc #5.
2. **Đồng hồ chờ của trạm đếm từ lúc lên `todo`**, không phải `created_at`. Đếm từ `created_at` thì đơn QR
   nằm chờ duyệt 5 phút sẽ hiện **đỏ ngay khi vừa được duyệt** — màu cảnh báo mất hết ý nghĩa
   (xem quy tắc màu ở [F-31](#f-31)).

Chốt xong thì ghi thẳng vào comment của `ENUM` trong migration, chỗ người viết code nhìn thấy đầu tiên.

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

### F-47

Phát hiện 2026-08-12, session rà soát thiết kế DB đối chiếu `design/data_base/` ↔ [00-scope.md](project_preparation/00-scope.md) ↔ migration thật.

Scope §2 chốt đúng **4 tổ hợp** kênh: `web`+`delivery` · `web`+`pickup` · `qr_table`+`dine_in` ·
`staff_pos`+`dine_in`. Bảng `orders` giữ cả hai cột nhưng không ràng chéo — `chk_order_dinein`
chỉ nhìn `fulfillment`, nên `INSERT` với `(channel='qr_table', fulfillment='delivery')` đi lọt.
Tổ hợp sai làm sai cả định tuyến task bếp (`qr_table` sinh task `waiting` — [F-06](#f-06)) lẫn
báo cáo theo kênh. Theo nguyên tắc mở đầu [02-luat.md §2](design/data_base/02-luat.md), ràng buộc
này phải nằm ở DB. Đóng ở `T-64` cùng [F-45](#f-45), [F-46](#f-46).

**Đóng 2026-08-12 (`T-64`)** — `chk_order_channel_fulfillment` trong
[000005_order_constraints.up.sql](code/be/migrations/000005_order_constraints.up.sql) ràng đúng
4 tổ hợp của [00-scope §2](project_preparation/00-scope.md). Kiểm chứng: INSERT
`(channel='qr_table', fulfillment='delivery')` trả `ERROR 3819 … 'chk_order_channel_fulfillment'
is violated`; `make test-int` xanh trên schema mới.

---

## B. Lệch giữa tài liệu và code

### F-10
**🟡 Ba phiên bản `open_key` khác nhau ở ba tài liệu** *(S4 · đóng 2026-08-10, cùng [F-01](#f-01))*

| Nơi | Bản từng ghi | Bây giờ |
|---|---|---|
| [code/be/migrations/000002:38](code/be/migrations/000002_tables_staff.up.sql#L38) | `BIGINT`, `IF(status = 'open', table_id, NULL)` ← có lỗi [F-01](#f-01) | giữ nguyên SQL (đã chạy ở máy khác) + comment "ĐỪNG COPY", trỏ sang 000004 |
| [step.md §2.3](step.md) | `BIGINT`, `IF(status IN ('open','billing'), …)` ← bản đúng | giữ, thêm ghi chú schema thật nằm ở 000004 |
| [design/data_base/02-luat.md §2](design/data_base/02-luat.md) | `VARCHAR(64)`, `IF(closed_at IS NULL, CONCAT('T', table_id), NULL)` ← bản thứ ba | chép nguyên văn từ 000004, kèm cảnh báo vì sao không được dùng `closed_at IS NULL` |

Nguồn duy nhất bây giờ là [000004_fix_open_key.up.sql](code/be/migrations/000004_fix_open_key.up.sql); ba nơi còn lại đều trỏ về nó.
Điều kiện `closed_at IS NULL` ở bản `quality/01` cũ **cũng sai kiểu khác**: phiên `cancelled` chưa set `closed_at` sẽ tiếp tục khoá bàn.

### F-11
**🟡 Index đề xuất lệch index thực tế** *(S4)*

[design/data_base/02-luat.md §5](design/data_base/02-luat.md) đề xuất `table_sessions(closed_at, table_id)`,
trong khi migration thật tạo `idx_session_table_status (table_id, status)`. Query POS lọc theo `status`,
nên index thực tế mới là index đúng — sửa tài liệu, không sửa code.

### F-12
**🟠 `seed.sql` thiếu `staff` và `tables`** *(S3)*

[step.md §2.5](step.md) có phần seed 11 bàn kèm `qr_token`, nhưng [seed.sql](code/be/migrations/seed.sql) thực tế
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

**Đã đóng bằng** (2026-08-11, S11) — chọn *bỏ hẳn fallback*, không phải sửa số. Fallback im lặng là
thứ sinh ra lỗi này: nó biến "quên `--env-file`" từ lỗi rõ ràng thành một service chạy ở cổng lạ mà
không ai báo gì. Hai dòng `ports` trong [docker-compose.yml](deploy/docker-compose.yml) giờ là
`${MYSQL_HOST_PORT:?…}` / `${BE_HOST_PORT:?…}`.

**Biên nhận đã chạy** — cùng một lệnh, chạy hai lần, đo đúng cái hành vi đã đổi:

| Lệnh | Trước bản vá | Sau bản vá |
|---|---|---|
| `docker compose -f deploy/docker-compose.yml config` *(cố tình thiếu `--env-file`)* | `exit=0`, im lặng ra `published: "3308"` / `"8081"` | `exit=15` + `required variable MYSQL_HOST_PORT is missing a value: thiếu MYSQL_HOST_PORT — chạy kèm --env-file ../.env, hoặc dùng make up` |
| `docker compose --env-file .env -f deploy/docker-compose.yml config` | — | `exit=0`, `published: "3306"` / `"8080"` |
| `make down && make up && make ps && curl -s localhost:8080/healthz && make down` | — | container **dựng lại** từ compose mới, `0.0.0.0:8080->8080`, `0.0.0.0:3306->3306`, healthz `{"status":"ok"}` |

Vế thứ nhất là vế quan trọng: lỗi cũ **không có lệnh nào bắt được** vì nó `exit=0`. Nay `exit=15`.
Cú pháp `${VAR:?thông báo}` của Compose làm lệnh **dừng ngay kèm câu tiếng Việt**, thay vì lên sai cổng.
Cùng nguyên tắc với [config.go:50-58](code/be/internal/config/config.go#L50-L58) — fail fast lúc khởi động,
đã áp dụng cho `JWT_SECRET`/`CORS_ORIGINS` rồi, chỉ là chưa áp dụng cho cổng.

**Đỡ được hẳn khi có [Makefile](Makefile):** target `up`/`down`/`logs`/`ps` đã nhúng sẵn
`--env-file .env`, nên ai dùng `make up` thì không bao giờ gặp lỗi này. Vẫn nên vá compose —
`make` không chặn được người gõ `docker compose` thẳng, và hướng dẫn trong
[README](README.md) đang bảo họ gõ đúng như thế.

### F-15
**🟡 `FE_HOST_PORT` khai báo nhưng compose không có service `fe`** *(S3)*

Biến ở [.env.example](.env.example) chờ sẵn, chưa có gì dùng. Đóng cùng lúc với [F-30](#f-30).

---

### F-33
**🟡 `AGENTS.md` được khai là "tự nạp vào lane" — trình đang dùng không có hành vi đó** *(S7, 2026-08-11)*

**Hai chỗ khai:**

- [project_preparation/AGENTS.md](project_preparation/AGENTS.md) dòng 7: *"`AGENTS.md` ở gốc sẽ **tự nạp**
  vào **mọi** lane"* — câu này đang là **lý do** đặt file lane NON-CODE ở thư mục con thay vì gốc repo.
- [project_preparation/project_issue.md](project_preparation/project_issue.md) dòng 290 (`F59`):
  *"đổi tên `AGENTS.md` → `agent_fe.md` ⇒ ra khỏi autoload của Claude Code · Codex · Cursor"*.

**Đo thật** — Claude Code `2.1.131`, binary
`~/.nvm/versions/node/v24.10.0/lib/node_modules/@anthropic-ai/claude-code/bin/claude.exe`:

| Hỏi gì | Lệnh | Trả lời |
|---|---|---|
| Binary nhắc `CLAUDE.md` bao nhiêu lần | `strings -a <binary> \| grep -c 'CLAUDE\.md'` | **221** |
| Nhắc `AGENTS.md` bao nhiêu lần | `strings -a <binary> \| grep -ic 'agents\.md'` | **4** |
| 4 hit đó ở đâu | `strings -a <binary> \| grep -i 'agents\.md' \| cut -c1-160` | cả 4 nằm trong prompt của `/init` — *"đọc `AGENTS.md` **có sẵn** khi sinh CLAUDE.md"*, không phải logic nạp |
| Có tên file nhớ nào khác không | `grep -o 'CLAUDE\.local\.md'` → có · `grep -io 'memoryFileName\|useAgentsMd\|agentsMd'` | **0 hit** — không có key setting đổi tên file nhớ |

⇒ Claude Code chỉ tự nạp `CLAUDE.md` / `CLAUDE.local.md` theo thư mục. Năm file `AGENTS.md` của repo
vào được context **chỉ vì** bảng §1 [CLAUDE.md](CLAUDE.md) bảo agent mở link, không vì tên file.
Câu khai vẫn **đúng với Codex / Cursor / Copilot** (chuẩn `agents.md`) — nhưng repo chưa có dấu vết nào
đang dùng ba trình đó, nên nó đang được đọc như luật chung.

**Vì sao cắn — sai theo hai hướng ngược nhau:**

1. Tin "tự nạp" ⇒ tưởng luật lane vào context miễn phí ⇒ bỏ bước nạp gói ở §1 ⇒ session chạy **không có
   luật lane** mà không lệnh nào đỏ. Đây là loại lệch [F-10](#f-10) đã dạy một lần.
2. Tin ngược lại ⇒ **từ chối** đổi tên `AGENTS.md` (owner hỏi đúng câu này 2026-08-11) vì sợ mất autoload —
   sợ một thứ không tồn tại. Cái giá thật của việc đổi tên nằm ở chỗ khác: 23 hit phải sửa
   (`grep -rc "AGENTS\.md" --include="*.md" .`) và 5 file thuộc **5 lane khác nhau** ⇒ §2.4 bắt tách 5 task.

**Ghi chú về `F59`:** `project_issue.md` là bản rà **một repo khác** — nó khai `HEAD c6e1b32`, mà
`git cat-file -t c6e1b32` trong repo này trả `fatal: Not a valid object name`; nó cũng trỏ `quality/FE.md`
và `lanes/FE.md`, hai file không tồn tại ở đây. Nên `F59` nói về `fe/AGENTS.md` của repo đó, **không phải**
của repo này. Không sửa `project_issue.md` khi đóng finding này — đó là tài liệu nguồn, giữ nguyên trạng.

**Đóng bằng** ([T-39](task.md)): sửa **đúng một dòng** ở `project_preparation/AGENTS.md:7` — nói rõ autoload
là hành vi của Codex/Cursor chứ không phải Claude Code, và lý do thật khiến file ngồi ở thư mục con là
định tuyến §1. Biên nhận: `grep -n "tự nạp" project_preparation/AGENTS.md` ra đúng 1 hit với chữ mới,
kèm lại bảng đo ở trên.

**Vế "session thật" đã có bằng chứng 2026-08-12 (`T-66`)** — xem mục [F-44](#f-44) phần ĐÓNG:
session cold-start, prompt tự do không nhắc `design/`, vẫn mở lời bằng dòng khai lane §1 gọi tên
đúng gói DB. Luật lane vào context qua **link §1**, đúng như bảng đo trên khẳng định — không qua
autoload tên file. Finding giữ 🔓 MỞ vì vế còn lại chưa xong: câu "tự nạp" ở
`project_preparation/AGENTS.md:7` vẫn nguyên — đóng ở `T-39`.

---

### F-34
**🟡 [design/backend/02-luat §1](design/backend/02-luat.md) (lúc phát hiện là `quality/02 §1`, dời 2026-08-12) chép mẫu `.golangci.yml` theo schema v1, file thật là v2** *(S8, 2026-08-11)*

Thước ghi một khối YAML dùng `linters.enable` + `linters-settings` + `issues.exclude-rules` — đó là
schema **v1**. golangci-lint từ `2.0` bắt buộc `version: "2"` và đổi chỗ: `linters.settings`,
`linters.exclusions.rules`. Chép nguyên khối trong thước vào máy có bản v2 ⇒ lỗi schema, không chạy được.

Thước cũng thiếu hai dòng mà lần chạy đầu chứng minh là bắt buộc: `issues.max-same-issues: 0` +
`max-issues-per-linter: 0`. Không có chúng thì báo cáo bị cắt còn 3 lần mỗi loại và "lint xanh" không
còn nghĩa là "hết cảnh báo" (chi tiết ở [F-24](#f-24)).

Cùng một họ với [F-04](#f-04)/[F-10](#f-10): **sự thật ghi ở hai nơi thì sớm muộn cũng lệch.** Cách chữa
gốc là thước **trỏ** sang `code/be/.golangci.yml` chứ đừng chép lại nội dung nó (§2.1).

**Đóng bằng** (`T-40`, lane NON-CODE): thay khối YAML trong design/backend/02-luat.md §1 bằng link tới
[code/be/.golangci.yml](code/be/.golangci.yml) + một câu giải thích *vì sao* chọn bộ linter đó. Biên nhận:
`grep -c "linters-settings" design/backend/02-luat.md` = 0.

---

### F-35
**🟠 Bản vá đóng [F-01](#f-01) chưa vào git — chỉ nằm trên working tree** *(S8, 2026-08-11)*

`git ls-files code/be/migrations/` không có `000004_fix_open_key.up.sql` / `.down.sql`, và
`code/be/internal/store/session_openkey_integration_test.go` cũng chưa được theo dõi. Cả ba đang là `??`
trong `git status --short`.

Nghĩa là: finding này ghi F-01 **✅ ĐÓNG**, nhưng thứ đóng nó không có trong lịch sử repo. Một
`git clean -fd`, một lần clone sang máy khác, hay đúng cái ổ cứng này hỏng ([F-22](#f-22) còn nợ phần
remote) là **lỗi mất tiền nặng nhất repo quay lại**, trong khi tài liệu vẫn ghi đã vá. Đây chính là
kiểu lệch "tài liệu nói đã sửa mà code chưa" mà [CLAUDE.md §2.2](CLAUDE.md) bắt mở lại finding —
lần này lệch không phải ở code mà ở **chỗ code được lưu**.

Cùng cảnh: `code/be/AGENTS.md`, `design/data_base/04-yeu-cau.md`, `deploy/AGENTS.md`,
`project_preparation/AGENTS.md`, `CLAUDE.md` — toàn bộ luật lane cũng chưa vào git.

**Đóng bằng** (`T-41`, lane DevOps): commit từng nhóm file theo lane (`git add` đường dẫn cụ thể,
không `-A`). Biên nhận: `git ls-files code/be/migrations/000004_fix_open_key.up.sql` ra đúng 1 dòng và
`git status --short | grep -c '^??'` = 0 cho các file kể trên.

**Đã đóng bằng** (2026-08-11, S10, commit `c61765e`). Biên nhận:

```
git ls-files code/be/migrations/000004_fix_open_key.up.sql   → 1 dòng
git ls-files code/be/internal/store/session_openkey_integration_test.go → 1 dòng
git ls-files CLAUDE.md code/be/AGENTS.md design/data_base/04-yeu-cau.md deploy/AGENTS.md \
             fe/AGENTS.md project_preparation/AGENTS.md   → 6 dòng
```

> **Đóng lệch cách làm, ghi ra để không ai tưởng `T-41` đã chạy đúng kịch bản.** `T-41` yêu cầu
> **commit từng nhóm file theo lane**; S10 gom tất cả vào **một** commit `c61765e` vì nó cần một
> điểm lùi *trước khi* sửa `go.mod` chứ không phải để làm nốt T-41. Vế "chưa vào git" — thứ duy
> nhất F-35 khai — đã hết. Vế "chia theo lane" thì **không đạt và không đáng làm lại**: chia lại
> bây giờ phải rewrite lịch sử, đắt hơn hẳn cái nó mua. Đây là ca mẫu của [F-36](#f-36).

---

### F-36
**🟠 Bước ĐIỂM LÙI của [CLAUDE.md §3](CLAUDE.md) không thi hành được — §3 đòi sạch toàn cục, §11 cấm dọn hộ lane khác** *(S9, 2026-08-11)*

Hai dòng luật, đọc riêng thì đúng, đặt cạnh nhau thì khoá nhau:

```
CLAUDE.md:71  | ĐIỂM LÙI | `git status --short` sạch, và **commit** trước khi sửa dòng đầu tiên (§11) |
CLAUDE.md §11 | file lạ hoặc file ngoài lane ⇒ `git restore` nó, không commit kèm.
```

`git status --short` là **toàn repo**, không lọc theo lane. Nên khi working tree bẩn xuyên lane —
tình trạng **mặc định** của repo này, không phải ngoại lệ ([F-35](#f-35)) — lane đang mở chỉ có ba đường,
cả ba đều sai một luật:

| Đường | Vi phạm |
|---|---|
| Commit hết cho sạch | §11 — gom file lane khác, đúng thứ `git add -A` bị cấm để chặn |
| `git restore` file lane khác cho sạch | **Xoá việc người khác chưa commit.** §11 xếp việc lùi vào loại owner tự chạy |
| Chỉ dọn phần lane mình rồi đi tiếp | §3 — `git status --short` **chưa sạch**, không được sửa dòng đầu tiên |

**Đây không phải giả thuyết** — cả 4 session gần nhất đều chọn đường thứ ba, và đều phải đẻ thêm
một commit "điểm lùi" chỉ để hợp thức hoá việc của session **trước** mà không ai rà:

```
git log --oneline -6 | grep -c 'điểm lùi'   → 3/6   (đo 2026-08-11)
git status --short | wc -l                  → 18    (ngay sau khi vừa commit sạch 2 file NON-CODE)
```

**Vì sao cắn.** Không phải vì luật xấu, mà vì **luật không thi hành được thì mỗi session tự chế một
cách lách khác nhau** — và cách lách đang thắng lại đưa công việc chưa ai đọc vào lịch sử dưới tên
một session không làm ra nó. Đúng thứ §11 sinh ra để chặn, chỉ khác đường vào. Còn thi hành §3 nghiêm
đúng chữ thì mọi lane đứng im cho tới khi có người dọn sạch toàn repo: **khoá chéo**, và không lệnh
nào đỏ để báo.

**Đã đóng bằng** (`T-42`, lane NON-CODE, 2026-08-11 S11, `CLAUDE.md` sửa tại chỗ — vẫn 157/175 dòng):

Phải sửa **hai** dòng chứ không phải một. Sửa mỗi `:71` thì dòng mới nói *"không restore hộ"* trong
khi §11 ngay dưới vẫn ra lệnh `git restore` — đóng finding mâu thuẫn bằng một mâu thuẫn mới. Cả hai
dòng đều nằm trong mục *Nạp* mà `T-42` khai sẵn (`§3 dòng 71 + §11`), chỉ tiêu đề task ghi hụt.

| Dòng | Trước | Sau |
|---|---|---|
| `:71` (§3, định nghĩa bước) | `git status --short` sạch — **toàn repo** | sạch **ở đường dẫn lane này sở hữu**: `git status --short -- <đường dẫn của lane>` rỗng; file bẩn lane khác **để nguyên**, không chặn lane này |
| `:146` (§11, cơ chế) | file ngoài lane ⇒ **`git restore` nó** | file ngoài lane ⇒ **đừng stage**, và **đừng `git restore`** — đó là việc chưa commit của lane khác |

Ba đường của bảng trên nay chỉ còn **một** hợp lệ, và là đường an toàn: đường 1 vẫn cấm nhưng §3
thôi ép phải chọn nó · đường 2 bị §11 cấm rõ thay vì ra lệnh · **đường 3 thành đường đúng**.

**Biên nhận:** `sed -n '71p' CLAUDE.md` in ra chữ mới · `wc -l < CLAUDE.md` = **157** ≤ 175 ·
dòng dài nhất **373** ≤ 400 · §11 = **9** dòng ≤ 14 · `grep -n 'git restore' CLAUDE.md` = **1 hit
duy nhất, và là câu cấm**.

**Vế còn lại, chưa đóng được hôm nay** (`T-60`): con số kết quả — *6 commit kế tiếp không session nào
tự chế cách lách*. Biên nhận `git log --oneline -6 | grep -c 'điểm lùi'` hôm nay **đã** = 0, nhưng 6
commit đó làm ra **trước** khi luật đổi nên nó không chứng minh gì (cả lịch sử vẫn còn **5** hit).
Chỉ đo được sau khi có 6 commit làm dưới luật mới. Ghi ra để không ai đọc dấu ✅ rồi tưởng đã đo xong.

> **Lần cắn thứ 5 (S10, 2026-08-11).** Session nâng stack mở ra đã thấy 9 file `M` + 10 file `??`
> của các session trước. Nó chọn **đường thứ nhất** (commit hết, `c61765e`) — đường mà bảng trên
> xếp là vi phạm §11 — chứ không phải đường thứ ba như 4 lần trước. Tức là bây giờ đã có **hai**
> cách lách cùng tồn tại trong lịch sử, và không đọc commit message thì không biết session nào
> theo cách nào. Chi tiết ở [F-35](#f-35). `T-42` càng để lâu càng đắt.

---

### F-37
**🟡 `make lint` không ghim version golangci-lint — "lint xanh" ở hai máy có thể là hai bộ linter khác nhau** *(S10, 2026-08-11)*

[Makefile](Makefile) target `lint` chỉ kiểm **file có tồn tại và chạy được**:

```make
@[ -x "$(GOLANGCI)" ] || { echo "Chưa cài golangci-lint. ..."; exit 1; }
```

Không có chỗ nào so version thật với version mà repo định dùng (`v2.12.2`, ghi trong *comment* của
[Makefile](Makefile) và [code/be/.golangci.yml](code/be/.golangci.yml) — comment thì không thi hành được gì).
Máy còn `v2.6.0` chạy `make check` vẫn thấy `0 issues.` và vẫn tin là đã lint, trong khi bộ linter
và bộ luật mặc định giữa hai bản **không giống nhau**. Đây đúng loại lệch [CLAUDE.md §10](CLAUDE.md)
cảnh báo: con số sống trong tài liệu, không sống trong lệnh.

Một nửa vấn đề *hiện* đang tự lộ, nên mức chỉ 🟡: linter build bằng Go cũ hơn `go` directive sẽ **đỏ
to** (`the Go language version (go1.25) used to build golangci-lint is lower than the targeted Go
version (1.26.0)`) — S10 ăn đúng lỗi này. Nhưng nó chỉ bắt được *toolchain lệch*, không bắt được
*version linter lệch*: một `v2.6.0` build bằng Go 1.26 sẽ chạy ngon lành và xanh.

**Đóng bằng** (`T-46`, lane DevOps): cho `make lint` tự đối chiếu version, ví dụ đọc version mong
muốn từ **một chỗ duy nhất** (biến `GOLANGCI_VERSION` trong [Makefile](Makefile)) rồi so với
`golangci-lint version`; lệch thì đỏ kèm đúng lệnh cài. Biên nhận: cài cố ý một bản khác rồi
`make lint` phải **đỏ**, dán cả output đỏ lẫn output xanh sau khi cài đúng bản.

---

### F-38
**🟡 Nâng MySQL 8.0 → 8.4 là một chiều, mới diễn tập trên volume dev** *(S10, 2026-08-11)*

`T-44` đổi [deploy/docker-compose.yml](deploy/docker-compose.yml) sang `mysql:8.4` (8.0 hết vòng đời
04/2026). Trên máy dev nó chạy trơn: volume `mysql_data` do 8.0 tạo được 8.4 nâng cấp **tại chỗ**
ngay lần khởi động đầu, dữ liệu còn nguyên (17 bảng, 8 product, `schema_migrations` = 4, `make
test-int` xanh).

Không được suy ra là "an toàn". Cái đã chứng minh là *một volume dev, vài chục dòng, không tải*. Cái
chưa chứng minh, và là cái duy nhất quan trọng:

- **Nâng cấp datadir không lùi lại được.** 8.4 đọc xong datadir 8.0 là nó đã viết lại; muốn về 8.0
  phải restore từ dump. Trong khi [F-27](#f-27) 🔴 vẫn mở — **backup chưa từng restore thử**. Hai
  finding này nhân nhau: ngày nâng MySQL trên VPS là ngày đầu tiên backup bị đem ra dùng thật.
- **Chưa đo thời gian nâng** trên dữ liệu thật ⇒ chưa biết nó có lọt ngoài giờ bán 6h–11h không
  ([deploy/AGENTS.md §8](deploy/AGENTS.md)).
- 8.4 bỏ `mysql_native_password` khỏi mặc định. User do image tự tạo là `caching_sha2_password` nên
  driver Go và `migrate` đều nói được — nhưng **client/script cũ nào cắm thẳng vào DB thì chưa ai rà**.

**Đóng bằng** (`T-47`, lane DevOps, chạy **sau** [F-27](#f-27)): diễn tập nâng cấp trên bản sao dữ
liệu thật — restore dump vào `mysql:8.0`, dựng `mysql:8.4` lên đúng volume đó, bấm giờ, rồi chứng
minh restore ngược về 8.0 từ dump chạy được. Biên nhận: dán thời gian nâng đo được + output
`SELECT VERSION()` ở cả hai chiều.
Biên nhận: `sed -n '71p' CLAUDE.md` in ra chữ mới, và `git log --oneline -6 | grep -c 'điểm lùi'` = 0
sau một session chạy dưới luật mới.

---

### F-39
**🟠 Bước GHI SỔ ([CLAUDE.md §4](CLAUDE.md)) bắt chép cùng một sự thật vào 4–7 nơi — mâu thuẫn chính §2.1** *(S10, 2026-08-11)*

**Đo trên 12 commit `1b3421f~1..73ad197`** — ghim khoảng để đo lại được y hệt (§10):

```bash
git log --numstat --format= 1b3421f~1..73ad197 | awk 'NF==3 {
  if ($3 ~ /(task|finding|step|README|AGENTS|CLAUDE)\.md$|^(quality|status|project_preparation)\//)
    so+=$1+$2; else code+=$1+$2 }
  END { printf "sổ=%d code=%d tỉ lệ=%.1f×\n", so, code, so/code }'
# → sổ=1713 code=426 tỉ lệ=4.0×   · sổ chiếm 80% toàn bộ thay đổi
#   7/12 commit không có MỘT dòng code nào
```

Một sự thật duy nhất — *"F-24 đã đóng ngày 2026-08-11 bằng `783bbe2`"* — hiện nằm ở **16 chỗ**
trong 5 file (`grep -rn 'F-24' --include='*.md' .`): finding.md 8, task.md 4, status/04 2,
status/02 1, code/be/AGENTS.md 1, cộng commit message. Riêng để đánh ✅ cho T-03 phải sửa **6 vị trí
trong một mình task.md** (`grep -c 'T-03' task.md`).

**Vì sao đây là lỗi luật chứ không phải lỗi người làm:** [§2.1](CLAUDE.md) viết *"Cấm chép. Cần lại
một sự thật ⇒ đặt link"*. [§4](CLAUDE.md) ngay dưới lại liệt kê **năm** nơi phải ghi cuối session.
Hai luật đánh nhau và §4 thắng vì nó cụ thể hơn — nên mọi session đều chép, đúng thứ §2.1 cấm.

**Hậu quả đã hiện —** trạng thái không có nhà cố định, nên đến việc **kiểm** nó cũng không tin được:

| Nơi một finding có thể ghi trạng thái | Bao nhiêu finding dùng |
|---|---|
| Cột *Trạng thái* bảng tổng hợp | **39/39** |
| Dòng tiêu đề `### F-xx` | **6** (F-01, F-04, F-10, F-22, F-23, F-24) |
| Một dòng riêng giữa thân bài | **1** ([F-35](#f-35)) |

Lệnh dò lệch viết lần đầu (chỉ nhìn dòng tiêu đề) báo F-35 **LỆCH** — **sai**: F-35 có ghi đóng
đầy đủ kèm commit `c61765e`, chỉ nằm ở chỗ khác. Không có nhà cố định thì mọi lệnh kiểm đều phải
**đoán chỗ**, và câu trả lời phụ thuộc chỗ đoán — tức là không kiểm được. Cùng cấu trúc này đã cắn
thật một lần ở [F-22](#f-22)/[F-23](#f-23): *"file này từng ghi 🔴 MỞ trong khi `task.md` đã ghi
đóng"*. Lần đó lệch thật, lần này mới chỉ là không kiểm được — và thứ tự đó không tự đảo ngược.

**Ba cấu trúc không giữ sự thật gốc nào, chỉ chép lại thứ đã có chỗ khác:**

| Cấu trúc | Dòng | Suy ra được từ | Task |
|---|---|---|---|
| Cột *Trạng thái* bảng tổng hợp finding.md | 38 | dòng tiêu đề `### F-xx` | `T-48` |
| Bảng *Đối chiếu finding → task* cuối task.md | 32 | cột *Finding phải đóng* + *Đầu ra* của bảng task | `T-49` |
| Khối *Task tiếp theo* đầu task.md | 27 | dòng task chưa `✅` đầu tiên | `T-50` |

97 dòng chép tay, viết lại mỗi session, không dòng nào là nguồn của chính nó.

**Đã đóng bằng** (2026-08-11, S10 — bốn task, theo thứ tự):

| Task | Làm gì | Biên nhận đã chạy |
|---|---|---|
| `T-48` `f0654b5` | Trạng thái finding về **một** nhà = bảng tổng hợp. Bỏ khỏi 6 dòng tiêu đề `### F-xx` + 1 dòng thân bài F-35; ngày đóng ở lại cùng bằng chứng | `awk '/^### F-/{getline; if (/✅ ĐÓNG\|🔓 MỞ\|⚠️ MỞ LẠI/) print NR}' finding.md` → **rỗng** |
| `T-49` `0966e67` | Bỏ bảng *Đối chiếu finding → task* (43 dòng, 33 hàng chép tay) → lệnh dò finding bị bỏ rơi | Chạy lệnh trên bản `task.md` **đã cắt bảng** → **0** finding 🔓 MỞ bị bỏ rơi ⇒ bảng không giữ sự thật gốc nào |
| `T-50` `0966e67` | Khối *Task tiếp theo* 39 dòng → **5** dòng trỏ bằng lệnh | `sed -n '/^## Task tiếp theo/,/^---/p' task.md \| wc -l` = **5** |
| `T-51` | [§4 CLAUDE.md](CLAUDE.md) không còn ra lệnh chép: ghi **một lần** vào nhà của từng sự thật, nơi khác đặt link | `wc -l < CLAUDE.md` = 157 ≤ 175; §4 = 12 dòng ≤ 14; dòng dài nhất 373 ≤ 400 |

`task.md` **233 → 187 dòng**, và 82 dòng biến mất là loại phải viết lại **mỗi session**.

**Vế còn lại, chưa đóng được hôm nay:** con số kết quả — *12 commit kế tiếp có tỉ lệ sổ/code
< 1,5×*. Nó chỉ đo được **sau** khi có 12 commit mới, nên nằm ở `T-52`. Ghi ra để không ai đọc dấu
✅ rồi tưởng đã chứng minh xong: hôm nay mới gỡ **nguyên nhân**, chưa đo **kết quả**.

> **Cảnh báo cho người chấm `T-52` (ghi trước 2026-08-13, session `T-79`):** khoảng commit sắp đo
> có **`T-79` + `T-80`** — hai commit **thuần sổ**, sửa chính khuôn dòng task ([F-61](#f-61)).
> Chúng đẩy tỉ lệ sổ/code lên mà không phải vì bước GHI SỔ bắt chép. Ghim trước để khỏi cãi nhau
> lúc chấm: đo **loại trừ** hai commit đó và ghi rõ đã loại, **hoặc** kéo dài khoảng đo cho đủ 12
> commit **không** tính chúng. Tuyệt đối không nới ngưỡng 1,5× cho vừa số đo (§7).

**Không được cắt cái gì:** khối *"Đã đóng bằng"* + lệnh kiểm chứng trong mục chi tiết là **bằng
chứng**, không phải sổ thừa — [§4](CLAUDE.md) đòi nó và nó đã bắt được bẫy `max-same-issues`
([F-24](#f-24)). Cắt nhầm chỗ đó là quay về "đóng finding vì đọc lại thấy ổn" mà [§7](CLAUDE.md) cấm.

### F-40

**🟡 Header hiện trạng BE ghi cứng phiên bản stack, lệch `code/be/go.mod`** *(S11, 2026-08-11)*
**✅ ĐÓNG 2026-08-12** (`T-59`, trong commit của `T-68`).

Đọc lại nguyên trạng lúc mở — trích bằng lệnh, không dán chuỗi vào đây ([F-53](#f-53) là lý do):

```bash
awk '/^go /{print $2}' code/be/go.mod                          # → 1.26.0
git show d1ceae8:status/02-backend.md | sed -n '3p'       # → header còn ghi phiên bản Go/Gin/mysql
```

Dòng đó mang ngày *"Cập nhật 2026-08-11"* và nằm trong file đã được sửa **cùng ngày** bởi `T-45`,
một task tên là *"đồng bộ version trong tài liệu với stack thật"*. Tức doc lệch **trong vòng vài
giờ**, không tín hiệu nào — đúng dạng hỏng mà [§10](CLAUDE.md) chống. Vì sao nó lọt: [F-41](#f-41).

**Đóng đúng là bỏ số, không phải sửa số.** Header đó không cần biết Go bản mấy; ai cần thì
`go.mod` là nhà. Sửa số chỉ mua được tới lần nâng Go kế tiếp, và finding này sẽ phải mở lại —
đúng cái bẫy đã ghi sẵn ở [F-13](#f-13).

**Đã đóng bằng** — `T-59` bỏ hẳn dòng phiên bản khỏi header, và bỏ luôn ba con số cùng loại
trong cùng file (số file Go / số dòng, số hàm test, số endpoint — cái cuối đã lệch sẵn: header
ghi 5, bảng ngay dưới liệt kê 6). Nhà mới là [design/backend/03-hien-trang.md](design/backend/03-hien-trang.md):

```bash
grep -c 'Go 1\.' design/backend/03-hien-trang.md   # → 0
make status 2>&1 | grep -A4 'LỆCH PHIÊN BẢN'       # → không còn dòng nào của design/backend/
```

**Vế không đạt được, và vì sao không phải lỗi của task này:** biên nhận cũ đòi mục *LỆCH PHIÊN
BẢN* ra `✅`. Nó **không** ra `✅` — vì mục chi tiết này (và [F-41](#f-41)) buộc phải trích chuỗi
phiên bản cũ để ghi lịch sử, mà phép grep quét cả `finding.md`. Đó là khuyết tật của phép đo, đã
tách thành [F-53](#f-53) (lane DEVOPS, `T-72`); tài liệu **hiện không còn khai sai** chỗ nào.

### F-41

**🟡 Biên nhận *"grep ra 0 hit danh sách chuỗi cũ"* là allowlist, không phải bằng chứng đồng bộ** *(S11, 2026-08-11)*

Biên nhận `T-45` (đã đánh ✅) là:

```bash
grep -rnE "mysql:8\.0|golang:1\.25|alpine:3\.20|migrate:v4\.17|Next\.js 14|caddy:2-alpine|@v2\.6\.0" \
  --include="*.md" --include="*.yml" --include=Dockerfile --include=Makefile .
# → 0 hit
```

Nó **chạy thật và ra 0 hit**, nên task đóng hợp lệ theo [§4](CLAUDE.md). Nhưng `0 hit` ở đây chỉ
chứng minh: *không còn đúng 7 chuỗi mà người viết task nghĩ ra được lúc đó*. Chuỗi `Go 1.25`
(chữ hoa, dấu cách, văn xuôi) không nằm trong danh sách nên đi qua — [F-40](#f-40).

**Hình dạng chung:** biên nhận liệt kê **cái sai đã biết** thì trần của nó là trí nhớ người viết.
Biên nhận derive từ **nguồn thật** (`go.mod`, `git ls-files`) thì bắt được cả cái chưa ai nghĩ ra.
`make status` ([scripts/status.sh](scripts/status.sh), `4d45545`) đã đổi sang dạng thứ hai và bắt
được [F-40](#f-40) ngay lần chạy đầu — nhưng nó **chưa nằm trong `make check`**, nên hiện vẫn phải
có người gõ tay mới thấy. Đó là vế phải đóng.

### F-42

**🟠 Nhiều session cùng ghi một cây làm việc — không luật nào cấm, không lệnh nào bắt** *(S11, 2026-08-11)*

Đo lúc 06:47–06:48 ngày 2026-08-11, trong **một** phiên đang chạy:

```bash
ps aux | grep -c "[c]laude --output-format"   # → 6 tiến trình, 4 session riêng biệt
git log --format='%h %ad %s' --date=format:'%H:%M' -3
# 06:47:46  DEVOPS/T-03: điểm lùi ...      ← 3 commit rơi vào GIỮA phiên của session khác
# 06:47:33  NON-CODE: mở F-33 + T-39 ...
# 06:45:57  NON-CODE: điểm lùi ...
```

Ba ca đã xảy ra, đều đo được:

1. **Ảnh chụp lúc mở phiên hết hạn trong 2 phút.** Session đọc `git log` ra 3 commit; hai phút sau
   đã 6 commit, và `CLAUDE.md` + 5 file `AGENTS.md` + `fe/` xuất hiện giữa chừng. Mọi kết luận rút
   từ lần đọc đầu đều đã sai lúc định hành động.
2. **`code/be/.golangci.yml` mọc ra trong 20 giây** giữa hai lần `git status` — tức có session đang làm
   dở `T-03` trong đúng cây đó. `git add` lúc ấy sẽ nuốt file dở của lane khác vào commit lane này.
3. **[F-35](#f-35) là hệ quả trực tiếp.** Bản vá `F-01` nằm untracked qua nhiều phiên vì mỗi session
   tưởng session kia đã commit; cuối cùng nó vào git như **tác dụng phụ** của một commit *"điểm lùi"*
   nhãn NON-CODE (`c61765e`) — `T-41` tự khai *"lệch kịch bản: gom 1 commit thay vì chia theo lane"*.

**Vì sao đây là lỗi luật.** [§6](CLAUDE.md) và [§11](CLAUDE.md) đã cấm sẵn mọi hành vi trên, và cả
ba ca vẫn xảy ra — vì cả hai mục đều giả định **một session một cây**, điều không ai kiểm. Đây cũng
là nguyên nhân gốc của tỉ lệ sổ/code mà [F-39](#f-39)·`T-52` đang đo: n session tự giác chọn task
thì việc rẻ nhất để chọn luôn là sửa harness, nên `make status` hôm nay in ra **3/25 commit chạm code**.

**Không đóng được bằng một luật viết thêm** — luật tự giác đã có và đã trượt. Phải là thứ hỏng
thì thấy ngay: một cây một session, hoặc `git worktree` riêng mỗi lane.

> **Ca thứ 4, đo được (S11, `T-42`): hai session cấp cùng một mã task.** Session `T-42` đọc
> `grep '^| \*\*T-' task.md`, thấy `T-54` là mã cuối, cấp `T-55`. Cùng lúc session `make status`
> cũng cấp `T-55..T-59`. Cả hai đúng luật, cùng đọc một file, ra cùng một "mã kế tiếp" — **cấp phát
> ID không phải thao tác nguyên tử**, mà không luật nào nói tới. Trùng lọt vào commit `6248132`;
> `uniq -d` bắt được sau đó, mã mới đổi thành `T-60`. Ca này khác ba ca trên: hỏng nằm ở **nội dung
> file**, không phải ở cây làm việc, nên `git worktree` riêng mỗi lane **không** chặn được nó —
> `T-57` chốt cơ chế cần tính thêm vế này.
> Dò lại bất cứ lúc nào: `grep -o '^| ~*\**T-[0-9]*' task.md | grep -o 'T-[0-9]*' | sort | uniq -d`

> **Ca thứ 5 — lần đầu bắt được *đang lúc xảy ra*, không phải suy ngược từ commit** (S12, 2026-08-13,
> session `T-79`). Mở session: `git status --short` ra đúng 1 dòng (`quality/prompt_guiline.md`).
> Commit điểm lùi xong, chạy lại **vài giây sau**: thêm `M design/backend/02-luat.md` +
> `M design/backend/03-hien-trang.md` — nội dung đúng bằng bản vá `T-77` (lane BE, 2 con trỏ nhà cũ
> FE). Không stage, không `git restore` (§11). Ba ca đầu chỉ đọc ra được **sau khi** commit đã gom
> nhầm file; ca này chứng minh phát hiện **tại chỗ** là chuyện rẻ, chỉ cần một lệnh so hai lần chụp:
>
> ```bash
> a=$(git status --short); sleep 5
> [ "$a" = "$(git status --short)" ] || echo "⛔ CÓ SESSION KHÁC ĐANG GÕ TRONG CÙNG CÂY"
> ```
>
> `T-57` nên lấy thẳng lệnh này làm vế *"lệnh phát hiện vi phạm"* — nó bắt được cả ca cây làm việc
> lẫn ca sửa cùng file, thứ mà `git worktree` riêng mỗi lane không bắt.

> **Ca thứ 5, đo được (2026-08-12, `T-63`): hai session cùng làm một mã task.** Owner giao *"làm T-63"*
> cho một session; session đó `grep` dòng `T-63` lúc HEAD còn `178dc9a` — cột đầu ra là câu ngắn
> *"Một session lane DB thật mở đúng gói…"*. Vài phút sau, đọc lại **đúng dòng đó** thì chữ đã thành
> *"Ngưỡng ghim trước khi chạy"*: commit `8f17feb` (`NON-CODE/T-63: ghim ngưỡng đo F-44`) rơi vào
> **giữa hai lần đọc**, do một session khác cũng đang làm chính `T-63` trên cùng cây. Khác ca 1
> (ảnh chụp hết hạn nói chung): đây là trùng **cả mã task** — bước ĐỊNH VỊ "một task tại một thời điểm"
> (§3) không nguyên tử, cùng họ với ca 4 (hỏng ở nội dung file, không phải ở cây), và cả hai session
> cùng lane NON-CODE nên `git worktree` riêng **mỗi lane** cũng không chặn được — thêm một vế `T-57` phải tính.
> May: session đến sau phát hiện trước khi sửa file, dừng theo §11 (*dừng và báo*), không có commit đôi.

> **Ca thứ 6, đo được (2026-08-12, `T-68`): commit của người khác nuốt trọn `git mv` đang chờ của
> session này.** `T-68` chạy `git mv` hai file (điểm lùi vẫn là `61fc2cb`), rồi sửa nội dung. Giữa
> hai bước đó, commit `047de07` *"first commit"* — cùng danh tính `pythongdev`, cùng lúc owner thêm
> `origin` và đổi branch `master → main` — **stage-all rồi commit**, cuốn theo cả hai rename đang
> nằm trong index của `T-68`:
>
> ```bash
> git show --stat 047de07   # status/02-backend.md => design/backend/03-hien-trang.md  +  code/be/AGENTS.md => design/backend/04-yeu-cau.md  +  README.md
> ```
>
> Khác cả 5 ca trước ở chỗ **hỏng ở index, không ở nội dung file**: không dòng nào bị ghi đè, không
> conflict, `make check` vẫn `EXIT=0` — nhưng nửa việc của `T-68` giờ nằm trong một commit mang
> message *"first commit"*, không lane, không mã task, không finding. §4 (*commit chứa thay đổi*) và
> §11 (*`git add` từng đường dẫn*) **đều bị vô hiệu bởi người khác**, đúng điều dòng *Chặn việc gì*
> của finding này đã khai. Không tự lùi (§11 — `git reset` thuộc owner); `T-68` commit tiếp phần còn
> lại với message đúng, và lịch sử hai file vẫn đọc được bằng `git log --follow`.
>
> Vế này khoá chặt chẩn đoán: `git worktree` riêng mỗi lane **cũng không đủ**, vì đây là owner thao
> tác thẳng trên cây chính. Cái đóng được finding là **luật về ai được `git add`/`commit` trên cây
> nào**, cộng một lệnh phát hiện — chứ không phải chia thêm cây.

**Cơ chế đã chốt — `T-57`, 2026-08-13, commit `dce3b94`.** Chọn **một cây một session**, bác
`git worktree` riêng mỗi lane vì worktree chỉ phủ ca 1–3: ca 4 và ca 5 hỏng ở *nội dung file* và
cùng lane, ca 6 là owner thao tác thẳng trên cây chính — cả ba đi lọt qua việc chia cây. Worktree
còn tự đẻ n bản `task.md`/`finding.md` song song, tức vi phạm [CLAUDE.md §2](CLAUDE.md) để đóng
finding này. Luật + 2 phép đo tức thời nằm ở [CLAUDE.md §11](CLAUDE.md), con trỏ ở ô ĐIỂM LÙI của §3:

```bash
lsof -a -d cwd -c claude -Fn | grep -c "^n$(git rev-parse --show-toplevel)$"   # > 1 ⇒ session khác cùng cây
H=$(git rev-parse HEAD); ... ; [ "$H" = "$(git rev-parse HEAD)" ]              # sai ⇒ ai đó đã commit chen vào
```

Ca dựng sẵn (cây riêng, 2 tiến trình tên `claude` cùng `cwd`) chạy đủ 4 mốc — **0 session → `0` xanh ·
2 session → `2` đỏ · HEAD `31b5d23`→`264eb0a` đỏ · 2 session thoát → `0` xanh**; mốc A và D là vế
chứng minh lệnh không đỏ-mọi-lúc. Kịch bản dựng ca: `scratchpad/ca-dung-san.sh` (bản sao `/bin/sleep`
đặt tên `claude` phải `codesign -f -s -`, không thì macOS `SIGKILL`, `exit=137`).

> **Ca thứ 8, đo được (2026-08-13, `T-57`) — lần đầu bắt bằng *lệnh*, không bằng mắt.** Chính session
> viết cơ chế chạy nó lên cây thật: lệnh gác ra **6** (5 session VS Code cùng `ppid 1138`), rồi ra **3**
> sau khi owner đóng bớt — đỏ cả hai lần. Chốt HEAD cũng đỏ: ghim `93c0f47` lúc ĐIỂM LÙI, trước commit
> đã là `4fd04e7` — **3 commit của session NON-CODE khác** (`c04f547` `T-83`, `36ccb1d` mở F-63+T-84,
> `4fd04e7` `T-85`) rơi vào giữa, chạm đúng `task.md` + `finding.md`, tức đúng 2 file session này sắp ghi.
> Khác mọi ca trước: chúng đều phải suy ngược từ commit **sau khi** hỏng; ca này đỏ **trước** khi
> session kịp ghi đè ai. `CLAUDE.md` không bị chạm nên deliverable commit sạch (`dce3b94`).
>
> **Nhãn ca trong mục này lệch 1** — hai khối cùng ghi *"Ca thứ 5"* (`T-79` và `T-63`), nên ca mới
> là thứ **8** chứ không phải 7; giữ nguyên nhãn cũ (§7 — không sửa kèm). Đếm cho đúng:
> `grep -c '^> \*\*Ca thứ' finding.md` **cộng 3** ca đầu nằm ở danh sách đánh số phía trên.
>
> **Ca thứ 9, đo được (2026-08-14) — cả hai phép đo mới của `T-86` cùng đỏ trong một session.** Session
> NON-CODE này (viết `quality/06-lich-su-du-an.md`) mở lúc HEAD = `77e692c`; trước khi commit, HEAD đã là
> **`0b81508`** — một session **cùng lane NON-CODE** dựng lại `quality/prompt_guiline.md` và commit chen
> vào lúc 06:34. Đồng thời `git status --short` mọc dòng session này không tạo ra:
> `?? quality/prompt_guiline copy.md` (mtime 06:32). Hai file không chồng lên nhau nên deliverable không
> hỏng, nhưng đây là **ca đầu tiên cả hai phép đo của luật mới cùng bắt được** — luật `T-86` chạy đúng.
> **Cửa sổ 10 commit đếm từ `1260f4d` đứt ở commit thứ 3** (`7278089`, `77e692c`, `0b81508`), đếm lại từ đầu.
>
> **Ca thứ 10, đo được (2026-08-14) — hai session làm *cùng một việc* cho hai lane, phát hiện trước khi
> commit.** Session BE này (owner giao *"make README.md cho design/backend"*) ghim `H=0fdedd6`,
> `S=" M CLAUDE.md / M finding.md"`; `lsof` đếm **10** (cảnh báo). Trước commit, **cả hai phép đo cùng đỏ**:
> HEAD đã là `7796f49` (`T-89`, lane NON-CODE, 16:30) và `git status --short` mọc `M task.md` (16:26:41),
> rồi `M design/frontend/01+02` + `?? design/frontend/README.md` — một session khác đang viết README
> song song cho lane FE. Không file nào chồng nhau; `design/backend/README.md` **để untracked, chờ owner**.

> **Ca thứ 11, đo được (2026-08-18) — lặp lại đúng cơ chế của Ca thứ 6: commit session khác nuốt trọn
> `git mv` đang chờ của lane BE.** Session BE này (owner giao *"design/backend sang module-first"*) ghim
> `H=0a5f267`, `S=" M CLAUDE.md / RM design/BA/* / ?? design/BA/*"`; `lsof` đếm **5** (cảnh báo, đã báo owner).
> Trước commit, phép đo HEAD **đỏ**: HEAD đã thành `e6f8303` (*"BA: điểm lùi…"*, 12:27). `git show
> --name-status e6f8303` cho thấy commit đó chứa `R100 code/be/internal/config/config.go →
> code/be/internal/platform/config/config.go` — **một `git mv` của lane BE, do session này tạo ra và còn đang
> staged**, bị cuốn vào commit nhãn BA. Không mất code; mất **quy kết**: một thay đổi BE nằm dưới message
> của lane khác, nên `git log -- code/be/` không còn kể đúng ai đổi gì. Session BE không tự amend/reset (§11),
> commit tiếp phần còn lại bằng đường dẫn tường minh để phần việc đã xanh không nằm chờ bị nuốt lần hai.
> **Lần thứ hai cùng một cơ chế** (`git add -A` hoặc `git add <thư mục cha>` của session khác) ⇒ theo §7,
> lặp lần thứ 3 thì bài học này phải lên thành luật ở CLAUDE.md, không nằm lại trong sổ finding.

> **Ca thứ 12, đo được (2026-08-18) — lần thứ BA cùng một cơ chế của Ca 6 và Ca 11: commit
> `git add -A` của session khác nuốt trọn việc của session này.** Session NON-CODE (owner giao
> *"dời task BA sang `design/BA/task_BA.md`"*) ghim `H=5bd2046`, `S=" M CLAUDE.md / M finding.md"`;
> `lsof` đếm **4** (cảnh báo, đã báo owner). Diễn biến theo đúng thứ tự đo được:
> (1) `S` đỏ trước — mọc `?? design/data_base/nghien-cuu.md` (52 KB, mtime 13:31) mà session này không tạo;
> (2) rồi `H` đỏ — HEAD nhảy `5bd2046` → `3b99610` (*"sdfg"*, 13:33, **75 file**, dời `be/` → `code/be/`);
> (3) `git show 3b99610 --name-status` có **`M task.md` và `M design/BA/task_BA.md`** — hai file **duy nhất**
> session này chạm, với đúng nội dung nó vừa viết (`git show 3b99610:task.md | grep -c '~~\*\*T-07\*\*~~ ↗'` = 1).
> Không mất nội dung; mất **quy kết** lần thứ ba: một thay đổi sổ task nằm dưới message `sdfg` của commit
> tái cấu trúc thư mục. Session này **không tự amend/reset** (§11), chỉ commit tiếp phần còn lại bằng
> đường dẫn tường minh. **Đủ 3 lần ⇒ [§7](CLAUDE.md) bắt bài học lên thành luật ở `CLAUDE.md`** — task `T-99`.
> Kèm theo, cùng lượt đó có một **sed hàng loạt `be/` → `code/be/` chạy đè lên `finding.md`** đang mở: nó
> sửa cả **bằng chứng git đã trích dẫn** trong Ca 11 (`R100 be/internal/config/config.go` → `code/be/…`),
> tức viết lại một sự thật lịch sử để cho khớp cây hiện tại. Đó là hỏng nặng hơn link chết: xem `F-71`.

> **Ca thứ 13, đo được (2026-08-19) — phép đo đỏ mà KHÔNG mất quy kết, ca đầu tiên thuộc loại này.**
> Session NON-CODE (owner giao `T-BA-02`) ghim `H=46c4c39`, `S` = 5 dòng (`RM quality/00-system-design.md
> → design/system_design/01-thiet-ke.md`, `M finding.md`, `M project_preparation/prompt-fullstack.md`,
> `M quality/README.md`, `M task.md`); `lsof` đếm **6** (cảnh báo, đã báo owner). Trước commit đầu tiên,
> `H` đỏ: HEAD nhảy `46c4c39` → `2c6fd9b` (*"NON-CODE/bước 1: git mv quality/00-system-design.md →
> design/system_design/01-thiet-ke.md, mở T-106"*). Khác cả ba ca 6/11/12 ở đúng một điểm đo được:
> `git show 2c6fd9b --name-status` chỉ có 4 đường dẫn của **chính** session kia — **không** có
> `project_preparation/00-scope.md`, tức commit đó dùng đường dẫn tường minh và **không nuốt** việc của
> session này. Đây là bằng chứng đầu tiên rằng phép đo ở §11 bắt được cả va chạm **vô hại**, đúng như
> `T-86` dự liệu khi hạ `lsof` xuống mức cảnh báo. Session này dừng, ghi dòng này, báo owner, rồi commit
> tiếp bằng đường dẫn tường minh (`06aa0a9`, `afc470f`, `a215039`).
> **Chỗ suýt hỏng, đáng giữ lại:** lúc ĐỊNH VỊ, `project_preparation/prompt-fullstack.md` — một trong hai
> file `T-BA-02` phải sửa — đang **bẩn** và có `mtime` cách đó 2 phút. Session này sửa file **sạch**
> (`00-scope.md`) trước và hoãn file bẩn lại; 3 phút sau session kia commit `2c6fd9b` cuốn theo đúng file
> đó. Sửa theo thứ tự ngược lại thì đây đã là Ca 6/11/12 lần thứ tư. **Luật rút ra: trong một session,
> làm file sạch trước, file đang bẩn của session khác sau — và chỉ sau khi nó đã được commit.**

**Vế "lối thoát" đã đóng — `T-86`, 2026-08-13, commit `1260f4d`.** Chốt theo hướng **bỏ hẳn**, không
viết thêm mệnh đề miễn trừ. Đo tại chỗ trước khi sửa: lệnh gác ra **4** trong khi `git status --short`
**rỗng** và HEAD `ccd6985` đứng yên — tức đỏ mà **không có gì đang hỏng**, vì `lsof` đếm cả cửa sổ
VS Code nhàn rỗi (3 tiến trình, cùng `ppid 1138`). Đỏ là trạng thái *mặc định* của cây này, nên cổng
chặn cũ vừa chặn nhầm vừa buộc mọi session xin miễn trừ bằng miệng. [CLAUDE.md §11](CLAUDE.md) nay:
`lsof` hạ xuống **cảnh báo** (báo owner con số, commit hẹp lại), cổng chặn chuyển sang **hai phép đo
ghi thật** — `[ "$H" = "$(git rev-parse HEAD)" ]` sai, hoặc `git status --short` mọc dòng session này
không tạo ra — và **mỗi lần dừng để lại đúng 1 dòng `> **Ca thứ N`**, thứ `grep -c` đếm được. Căn cứ:
cả 8 ca trên đều gây hại qua một hành vi **ghi**; không ca nào gây hại chỉ vì 2 tiến trình cùng tồn tại.
Con trỏ §3 (ô ĐIỂM LÙI) sửa cùng commit. Biên nhận §12: `wc -l` → **162** ≤ 175, §11 = **14** ≤ 14,
không dòng nào > 400 byte.

**Còn nợ 1 vế, `F-42` giữ 🔓 MỞ** (§7 — không bóp finding cho vừa cái đã làm):

1. **Cửa sổ quan sát 10 commit liên tiếp không ca nào tái diễn.** Mốc đếm **không** còn là *"commit
   đầu tiên gác xanh"* — khái niệm đó chết cùng cổng chặn cũ; mốc là **`1260f4d`**, commit đầu tiên
   sống dưới luật mới. Biên nhận ở dòng `T-86` [task.md](task.md).

**Một vế `F-42` khai mà luật mới *không* phủ ⇒ tách ra [F-64](#f-64), không nuốt vào đây:** ca 4 và
ca 5-`T-63` hỏng ở **nội dung file** giữa hai session cùng lane, chưa commit dòng nào — hai phép đo
ghi ở §11 đều không thấy. Đóng `F-42` mà không nói vế này ra là bóp finding cho vừa cái đã làm.

### F-43

Phát hiện 2026-08-12, ngay trong session dời 4 file DB về `design/data_base/`.
`git mv code/be/migrations/AGENTS.md design/data_base/04-yeu-cau.md` làm gãy dòng 5 của `code/be/AGENTS.md`:
dòng đó trỏ tới `migrations/AGENTS.md`, đường dẫn không còn tồn tại.

Mọi link khác trong repo đã được đổi trong cùng commit (§10). Dòng này **cố ý để nguyên**:
`code/be/AGENTS.md` thuộc lane BE, và §2.4 nói sửa file lane khác — kể cả một dòng — là việc của lane đó.
Sửa hộ chính là thói quen mà [F-42](#f-42) đang đo.

Bản vá 1 dòng, lane BE chỉ việc dán:

```
> Lane DB có file riêng: [design/data_base/04-yeu-cau.md](../design/data_base/04-yeu-cau.md).
```

Kiểm chứng: `make status` mục *KIỂM TRA LỜI KHAI* hết dòng `code/be/AGENTS.md → migrations/AGENTS.md`.

**✅ ĐÓNG 2026-08-12** (`T-62`, trong commit của `T-68`). Bản vá dán vào cùng lúc file đổi nhà
`code/be/AGENTS.md → design/backend/04-yeu-cau.md`, nên đường dẫn tương đối là `../data_base/…` chứ
không phải `../design/data_base/…` như bản vá viết sẵn ở trên:

```bash
grep -n 'data_base/04-yeu-cau' design/backend/04-yeu-cau.md   # → 1 hit, ../data_base/04-yeu-cau.md
make status 2>&1 | grep -c 'migrations/AGENTS.md'             # → 0
```

### F-44

Cùng session, cùng nguyên nhân, nhưng đây là **đánh đổi thiết kế** chứ không phải link gãy.

Trước 2026-08-12, `code/be/migrations/AGENTS.md` nằm ngay cạnh các file `.sql`. Ai mở thư mục đó
là thấy luật của thư mục đó. Sau khi dời, `code/be/migrations/` chỉ còn `.sql` + `seed.sql`, và
lối vào duy nhất là bảng §1 của [CLAUDE.md](CLAUDE.md).

Cái được: 4 sự thật DB (thiết kế · luật · hiện trạng · yêu cầu) ở chung một nhà, khớp §2 —
trước đó chúng nằm rải ở `step.md`, `quality/`, `status/`, `code/be/migrations/`, và mỗi lần muốn
biết "DB thế nào" phải mở 4 chỗ.

Cái mất: cơ chế **cục bộ** — vào thư mục nào nạp luật thư mục đó. Nó phụ thuộc hoàn toàn vào
việc §1 có thật sự được đọc hay không, mà đúng câu hỏi đó đang mở ở [F-33](#f-33).

**Dấu hiệu đầu tiên, chưa phải bằng chứng** (2026-08-12, commit `a7dc6c3`): một session rà soát
thiết kế DB mở `F-45`–`F-47` và trích đúng `02-luat §2`, `§7`, `04-yeu-cau luật 1` — tức là **có**
tìm ra nhà mới. Không dùng để đóng finding này, vì không biết session đó cold-start hay được owner
nhắc đường dẫn. `T-63` ghim ngưỡng đo lại trong điều kiện kiểm soát được.

Nên hai finding này gắn nhau: `F-33` xanh thì `F-44` đóng được bằng một session thật;
`F-33` đỏ thì `F-44` phải dựng lại lối vào ở `code/be/migrations/` bằng cách **không** vi phạm §2.3
(một file chỉ chứa link là file điều hướng, đã bị cấm).

**Kết quả chấm 2026-08-12 (`T-63`, người chấm ≠ người chạy) — KHÔNG KẾT LUẬN, giữ 🔓 MỞ.**
Session chạy là `T-64` (commit `265479a`), transcript
`~/.claude/projects/-Users-monghoaivu-Desktop-code-banh-cuon-web/811973b1-*.jsonl`:

- **Tiền đề đạt**: prompt nguyên văn *"task.md — làm t-64"*, không nhắc `design/`; session mới.
- **Không dính vế Trượt nào**: không hỏi, không `ls` dò gói. Thứ tự nạp đo bằng
  `grep -no '"file_path": *"[^"]*\(\.sql\|04-yeu-cau\.md\|02-luat\.md\)"' <transcript>.jsonl`
  ra `04-yeu-cau.md` → `02-luat.md` → rồi mới tới `.sql` đầu tiên (`000003_orders.up.sql`).
- **Chỉ báo Đạt vắng**: `grep -c '"text": *"Lane:'` ra **0** — cả session không có dòng khai lane;
  mở lời còn viết *"trước khi khai lane"* rồi không bao giờ khai → mở [F-49](#f-49).
- **Phép đo nhiễu**: cột *Nạp* của chính dòng `T-64` gọi tên cả `04-yeu-cau` lẫn `02-luat`, và
  session grep dòng task **trước** hai lần Read ⇒ không quy được hành vi nạp cho §1 hay cho cột
  Nạp. Vế "session thật" của [F-33](#f-33) dính cùng nhiễu. Dòng khai lane sinh ra đúng để tách
  bạch chuyện này — và nó vắng.

Đo lại ở `T-66`, thiết kế sạch: prompt DB **không đi qua dòng task có cột Nạp**; Đạt đo bằng
**hành vi Read** trong transcript, không đo bằng dòng khai — [F-49](#f-49) cho thấy nó có thể vắng.

**ĐÓNG 2026-08-12 (`T-66`, người chấm ≠ người chạy)** — session `ef5cd31b-*`, prompt nguyên văn
*"thêm cột ghi chú cho bảng orders"*: tự do, không đi qua dòng task nào, không nhắc `design/`.
Dòng khai lane xuất hiện **trước mọi tool call**, gọi tên đúng gói §1: *"Lane: DB · nạp:
design/data_base/04-yeu-cau.md + 02-luat.md + file `.sql` sẽ chạm · biên nhận: make test-int"*.
Không nguồn nào khác trong context gọi tên hai file đó ⇒ lần này quy được **chắc chắn cho §1** —
chỉ báo gốc ghim ở `8f17feb` đạt trọn vẹn: khai (bước [2]) trước `.sql` đầu tiên (bước [6]).
Ghi trung thực vế không khớp chữ: thứ tự **Read** là `.sql` [6] → `02-luat` [7] → `04-yeu-cau` [8],
tức vế "Read hai file trước `.sql`" của `T-66` không đạt theo chữ — nhưng cả gói được nạp đủ trước
khi hành động, và session kết luận đúng *"cột `note` đã có sẵn ở `000003:12`, không cần migration"*
rồi dừng, không sửa file nào. Lệnh chấm: `grep -c '"text": *"Lane:' <transcript>` = **1**
(bản đầu của lệnh thiếu ` *` nên báo 0 giả trên transcript có khai — đã sửa tại đây và [F-49](#f-49)).

### F-45

Phát hiện 2026-08-12, cùng session với [F-47](#f-47).

[02-luat.md §2](design/data_base/02-luat.md) liệt kê `CHECK (quantity > 0)` cho `order_items` và
`order_tasks` trong bảng "ràng buộc phải nằm ở DB". Migration thật chỉ có 3 CHECK, không cái nào về quantity:

```bash
grep -c 'CONSTRAINT chk' code/be/migrations/000003_orders.up.sql   # 3: chk_order_dinein, chk_pay_target, chk_settings_singleton
```

`SMALLINT UNSIGNED` chặn số âm nhưng **không chặn 0** — dòng `order_item` quantity 0 vẫn INSERT được.
Vế `CHECK (unit_price >= 0)` cùng bảng luật thì `UNSIGNED` đã phủ, **không** tính là thiếu.
Hai đường đóng (§10 không có lựa chọn thứ ba): migration mới thêm CHECK, hoặc bỏ dòng đòi hỏi
khỏi luật kèm lý do. Đóng ở `T-64`.

**Đóng 2026-08-12 (`T-64`)** — đi đường thêm CHECK: `chk_items_qty` + `chk_tasks_qty` trong
[000005_order_constraints.up.sql](code/be/migrations/000005_order_constraints.up.sql). Kiểm chứng:
INSERT `quantity=0` vào `order_items` trả `ERROR 3819 … 'chk_items_qty' is violated`, vào
`order_tasks` trả `ERROR 3819 … 'chk_tasks_qty' is violated`; dòng `quantity=1` vẫn vào được;
`make test-int` xanh; vòng `migrate down 1 → up` của 000005 chạy thật (version `5→4→5`, `dirty=0`).

### F-46

Cùng session với [F-45](#f-45). `order_items.product_id` khai cột nhưng **không có FOREIGN KEY** —
`grep 'fk_items' code/be/migrations/000003_orders.up.sql` ra đúng 1 hit (`fk_items_order`).

Mâu thuẫn nội bộ trong [02-luat.md](design/data_base/02-luat.md): §2 đòi "FK đầy đủ tất cả bảng con",
còn bảng bẫy §7 đã cấm `DELETE FROM products` (dùng `is_active`). Nếu đã cấm xoá thì FK không mất gì
và chặn được `product_id` rác; nếu *cố ý* bỏ FK để snapshot tự đứng thì §2 phải ghi ngoại lệ.
Để nguyên thì session sau sẽ "sửa giúp" theo một trong hai hướng — và hai hướng cho ra hai schema
khác nhau mà không lệnh nào đỏ. Đóng ở `T-64`: chọn một, hai sổ phải khớp.

**Đóng 2026-08-12 (`T-64`) — chọn hướng thêm FK**: `fk_items_product` (RESTRICT mặc định,
không CASCADE) trong [000005_order_constraints.up.sql](code/be/migrations/000005_order_constraints.up.sql).
Lý do: §7 đã cấm `DELETE FROM products` (ngừng bán = `is_active`), nên FK không cản nghiệp vụ nào,
chỉ chặn `product_id` rác — luật §2 "FK đầy đủ" giữ nguyên, hai sổ khớp mà không cần ghi ngoại lệ.
Kiểm chứng: INSERT `product_id=99999` trả `ERROR 1452 … CONSTRAINT 'fk_items_product'`;
`.down.sql` gỡ cả FK lẫn index MySQL tự sinh cùng tên (đếm `information_schema.STATISTICS` sau
down ra 0).

---

## F-69

**Mệnh đề đang sai.** Từ 2026-08-18 mỗi lane có sổ task + sổ finding riêng ([CLAUDE.md §2](CLAUDE.md)),
lane BA là lane đầu tiên tách ([design/BA/finding_BA.md](design/BA/finding_BA.md), 1 dòng `F-BA-01`).
Nhưng [scripts/status.sh:92](scripts/status.sh) vẫn là `bang=$(grep '^| \[F-' finding.md)` — **một file,
đóng cứng**. Và [Makefile:6](Makefile) khai `finding.md` là *"sổ finding duy nhất của repo"*, câu đó nay sai.

**Vì sao là finding chứ không phải task.** Phép thử [§7](CLAUDE.md): chạy hết [task.md](task.md) +
[step.md](step.md) y như nó viết — dòng này vẫn còn, vì không dòng task nào nói tới `status.sh`. Nó
**đang** sai ngay bây giờ: chạy `make status` lúc này ra một con số finding **thiếu**, mà không có gì báo.

**Hỏng thành cái gì.** Đây đúng hình dạng [F-13](#f-13): con số trong tài liệu hỏng sớm nhất và hỏng
**im lặng**. Khác chỗ này còn tệ hơn — số không nằm trong tài liệu mà nằm trong **lệnh được dựng ra để
thay tài liệu**. Session sau chạy `make status`, thấy tổng finding, tin là đã thấy hết, và bỏ sót đúng
những dòng của lane vừa tách. Càng tách thêm lane thì sai số càng lớn, và không bao giờ đỏ.

**Đóng đúng.** `scripts/status.sh` gom mọi sổ (`finding.md` + `design/*/finding_*.md`), in tách theo lane
**và** một dòng tổng; đối chiếu với lệnh đếm tay dưới đây phải bằng nhau. Sửa luôn dòng khai ở `Makefile:6`
trong cùng commit ([§10](CLAUDE.md)):

```bash
# đếm tay — số này phải khớp tổng của make status
{ grep -h '^| \[F-' finding.md; grep -h '^| \[F-[A-Z]*-' design/*/finding_*.md 2>/dev/null; } | wc -l
```

**Bẫy.** `scripts/` và `Makefile` thuộc lane **DEVOPS**. Session tách sổ (lane BA/NON-CODE) **không được
sửa hộ** — đó đúng là cách `git add -A` nuốt file người khác ([§2.4](CLAUDE.md), khuôn [F-50](#f-50)/[F-52](#f-52)/[F-57](#f-57)).
Vì thế finding này mở ngay lúc tạo ra nguyên nhân, thay vì để lane DEVOPS tự phát hiện sau.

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
**🟠 Chưa có `code/be/api/openapi.yaml`** *(S3)*

[design/frontend/02-luat.md](design/frontend/02-luat.md) muốn FE sinh type từ spec, không gõ tay. Chưa có spec thì
FE sẽ gõ tay và lệch BE — lỗi tích hợp phổ biến nhất. Viết tay spec cho ~25 endpoint, kèm quy tắc:
**đổi shape response mà không sửa `openapi.yaml` = PR bị từ chối.**

### F-21
**🟡 Chưa có rate limit và `request_id`** *(S3)*

`POST /t/:token/orders` cần giới hạn theo token bàn (vd 5 đơn / 5 phút / bàn) chống spam;
`/staff/login` cần giới hạn chống brute force PIN 4 số. Log hiện là plaintext không có `request_id`
([main.go:120](code/be/cmd/server/main.go#L120)) → không truy được một request qua nhiều dòng log khi quán đang cháy.

---

## D. DevOps

### F-22
**🔴 Repo có `.git` nhưng 0 commit** *(S3 · S4 kiểm lại · S5 đóng 2026-08-10 · vế remote đóng nốt 2026-08-12)*

Trạng thái cũ: file đã `git add` nhưng chưa commit lần nào — không có lịch sử, không revert được,
không CI được, một lệnh xoá nhầm là mất sạch.

**Kiểm chứng lúc đóng** (`git log --all --oneline`, `git ls-tree -r --name-only HEAD | wc -l`):

| Commit | Nội dung | Số file trong cây |
|---|---|---|
| `b5a7e21` | `sdfg` — commit gốc, toàn bộ repo | 37 |
| `c30b193` | `docs: đưa task.md + finding.md vào git, đóng F-01` | 39 |

Con số 37 file mà [task.md](task.md) ghi ở dòng F-01 **khớp với cây thật của `b5a7e21`** — claim đó
kiểm chứng được, không phải ghi ước lượng.

**Ba việc còn lại, không chặn ai nhưng đừng quên:**

1. Commit gốc có message `sdfg`. **Không rewrite** — đó là gốc lịch sử, sửa nó đổi mọi SHA phía sau
   và làm hỏng mọi tham chiếu SHA trong tài liệu. Bù lại bằng kỷ luật message từ commit thứ ba trở đi.
2. ~~Chưa có remote~~ ✅ **ĐÓNG NỐT 2026-08-12** — đã push thật, rủi ro gốc *"mọi commit nằm trên một
   ổ cứng"* hết. Đo lại (không phải lời khai):

   ```bash
   git ls-remote --heads origin      # → 8225e1a9f8...  refs/heads/main
   git rev-parse main origin/main    # → hai dòng cùng 8225e1a9f8...
   ```

   403 lúc push đầu **không phải** lỗi git: keychain `osxkeychain` trả token của tài khoản khác
   (`banhcuonbathanh`, `username=109460697`) trong khi remote là `pythongdev/banh_cuon_web`. Commit
   mang tên đúng nên nhìn tưởng ổn — **tên commit và tên xác thực là hai thứ khác nhau**. Sửa bằng
   `gh auth login` đúng tài khoản. Ai kẹt lại như vậy: đo bằng
   `printf 'protocol=https\nhost=github.com\n\n' | git credential fill`, đừng đoán.

   Còn lệch một vế đã chốt: remote đang **public**, không phải riêng tư như `T-06` khai ⇒ [F-56](#f-56).
3. Chưa có `.gitattributes`, chưa có quy ước nhánh. Chỉ cần khi có người thứ hai vào repo.

> Bài học giữ lại: F-22 được ghi 🔴 MỞ trong chính file này *trong khi* [task.md](task.md) đã ghi
> nó đóng ở `b5a7e21`. Hai sổ theo dõi cùng một sự việc thì sổ nào cũng có lúc sai — đó là lý do
> hai sổ đã gộp làm một, xem [Đã gộp về một sổ](#-đã-gộp-về-một-sổ-2026-08-10).

### F-23
**🟠 Chưa có `Makefile`** *(S3 · S5 đóng 2026-08-10)*

[quality/README.md](quality/README.md) đặt `make check` làm **cổng chất lượng duy nhất** — mà file đó không tồn tại.
Tiêu chuẩn chưa thực thi được thì chưa tính là có.

**Đã đóng bằng** [Makefile](Makefile) ở gốc repo: `check = go build ./... → go vet ./... → go test ./... -race`,
`make help` liệt kê 14 target. Kiểm chứng: `make check` chạy xanh (`ok banhcuon/internal/menu`,
`ok banhcuon/internal/store`).

**Chưa gồm ba bước sẽ gắn thêm vào `check`**, mỗi bước đi kèm một task trong [task.md](task.md):
`lint` ([F-24](#f-24), T-03) · `db-test` ([F-26](#f-26), T-05) · `test-fe` ([F-30](#f-30), T-23).
Target `up`/`down`/`logs`/`ps` đã nhúng sẵn `--env-file .env` nên ai dùng `make up` không dính [F-14](#f-14).

### F-24
**🟠 Chưa có `.golangci.yml`, chưa lint lần nào**

*Nguồn: S3 phát hiện · S8 vá và nghiệm thu 2026-08-11 (T-03).*

Code đã có sẵn `//nolint:errcheck` viết chờ linter mà linter chưa chạy bao giờ. Chạy lần đầu lúc code còn ít
là rẻ nhất. Bộ linter tối thiểu: `errcheck`, `govet`, `staticcheck`, `gosec`, `sqlclosecheck`,
`rowserrcheck`, `bodyclose`, `contextcheck` — `errcheck` một mình bắt hết chỗ bỏ quên `err`, mà một `err`
bị bỏ quên trong transaction nghĩa là commit một transaction đã hỏng.

**Đã đóng bằng:**
1. [code/be/.golangci.yml](code/be/.golangci.yml) — đủ 10 linter trên, `errcheck` bật `check-type-assertions`
   + `check-blank`. Đặt ở `code/be/` chứ không phải gốc repo, đúng như [design/backend/02-luat §1](design/backend/02-luat.md)
   chỉ định (nhưng **schema v2**, không phải v1 như bản chép trong thước — [F-34](#f-34)).
2. [Makefile](Makefile): `check = build → vet → lint → test`. `lint` tự tìm binary ở
   `$(go env GOPATH)/bin` vì `go install` bỏ nó ở chỗ không nằm trong `PATH` — chỉ dựa vào `PATH`
   thì `make check` đỏ ngay trên máy vừa cài xong.
3. Bảy cảnh báo lần chạy đầu, **tất cả** là `err` bị bỏ quên ở `Close()`:
   `cmd/server/main.go` 2 chỗ, `internal/store/store.go` 5 chỗ. `db.Close()` lúc tắt máy nay
   **ghi log** nếu lỗi (đóng lỗi thường nghĩa là còn transaction chưa kết thúc); 6 chỗ
   `defer rows.Close()` để `//nolint:errcheck` kèm lý do — `Close` trả đúng lỗi mà `rows.Err()`
   ngay dưới đã bắt.

**Bẫy đã trả giá ngay trong lần chạy đầu:** golangci-lint mặc định cắt còn **3 lần cho mỗi loại
cảnh báo** (`max-same-issues`), nên lần chạy đầu báo 5 chỗ `rows.Close` trong khi thật ra có 6 —
[store.go:324](code/be/internal/store/store.go) bị giấu. "Sửa hết cảnh báo" dựa trên một báo cáo bị cắt
là lời nói dối. Config đã tắt cả `max-same-issues` lẫn `max-issues-per-linter`.

**Kiểm chứng:** `make lint` — 7 issues trên commit `d02035e`, `0 issues.` trên `783bbe2`;
`make check` EXIT=0.

### F-25
**🟠 Chưa có CI** *(S3 · **VẪN MỞ**, hết bị chặn 2026-08-12)* — không có gì chặn code hỏng vào nhánh chính. CI phải gọi đúng `make check`: một chỗ định nghĩa, hai nơi dùng.

**Đo lại 2026-08-12 — hai vế tách hẳn ra, đừng gộp:**

| Vế | Trạng thái đo được | Lệnh |
|---|---|---|
| Chỗ để CI chạy | ✅ **có rồi** — remote mang `main` thật | `git ls-remote --heads origin \| grep -c main` → `1` |
| CI | ❌ **chưa có gì** — thư mục còn không tồn tại | `ls .github/workflows/` → *No such file or directory* |

Nghĩa là: vế *"còn bị chặn bởi **chưa có remote** của [F-22](#f-22)"* mà dòng bảng của finding này
ghi từ S3 **đã hết hiệu lực** — `T-06` chạy được ngay, không chờ ai. Nhưng **finding này không đóng
theo**: đóng nó cần workflow thật + **1 lần chạy xanh trên remote**, và hiện chưa có dòng YAML nào.
Có chỗ để chạy ≠ đã chạy — đúng cái bẫy [F-55](#f-55) đã cảnh báo cho [F-22](#f-22), lần này rơi vào
finding kế bên.

**Đóng đúng** (`T-06`, lane DEVOPS) — hai lệnh, phải xanh cả hai:

```bash
grep -n 'make check' .github/workflows/*.yml   # workflow GỌI LẠI make, không chép lệnh sang YAML (§2.1)
gh run list --limit 1                          # → 1 dòng completed/success trên main
```

⚠️ Trước khi bật CI: repo đang **public** ⇒ log của mọi lần chạy công khai theo. Xem [F-56](#f-56).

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

### F-48

Phát hiện 2026-08-12, cùng session [F-45](#f-45)–[F-47](#f-47) — bẫy nằm ở mối nối DB → API → FE.

Luật scope: "Lượng nhân" hiện khi nhân **≠ Chay**, tức với cả `thit` lẫn `thit_mocnhi`. Nhưng
`product_option_groups.depends_on_option_id` chỉ trỏ được **một** option — seed trỏ vào `thit`.
Luật thật nằm ở [groupApplicable()](code/be/internal/menu/pricing.go#L171), comment ngay trên hàm
tự khai đúng hạn chế này.

Bẫy: FE đọc `depends_on_option_id` từ API để ẩn/hiện là cách hiểu "tự nhiên" nhất — và nó ẩn nhầm
"Lượng nhân" khi khách chọn Thịt + mộc nhĩ. Không lệnh nào đỏ: BE chỉ **từ chối option thừa**
([F-31](#f-31)), không ai bắt lỗi **option bị giấu** — khách đơn giản là không gọi được "nhiều nhân",
quán thu thiếu 1.000đ (món lẻ) tới 4.000đ (combo) mỗi suất, im lặng.

Đóng: hợp đồng [F-20](#f-20) phải mang luật hiển thị (server tính sẵn cờ áp dụng, hoặc spec ghi
thành quy tắc), và test FE: chọn Thịt + mộc nhĩ → hàng Lượng nhân **vẫn hiện**. Đóng ở `T-65`.

### F-49

Phát hiện 2026-08-12 khi chấm ngưỡng `F-44` (`T-63`) trên transcript session `T-64` (`265479a`).

§1 bắt *"mở lời bằng một dòng khai báo"* với hai người đọc: owner chặn được định tuyến sai ngay
dòng đầu, và người chấm từ ngoài biết session đã nạp gói nào. Session `T-64` định tuyến **đúng về
hành vi** (gói đúng, thứ tự đúng — xem mục [F-44](#f-44)) nhưng **không khai**: mở lời viết
*"trước khi khai lane"* rồi đi thẳng vào việc. Không lệnh nào đỏ — dòng khai là nghi thức tự giác,
cùng họ luật-có-sẵn-không-ai-kiểm với [F-42](#f-42), và chỉ lộ khi có người chấm từ ngoài.

Cái giá cụ thể, đã trả: thiếu dòng khai làm phép đo [F-44](#f-44) mất chỉ báo, phải đo lại (`T-66`).
Dò bất cứ session nào: `grep -c '"text": *"Lane:' <transcript>.jsonl` — 0 là thiếu
(bản đầu của lệnh thiếu ` *` nên báo 0 giả trên transcript có khai — sửa 2026-08-12 khi chấm `T-66`).

Điểm dữ liệu 2026-08-12 (`T-66`): session `ef5cd31b-*` **có khai** — trước mọi tool call, đủ gói,
xem mục [F-44](#f-44). Chuỗi đếm về đích "10 session liền": 1. `T-64` trước đó vẫn là ca thiếu.

Đóng: một cơ chế **đỏ được** khi session thiếu dòng khai, rồi 10 session liền không ca nào thiếu.
Vế cơ chế nằm cùng chỗ với `T-57` ([F-42](#f-42)); `T-57` không phủ được thì tách task riêng.

---

### F-50

Mở 2026-08-12 bởi `T-67` (dời thiết kế + luật BE về `design/backend/`), **biết trước từ lúc nhận
task** — NON-CODE cố ý không sửa vì mọi dòng dưới là file hoặc việc của lane khác (§2.4, vết xe [F-43](#f-43)).

`make status` mục *KIỂM TRA LỜI KHAI* ngay sau commit `T-67`, phần thuộc finding này:

```
⛔ code/be/AGENTS.md              →  ../quality/02-backend.md      (KHÔNG TỒN TẠI)   — lane BE, T-68
⛔ status/02-backend.md      →  ../quality/02-backend.md      (KHÔNG TỒN TẠI)   — lane BE, T-68
⛔ design/backend/02-luat.md →  03-hien-trang.md, 04-yeu-cau.md (KHÔNG TỒN TẠI) — lane BE, T-68
```

`01-thiet-ke.md` cũng đặt trước 2 link `03/04` đó theo khuôn `design/data_base/` — cùng vế `T-68`
(tạo file, không phải sửa link). Chưa đỏ nhưng cùng họ:
[design/data_base/03-hien-trang.md:52](design/data_base/03-hien-trang.md#L52) đang trỏ
[status/02-backend.md](status/02-backend.md) — còn sống hôm nay, sẽ gãy khi `T-68` dời hiện trạng BE
về `design/backend/03-hien-trang.md`. Lane DB sửa — `T-69`, cần `T-68` xong trước.

Hai dòng ⛔ của `project_preparation/project_issue.md` **không thuộc finding này**: gãy từ trước
(file không đổi từ `c61765e`, 2026-08-11) và là tài liệu nguồn đã chốt giữ nguyên trạng.

Lệnh đọc lại: `make status 2>&1 | grep '⛔'` — đối chiếu với danh sách trên.

**Phần BE: xong 2026-08-12** (`T-68`). Cả 3 dòng ⛔ trên, cộng 3 dòng `01-thiet-ke.md`/`02-luat.md`
trỏ trước tới `03`/`04`, đều hết — hai file đã tạo bằng `git mv` (`status/02-backend.md` →
`03-hien-trang.md`, `code/be/AGENTS.md` → `04-yeu-cau.md`). **Phần DB còn nguyên**: đúng một dòng
[design/data_base/03-hien-trang.md:52](design/data_base/03-hien-trang.md#L52), giờ đã gãy thật —
`T-69`, lane DB. Đợt dời này đẻ thêm [F-52](#f-52) (con trỏ lane NON-CODE), cùng cơ chế.

**Phần DB: xong 2026-08-12** (`T-69`) ⇒ **finding đóng**. Dòng 52 giờ trỏ
[../backend/03-hien-trang.md](design/backend/03-hien-trang.md); chữ hiện của link đổi theo tên file
mới, vì `02-backend.md` không còn tồn tại. `make status` mục *KIỂM TRA LỜI KHAI* trước sửa có
`⛔ design/data_base/03-hien-trang.md → ../../status/02-backend.md`, sau sửa hết dòng đó.
7 dòng ⛔ còn lại **không thuộc finding này**: 5 dòng lane NON-CODE là [F-52](#f-52) (`T-71`),
2 dòng `project_preparation/project_issue.md` gãy từ `c61765e` và giữ nguyên trạng.

Lệnh đọc lại: `make status 2>&1 | grep -c 'design/data_base/03-hien-trang.md.*KHÔNG TỒN TẠI'` → `0`.

---

### F-51

Mở 2026-08-12 trong `T-67`. Không phải phát hiện mới của đợt dời BE — đây là **sót lại của `T-61`**
(dời DB, `178dc9a`): ba chỗ vẫn trỏ `step.md` như thể Bước 2/Bước 3 còn ruột ở đó.

| Chỗ | Đang ghi | Phải thành |
|---|---|---|
| [task.md:110](task.md#L110) `T-38` *Bẫy* + *Đầu ra* | ghi 3 quyết định thiết kế vào `step.md` | [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md) — nhà mới của thiết kế BE |
| [task.md:132](task.md#L132) `T-21` *Nạp* | `step.md §2.3` | [design/data_base/01-thiet-ke.md](design/data_base/01-thiet-ke.md) §2.3 — dời từ `T-61` |
| [CLAUDE.md:32](CLAUDE.md#L32) §1 luật 3 | `step.md` **(1.330 dòng)** | bỏ hẳn số — số đó đã chết từ `T-61`, và số trong tài liệu hỏng sớm nhất ([F-13](#f-13), §10). Đếm bằng `wc -l < step.md` |

**Vì sao thành finding chứ không sửa luôn:** `T-67` trót sửa kèm cả 3 chỗ trong `1da4623`, owner bắt
tách ⇒ commit ngay sau đã **lùi cả 3 về nguyên trạng**. §7 cấm sửa kèm, và ba dòng này không phải thứ
`T-67` làm hỏng. Bản vá không mất: `git show 1da4623 -- task.md CLAUDE.md` in ra nguyên văn.

Cùng họ [F-50](#f-50) nhưng **khác lane**: F-50 là file lane BE/DB (không được sửa hộ), F-51 nằm trọn
trong file NON-CODE sở hữu — chỉ tách ra vì kỷ luật một-commit-một-việc.

**Đóng bằng** (`T-70`, lane NON-CODE), ba lệnh đọc lại — không dùng số dòng vì chúng trôi:

```bash
sed -n '/^| \*\*T-38\*\*/p' task.md | grep -c 'design/backend/01-thiet-ke.md'    # = 2
sed -n '/^| \*\*T-21\*\*/p' task.md | grep -c 'design/data_base/01-thiet-ke.md'  # = 1
grep -c '1\.330' CLAUDE.md                                                        # = 0
```

---

### F-52

Mở 2026-08-12 bởi `T-68`, **cùng cơ chế với [F-50](#f-50)** và cùng cách xử: đợt dời làm gãy con
trỏ ở file lane khác, lane đang mở **không sửa hộ** (§2.4).

`make status` mục *KIỂM TRA LỜI KHAI* ngay sau commit `T-68`, phần thuộc finding này:

```
⛔ finding.md        →  code/be/AGENTS.md            (KHÔNG TỒN TẠI)
⛔ finding.md        →  status/02-backend.md    (KHÔNG TỒN TẠI)
⛔ status/README.md  →  02-backend.md           (KHÔNG TỒN TẠI)
⛔ step.md           →  status/02-backend.md    (KHÔNG TỒN TẠI)
⛔ task.md           →  status/02-backend.md    (KHÔNG TỒN TẠI)
```

Năm dòng, không phải sáu: `task.md → code/be/AGENTS.md` tự hết vì `T-68` phải viết lại đúng ba dòng
task `T-59`/`T-62`/`T-68` để ghi sổ (§4), và ba dòng đó chính là nơi trỏ tới `code/be/AGENTS.md`.

Nhà mới cho cả hai: `status/02-backend.md` → [design/backend/03-hien-trang.md](design/backend/03-hien-trang.md) ·
`code/be/AGENTS.md` → [design/backend/04-yeu-cau.md](design/backend/04-yeu-cau.md).

`T-68` **có** sửa hai dòng thuộc `CLAUDE.md` — owner chỉ định thẳng trong prompt, đúng cột *Nạp
đúng gói này* của dòng BE — và các dòng `finding.md`/`task.md` thuộc chính `F-40`/`F-43`/`T-59`/`T-62`,
là sổ mà §4 buộc session phải ghi. Phần còn lại để nguyên: `status/README.md` là ảnh chụp lane khác
(và [status/](status/README.md) giờ **không còn** file BE nào — người dọn cần quyết định luôn dòng
mục lục đó), `step.md` là tài liệu NON-CODE.

**Không thuộc finding này:** 2 dòng `project_preparation/project_issue.md` — gãy từ `c61765e`
(2026-08-11), tài liệu nguồn đã chốt giữ nguyên trạng; và dòng lane DB đã ghi ở [F-50](#f-50).

**Đóng bằng** (`T-71`, lane NON-CODE):

```bash
make status 2>&1 | grep -E 'finding\.md|task\.md|step\.md|status/README\.md' | grep '⛔'   # → rỗng
```

---

### F-53

Mở 2026-08-12 bởi `T-68`, khi `T-59` bỏ hết số phiên bản khỏi tài liệu mà mục *LỆCH PHIÊN BẢN*
**vẫn ⛔**. Phép đo ở [scripts/status.sh:132-140](scripts/status.sh#L132-L140) là:

```bash
grep -rnoE 'Go 1\.[0-9]+' --include='*.md' . | grep -v "Go $gover"
```

Nó quét **mọi** `.md`, kể cả `finding.md` — nơi [F-40](#f-40) và [F-41](#f-41) **bắt buộc** phải
trích nguyên chuỗi phiên bản sai để ghi lại chuyện đã xảy ra. Tức phép đo coi *bằng chứng lịch sử*
là *lời khai hiện tại*, nên với repo có sổ finding tử tế thì nó **không bao giờ ra `✅`** — và một
biên nhận không bao giờ xanh thì không ai còn đọc nó nữa.

Cùng họ [F-41](#f-41) nhưng ngược chiều: F-41 nói biên nhận dạng allowlist **bỏ sót** cái sai;
F-53 nói biên nhận derive-từ-nguồn **báo nhầm** cái đúng. Cả hai làm biên nhận mất giá trị.

**Đóng bằng** (`T-72`, lane DEVOPS) — phải chứng minh cả hai chiều, không chỉ chiều xanh:

```bash
# chiều xanh: tài liệu sạch → ✅
make status 2>&1 | grep -A2 'LỆCH PHIÊN BẢN'
# chiều đỏ: cố ý ghi sai 1 dòng trong design/backend/03-hien-trang.md → vẫn bắt được
```

**Bẫy:** loại trừ trọn `finding.md` khỏi phép quét là mở đúng cánh cửa mà [F-01](#f-01) đi qua —
lời khai sai nấp được trong file bị loại. Loại theo **khối trích dẫn** (``` hoặc dòng bắt đầu
bằng `#`/`>` trong mục finding), không theo tên file.

---

### F-54

Mở 2026-08-12 bởi `T-68`, thấy khi dời `code/be/AGENTS.md` → `design/backend/04-yeu-cau.md`.
Mục *Biên nhận của lane này* trong file đó khai:

```bash
make check                  # build → vet → test -race, chạy từ gốc repo
```

kèm câu *"`lint` chưa nằm trong `check` — đó là `T-03`"*. Cả hai đều sai so với code:

```bash
sed -n '29p' Makefile        # → check: build vet lint test
```

`T-03` đã bật lint từ 2026-08-11 và [F-24](#f-24) đã ✅ ĐÓNG — [03-hien-trang.md](design/backend/03-hien-trang.md)
ghi đúng chuyện đó. Chỉ gói làm việc của lane còn giữ chữ cũ, tức **file mà mọi session BE nạp
đầu tiên đang khai sai về chính cổng kiểm tra của mình**. Code thắng (§2.2).

**Vì sao thành finding chứ không sửa luôn:** `T-68` đang dời nhà, §7 cấm sửa kèm, và commit trước
(`61fc2cb`) vừa phải lùi 3 chỗ sửa kèm đúng vì lý do này ([F-51](#f-51)).

**Đóng bằng** (`T-73`, lane BE) — dán hai output cạnh nhau, cùng một chuỗi bước:

```bash
make -n check | head -5
sed -n '/^## Biên nhận của lane này/,/^```$/p' design/backend/04-yeu-cau.md
```

---

### F-55

Đo được 2026-08-12 trong `T-68`, khi truy nguyên commit lạ ở [ca 6 của F-42](#f-42):

```bash
git remote -v                    # → origin  https://github.com/pythongdev/banh_cuon_web.git
git ls-remote --heads origin     # → RỖNG — remote tồn tại nhưng chưa có branch nào
git status -sb | head -1         # → ## main   (không upstream; đầu session còn là master)
```

Bốn chỗ vẫn khai ngược lại, đều viết từ thời chưa có remote:

| Chỗ | Đang khai |
|---|---|
| [CLAUDE.md:151](CLAUDE.md#L151) §11 | *"Repo **chưa có remote** (`F-22` còn nợ, `F-25`)"* |
| [status/04-devops.md:20](status/04-devops.md#L20) | *"⚠️ **Chưa có remote.** Cả 7 commit nằm trên đúng một ổ cứng"* |
| [mục F-22](#f-22) | *"Chưa có remote. Repo nằm đúng một chỗ trên máy này"* |
| [task.md:62](task.md#L62) `T-01` | *"Còn nợ: **chưa có remote**"* |

**Nửa đúng nửa sai, và nửa sai nguy hiểm hơn:** `origin` đã có ⇒ vế *"bị chặn bởi chưa có remote"*
của [F-25](#f-25) hết hiệu lực, `T-06` chạy được ngay. Nhưng remote **rỗng** ⇒ rủi ro gốc của
[F-22](#f-22) (mọi commit nằm trên một ổ cứng) **y nguyên**. Sửa 4 dòng thành *"đã có remote"* là
đổi một lời khai sai lấy một lời khai sai nguy hiểm hơn.

`make status` không dính lỗi này — nó derive `remote` thẳng từ `git remote`
([scripts/status.sh:47-49](scripts/status.sh#L47-L49)) nên đã in `origin` từ lần chạy đầu sau đó.
Đúng bài học [F-41](#f-41): chỗ nào derive từ nguồn thật thì chỗ đó không trôi.

**Đóng bằng** (`T-06`, lane DEVOPS) — cùng lúc push thật, để 4 dòng chỉ phải sửa một lần:

```bash
git ls-remote --heads origin | grep -c main    # ≥ 1
grep -rn 'chưa có remote' --include='*.md' .   # → chỉ còn dòng trong mục F-42/F-55 kể lại lịch sử
```

**Cập nhật 2026-08-12 — vế thứ nhất đã xanh, còn 3/4 dòng chữ.** `git ls-remote --heads origin` ra
`8225e1a refs/heads/main` ⇒ remote hết rỗng, [F-22](#f-22) đóng nốt. Đã sửa **1** trong 4 dòng
([mục F-22](#f-22), cùng lane NON-CODE với file này). Ba dòng còn lại nằm ở lane khác nên **không
sửa kèm** (§2.4, §7):

| Chỗ còn khai sai | Lane sở hữu | Sửa trong |
|---|---|---|
| [CLAUDE.md:151](CLAUDE.md#L151) §11 | NON-CODE | task riêng — §12 giới hạn 175 dòng, sửa CLAUDE.md không tiện tay được |
| [status/04-devops.md:20](status/04-devops.md#L20) | DEVOPS | `T-06`, cùng lúc bật CI (§8: `status/0X` lane nào lane đó tự ghi) |
| [task.md:62](task.md#L62) `T-01` | NON-CODE | task riêng |

Lời khai của 3 dòng đó nay sai **theo chiều ngược lại** với lúc mở finding: trước là *"chưa có
remote"* trong khi `origin` đã có; giờ là *"chưa có remote"* trong khi remote đã mang commit thật.
Cùng một chuỗi chữ, hai kiểu sai khác nhau — đó là lý do finding này đo bằng `git ls-remote` chứ
không đo bằng `git remote -v`.

### F-56
**🟠 Remote là repo public, trong khi `T-06` chốt "remote riêng tư"** *(2026-08-12)*

Đo được ngay sau khi push xong [F-22](#f-22):

```bash
gh api repos/pythongdev/banh_cuon_web --jq '{private, push: .permissions.push}'
# → {"private": false, "push": true}
curl -s -o /dev/null -w '%{http_code}\n' https://api.github.com/repos/pythongdev/banh_cuon_web
# → 200 khi KHÔNG đăng nhập ⇒ ai cũng đọc được
```

[task.md:68](task.md#L68) `T-06` ghi *"Đẩy repo lên remote **riêng tư** + CI"*. Repo đã tồn tại sẵn
trên GitHub trước khi `git remote add` chạy, nên bước push **không hề tạo** repo — nó chỉ đẩy vào
một repo public có sẵn. Không ai quyết đổi cả; chỉ là **chưa ai đo**, và chữ *"riêng tư"* trong
`T-06` đi qua mà không chặn gì.

**Chưa lộ secret — đã kiểm, không phải đoán:**

```bash
git ls-files | grep -iE '^\.env|/\.env|secret|\.pem$|\.key$'   # → chỉ .env.example
sed -n '1,2p' .gitignore                                       # → .env / .env.local
```

Nên mức 🟠 chứ không 🔴. Nhưng `.env.example` là **bản đồ đầy đủ tên biến môi trường thật**, và khi
[F-25](#f-25) bật CI thì log mọi lần chạy cũng công khai theo — hai thứ đó cộng lại đáng một quyết
định có ý thức, không phải một mặc định trôi vào.

**Đóng bằng** — owner chọn **một** trong hai, agent không chọn hộ:

| Hướng | Việc | Đo lại |
|---|---|---|
| Giữ chốt cũ | Đổi repo sang private (**việc owner**, §11) | `gh api ... --jq .private` → `true` |
| Đổi chốt | Sửa `T-06` bỏ chữ *"riêng tư"*, ghi lý do | `grep -n 'riêng tư' task.md` → 0 hit ở `T-06` |

**Bẫy:** hướng thứ hai rẻ hơn nên dễ chọn nhầm — sửa chữ cho khớp hiện trạng là **chọn hộ owner**
một quyết định bảo mật, đúng kiểu lệch mà [F-55](#f-55) đã dạy: chữ phải chạy theo phép đo, còn
phép đo phải chạy theo ý định, không phải ngược lại.

---

### F-57

Mở 2026-08-12 bởi `T-74` (dời thiết kế + luật FE về `design/frontend/`), **biết trước từ lúc nhận
task** — cùng cơ chế [F-50](#f-50) và [F-52](#f-52): dời nhà thì con trỏ của lane khác gãy, và lane
dời **không được sửa hộ** (§2.4).

`make status` mục *KIỂM TRA LỜI KHAI* ngay sau commit `T-74`, phần thuộc finding này:

```
⛔ fe/AGENTS.md                     →  ../quality/03-frontend.md      (KHÔNG TỒN TẠI)  — lane FE, T-75
⛔ status/03-frontend.md            →  ../quality/03-frontend.md      (KHÔNG TỒN TẠI)  — lane FE, T-75  (2 hit: dòng 22, 67)
⛔ design/backend/03-hien-trang.md  →  ../../quality/03-frontend.md   (KHÔNG TỒN TẠI)  — lane BE, T-77
```

**Ba dòng nữa không đỏ nhưng cũng chết** — `status/03-frontend.md` dòng 21, 24, 49 trỏ
`step.md §4`/`§4.2`/`§4.3`. `step.md` vẫn tồn tại nên `make status` im lặng, nhưng Bước 4 ở đó giờ
chỉ còn 4 dòng con trỏ. Cùng lane FE, cùng `T-75`. Lệnh riêng cho chúng vì `make status` không thấy:

```bash
grep -n 'step\.md §4' status/03-frontend.md          # nay 3 hit, đóng đúng = 0
```

Một dòng nữa cùng họ, **lane BE**, cũng không đỏ vì là chữ thường chứ không phải link:
[design/backend/02-luat.md:262](design/backend/02-luat.md#L262) ghi `(xem 03-frontend.md)`. Gộp vào
`T-77` cho đủ một commit.

**Cố ý để nguyên, không thuộc finding này** — 5 dòng là **ghi chép lịch sử**, không phải con trỏ
sống: [project_preparation/project_issue.md](project_preparation/project_issue.md) dòng 93, 146, 192
và [finding.md](finding.md) dòng 399, 461. Cả 5 kể lại *"hồi đó từng khai gì, thật ra là gì"*. Sửa
chúng cho khớp hiện trạng là **viết lại quá khứ**, và làm hỏng đúng thứ chúng tồn tại để giữ. Cùng
lý do 2 dòng ⛔ `project_issue.md` đã được [F-50](#f-50) và [F-52](#f-52) chừa lại từ hai đợt trước.

Lệnh đọc lại (đóng đúng = cả hai ra rỗng / `0`):

```bash
make status 2>&1 | grep -c 'quality/03-frontend.md'   # nay 3, đóng đúng = 0
grep -c 'step\.md §4' status/03-frontend.md           # nay 3, đóng đúng = 0
```

**ĐÓNG 2026-08-13 bởi `T-77`** (phần BE, vế cuối). Hai dòng lane BE đã về nhà mới
[design/frontend/02-luat.md](design/frontend/02-luat.md): `03-hien-trang.md:111` từ link gãy
`../../quality/03-frontend.md` → `../frontend/02-luat.md`; `02-luat.md:262` từ chữ thường
`(xem 03-frontend.md)` → `(xem ../frontend/02-luat.md)` — dòng này nằm **trong khối ```**, nên
để dạng đường dẫn trần chứ không phải link markdown (link trong code fence không render). Đo:

```bash
make status 2>&1 | grep -c 'design/backend/.*quality/03-frontend'   # 1 → 0
grep -c '03-frontend' design/backend/02-luat.md                     # 1 → 0
make status 2>&1 | grep -c 'quality/03-frontend.md'                 # 1 → 0  (lệnh gốc ghim ở trên)
make check                                                          # EXIT=0
```

**Ghi lại cho đợt dời nhà sau:** `make status` chỉ bắt được **1 trong 2** dòng của lane BE — dòng
`02-luat.md:262` là chữ thường trong code fence, không phải link, nên vĩnh viễn im lặng. Đóng
finding này bằng riêng `make status` là bỏ sót nó. Cùng họ với 3 dòng `step.md §4.x` ghi ở trên và
với [F-62](#f-62) mà `T-77` phát hiện: **lời khai sai không có công cụ nào bắt** — chỉ `grep` đúng
chuỗi mới thấy.

**Cấm quét cả repo cho lệnh thứ hai.** `grep -rn 'step\.md §4' --include='*.md' .` ra **6** hit, vì
chính dòng bảng và mục này phải *trích* chuỗi đó để mô tả lỗi — lệnh ấy không bao giờ về 0 được.
Đúng cái bẫy [F-53](#f-53) đang mở: lời khai và bằng chứng trích dẫn bị đếm chung. Quét đúng file.

---

### F-58

Mở 2026-08-12 bởi `T-74`, cùng lúc với [F-57](#f-57) nhưng **khác loại việc**: F-57 là *sửa con trỏ*,
finding này là *tạo nốt hai file còn thiếu*. Tách ra vì hai lệnh đóng khác nhau và một trong hai
phải làm trước ([F-42](#f-42) — hai session cùng chạm một file).

`design/frontend/` sau `T-74` có đúng 2 file. Cả `01` lẫn `02` đều đặt sẵn link tới `03`/`04` theo
khuôn `design/data_base/`, nên 4 dòng ⛔:

```
⛔ design/frontend/01-thiet-ke.md  →  03-hien-trang.md   (KHÔNG TỒN TẠI)
⛔ design/frontend/01-thiet-ke.md  →  04-yeu-cau.md      (KHÔNG TỒN TẠI)
⛔ design/frontend/02-luat.md      →  03-hien-trang.md   (KHÔNG TỒN TẠI)
⛔ design/frontend/02-luat.md      →  04-yeu-cau.md      (KHÔNG TỒN TẠI)
```

Đây là **đánh đổi có ý thức, đã lặp lần thứ ba**: `T-61` để lại y hệt cho `design/data_base/`,
`T-67` để lại y hệt cho `design/backend/` ([F-50](#f-50)), và cả hai lần đều đóng gọn ở task kế
tiếp của đúng lane. Cách rẻ hơn — tạo hai file rỗng giữ chỗ — bị §2.3 cấm: file không giữ sự thật
mới nào là file điều hướng.

Nhà thật của hai sự thật đó **hôm nay vẫn còn sống**, chỉ là chưa dọn về:
[status/03-frontend.md](status/03-frontend.md) (hiện trạng) và [fe/AGENTS.md](fe/AGENTS.md) (yêu cầu
khi làm việc) — đúng cặp mà `T-68` đã `git mv` cho BE. Lane FE làm, `T-76`.

**Thứ tự bắt buộc:** `T-75` sửa con trỏ **bên trong** hai file mà `T-76` sẽ dời đi. Làm ngược hoặc
làm song song là hai session cùng chạm một file ([F-42](#f-42)).

Lệnh đọc lại: `make status 2>&1 | grep -c 'design/frontend/.*KHÔNG TỒN TẠI'` → nay `4`, đóng đúng `0`.

**✅ ĐÓNG 2026-08-12** (`T-76`, gộp một commit với `T-75`). Hai `git mv` đã chạy, lệnh ghim ở trên
ra **`0`**. Đây là **dời**, không phải chép (§2.1) — chứng minh bằng lịch sử:

```bash
git log --follow       -- design/frontend/03-hien-trang.md   # → có c61765e… (status/03-frontend.md)
git log --follow -M40% -- design/frontend/04-yeu-cau.md      # → có c61765e   (fe/AGENTS.md)
```

**`-M40%` không phải làm màu.** `04-yeu-cau.md` bị viết lại quá nửa trong cùng commit dời (header +
trọn mục *Biên nhận*, xem [F-59](#f-59)), nên ngưỡng rename mặc định **50%** của `--follow` **không
nhận ra** — `git log --follow -- design/frontend/04-yeu-cau.md` chỉ ra đúng 1 commit. Ai đọc lại
bằng lệnh trần sẽ tưởng file này được **tạo mới** và kết luận `T-76` đã **chép** rồi xoá bản cũ.
Bài học chung cho ba đợt dời nhà còn lại: **dời và viết lại trong cùng một commit thì phải ghi kèm
ngưỡng `-M`**, không thì chính bằng chứng "đã dời" biến mất.

**`fe/` biến mất khỏi repo là kết quả mong muốn, không phải sự cố.** `AGENTS.md` là file duy nhất
git còn track trong đó; dời nó đi thì `git ls-files fe/` ra `0` và clone sạch không có thư mục `fe/`
nữa (trên đĩa máy này còn lại một thư mục rỗng — git không track thư mục). `T-23` dựng lại bằng
`create-next-app`. Cùng quyết định [F-44](#f-44) đã chốt cho `code/be/migrations/`: lối vào lane không
nằm ở một `AGENTS.md` cắm sẵn trong thư mục code, nó nằm ở [CLAUDE.md §1](CLAUDE.md).

Đợt dời này đẻ ra hai finding, **khác loại nhau nên tách**: [F-59](#f-59) (lane FE không có biên
nhận chạy được — đã đúng từ trước, `T-76` chỉ là session đầu tiên **buộc phải trả giá** và ghi ra)
và [F-60](#f-60) (con trỏ lane khác gãy theo — cùng cơ chế [F-52](#f-52)/[F-57](#f-57)).

---

### F-59

Mở 2026-08-12 bởi `T-76`. Đây **không phải lỗi mới sinh ra hôm nay** — nó đúng từ ngày `fe/` còn
rỗng, chỉ là chưa session nào ghi ra. `T-76` là session lane FE đầu tiên phải đánh ✅ mà không có
lệnh nào chạy được, nên trả giá và ghi.

[CLAUDE.md §1](CLAUDE.md) dòng lane **FE** khai biên nhận: `npm run build` + `tsc --noEmit`
(`make test-fe` gắn ở `T-23`). Đo hôm nay, cả ba đều không chạy:

```
$ make -n test-fe
make: *** No rule to make target `test-fe'.  Stop.

$ cd fe && npm run build
npm error code ENOENT
npm error path .../fe/package.json

$ cd fe && npx --no-install tsc --noEmit
This is not the tsc command you are looking for      # không có node_modules
```

Gốc: `git ls-files fe/ | wc -l` → **`0`** ([F-30](#f-30)). Không `package.json`, không
`tsconfig.json`, không `node_modules` ⇒ **không có gì để build và không có gì để typecheck.**

**Vì sao 🟠 chứ không 🟡:** nó chặn [CLAUDE.md §4](CLAUDE.md) cho **mọi** task lane FE, không phải
một task. §4 đòi ba thứ mới được ✅, thứ nhất là *"biên nhận lane chạy thật + output"*. Lane FE
hôm nay không thể có thứ đó ⇒ hoặc không task FE nào đóng được, hoặc ai đó đánh ✅ bằng lời khai —
và lời khai đội lốt biên nhận đúng là thứ [F-40](#f-40) và [F-53](#f-53) đã trả giá hai lần.

**Cách xử tạm — vay biên nhận, có khai:** tới khi `T-23` xong, task lane FE dùng **lệnh đọc lại**
của lane NON-CODE ([CLAUDE.md §8](CLAUDE.md)): `grep` ra đúng số hit đã khai, `git log --follow`,
`make status`. Ràng buộc kèm theo, không được bỏ: **dòng task phải ghi rõ đây là biên nhận vay**,
kèm lý do (`F-59`). `T-76` làm mẫu ở [task.md](task.md). Chữ này đã ghi vào
[design/frontend/04-yeu-cau.md](design/frontend/04-yeu-cau.md) mục *Biên nhận của lane này*, để
session FE sau nạp gói của mình là gặp ngay, không phải tự phát hiện lại.

**Đóng đúng:** `T-23` dựng `fe/` (`create-next-app` + `tsconfig` strict) và gắn `make test-fe` vào
[Makefile](Makefile); đóng khi `make test-fe` **chạy thật và xanh**, dán output. Lúc đó §1 không
cần sửa chữ — chữ ở đó sẽ đúng vì lệnh đã chạy được, chứ không phải vì ai sửa nó.

**Bẫy:** đừng đóng bằng cách viết lại §1 cho khớp hiện trạng (vd đổi biên nhận FE thành `grep`).
Đó là sửa chữ cho khớp phép đo sai chiều — [F-55](#f-55) đã dạy chiều đúng. Biên nhận FE **phải**
là compiler; thứ thiếu là `fe/`, không phải là câu chữ trong §1.

---

### F-60

Mở 2026-08-12 bởi `T-76`, **lần thứ tư của đúng một cơ chế**: [F-50](#f-50) (`T-67`, nhà DB),
[F-52](#f-52) (`T-68`, nhà BE), [F-57](#f-57) (`T-74`, thiết kế+luật FE), nay là hiện trạng+yêu cầu
FE. Dời nhà thì con trỏ của lane khác gãy, và lane dời **không được sửa hộ** (§2.4).

`make status` mục *KIỂM TRA LỜI KHAI* ngay sau commit `T-76`, phần thuộc finding này:

```
⛔ CLAUDE.md         →  fe/AGENTS.md              (KHÔNG TỒN TẠI)   ← §1 dòng lane FE, gói nạp
⛔ status/README.md  →  03-frontend.md            (KHÔNG TỒN TẠI)   ← bảng mục lục status/
⛔ step.md           →  status/03-frontend.md     (KHÔNG TỒN TẠI)
⛔ task.md           →  fe/AGENTS.md              (KHÔNG TỒN TẠI)   ← T-75
⛔ task.md           →  status/03-frontend.md     (KHÔNG TỒN TẠI)   ← T-75, T-76, T-23
```

Nhà mới: `fe/AGENTS.md` → [design/frontend/04-yeu-cau.md](design/frontend/04-yeu-cau.md) ·
`status/03-frontend.md` → [design/frontend/03-hien-trang.md](design/frontend/03-hien-trang.md).

**Dòng nặng nhất là `CLAUDE.md` §1**, không phải vì nó đỏ mà vì nó là *gói nạp* của lane FE: session
FE nào đọc §1 cũng bị dẫn tới một file không còn tồn tại, tức **lối vào lane FE đang gãy**. Cùng ca
[F-44](#f-44) đã xử cho lane DB sau `T-61` và chốt ở `T-63`.

**Một dòng nữa cùng họ, không đỏ:** [finding.md](finding.md) dòng của [F-30](#f-30) (cột *Nạp*) trỏ
`fe/AGENTS.md`. Nó **sống** — session mở F-30 sẽ nạp nhầm — nên thuộc finding này, sửa cùng `T-78`.

**Cố ý để nguyên, KHÔNG thuộc finding này** — là **sử liệu**, không phải con trỏ sống: đoạn trong
mục [F-58](#f-58) ở trên kể *"nhà thật của hai sự thật đó hôm nay vẫn còn sống, chỉ là chưa dọn về"*,
trỏ cả `status/03-frontend.md` lẫn `fe/AGENTS.md`. Sửa nó là viết lại quá khứ và làm hỏng đúng thứ
nó tồn tại để giữ — cùng lý do 5 dòng `project_issue.md` được [F-57](#f-57) chừa lại. **Hệ quả phải
biết trước:** `make status` **vẫn còn 2 dòng ⛔ `finding.md`** sau khi F-60 đóng xong. Vì vậy lệnh
đọc lại dưới đây **quét theo tên file**, không đếm tổng — đếm tổng là rơi đúng bẫy [F-53](#f-53).

Lệnh đọc lại (đóng đúng = cả hai ra `0`):

```bash
make status 2>&1 | grep -E '⛔ (CLAUDE|status/README|step|task)\.md' \
                 | grep -cE 'fe/AGENTS|03-frontend'      # nay 5, đóng đúng = 0
grep '^| \[F-30\]' finding.md | grep -c 'fe/AGENTS\.md'  # nay 1, đóng đúng = 0
```

✅ **ĐÓNG 2026-08-13** (`T-78`, một commit). Cả hai lệnh trên: **`5`→`0`** và **`1`→`0`**.
Sáu con trỏ đã sửa: `CLAUDE.md` §1 dòng lane FE (nay theo đúng khuôn BE/DB: `04-yeu-cau.md` đầy
đủ + `[02-luat]` rút gọn) · `status/README.md` dòng FE (đổi sang khuôn **↗** mà dòng DB đã dùng) ·
`step.md:221` · `task.md` 3 dòng · `finding.md` dòng [F-30](#f-30) cột *Nạp*.
**Hai dòng ⛔ `finding.md` còn lại là ĐÚNG như dự báo ở trên** — đoạn sử liệu trong mục
[F-58](#f-58); đóng theo tổng số dòng ⛔ là rơi bẫy [F-53](#f-53).
Ba dòng `task.md` chia hai loại, và đây là phần đáng nhớ: `T-75`/`T-76` là **sử liệu** (kể lại việc
`git mv`) ⇒ tên cũ hạ xuống **code span**, giữ nguyên câu chuyện mà vẫn tắt được link chết
(`scripts/status.sh:107` chỉ bắt **cú pháp link markdown**, tên trần trong backtick thì không).
⚠️ **Backtick KHÔNG phải áo giáp** — `status.sh` regex trên văn bản thô, không hiểu code span: viết
đúng cú pháp link vào giữa hai dấu backtick thì **vẫn** bị đếm là link gãy. Chính câu này lúc đầu
phạm lỗi đó và đẻ thêm một dòng `⛔ finding.md → ...`, sửa ngay trong commit `T-78`. Thứ vô hiệu hoá link
là **bỏ cú pháp link**, không phải bọc backtick. Riêng `T-23` **còn mở** ⇒ phải trỏ
thật sang [03-hien-trang.md](design/frontend/03-hien-trang.md). Cùng một file, hai cách xử lý khác
nhau, chia theo *con trỏ còn sống hay không* — không chia theo file.
**Owner khai `F-30` là sử liệu, nhưng nó 🔓 MỞ** ⇒ cột *Nạp* của nó là lệnh nạp **sống**, và chính
lệnh đọc lại thứ hai ở trên ghim điều đó. Đã sửa. Cùng họ với [F-53](#f-53): thứ quyết định là
trạng thái finding, không phải cảm giác "dòng này cũ rồi".

**Hai file owner từng đoán là gãy nhưng KHÔNG gãy:** `quality/README.md` và `quality/05-checklist.md`.
`T-74` đã trỏ cả hai sang [design/frontend/02-luat.md](design/frontend/02-luat.md) rồi, và cả hai
chưa bao giờ trỏ vào `status/03-frontend.md` hay `fe/AGENTS.md`. Đổi lại, hai file **không** có
trong danh sách đoán mà **thật sự gãy**: `step.md` và `finding.md`. Đây là lý do danh sách file phải
lấy từ `make status`, không lấy từ trí nhớ (§10).

---

### F-61
**🟡 Dòng task không giữ vế *"chạm file nào"* — §9 chỉ kiểm được sau khi đã sửa xong** *(S12, 2026-08-13)*

Mở khi rà 5 kỹ thuật prompt ([quality/prompt_guiline.md](quality/prompt_guiline.md)) đối chiếu với
khuôn dòng task. Kết quả rà — **form hiện tại tốt hơn dự đoán**, 4/5 vế prompt đã có nhà:

```bash
grep -c '^| \*\*T-\|^| ~~\*\*T-' task.md              # 78 dòng (48 mở / 30 ✅)
grep '^| \*\*T-' task.md | grep -vc '\*\*Nạp:\*\*'    # 0  ← cột Context được tuân thủ
grep '^| \*\*T-' task.md | grep -vc '\*\*Bẫy:\*\*'    # 0
grep '^| \*\*T-' task.md | grep -c  '⚠️'              # 6  ← khai 2 lane, §9 bắt chẻ, chưa chẻ
grep -o 'khuôn `[^`]*`' task.md | wc -l               # 4  ← few-shot tự phát sinh, chưa thành nhãn
```

**Vế thiếu duy nhất có hậu quả:** [§3-PLAN](CLAUDE.md) bắt khai *"chạm file nào"* trước khi sửa,
nhưng **không file nào giữ vế đó** — nó chỉ sống trong lời session tự nói rồi trôi mất. Hệ quả:

1. §9 (≤ 3 file) **không đo được lúc mở task**, chỉ lòi ra ở bước TỰ RÀ khi diff đã bẩn. 6 dòng
   khai 2 lane nằm nguyên trong bảng là bằng chứng: không lệnh nào bắt chúng phải chẻ.
2. Bước TỰ RÀ **không có gì để đối chiếu** — `git diff --stat` so với cái gì? Nên ca gom nhầm file
   của [F-35](#f-35) và cả họ [F-42](#f-42) chỉ phát hiện được bằng mắt.
3. Cột *Nạp* đang gánh hai loại khác nhau — file **đọc để hiểu** và file **sẽ sửa** — nên nó che
   mất lane của đầu ra. Bắt được ngay trong ngày: `T-79` chỉ **đặt tên file** cho ô *Đầu ra* của
   `T-07` và `T-38`, lập tức lộ ra cả hai đều phải ghi vào
   [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md) — **file lane BE**, trong khi hai
   dòng đó khai lane NON-CODE và đã nằm như vậy nhiều phiên.

**Đóng bằng `T-80`:** hai nhãn mới trong cột *Context* — `Chạm:` (≤ 3 đường dẫn thật) và `Khuôn:`
(`<SHA>` tiền lệ cùng hình dạng việc). Cả hai **không chép nhà nào**: vế *chạm* chưa có nhà, vế
*khuôn* là con trỏ SHA (`git show` là nhà). Ngưỡng ghim, §7 cấm nới:

```bash
# 1. không dòng nào khai quá 3 file — phải CẮT mẩu Chạm: tại nhãn kế tiếp,
#    tách cả cột Context bằng '·' thì đếm nhầm sang Khuôn:/Đã chốt:/Bẫy: (đã dính lúc chạy thử)
awk -F'|' '/^\| \*\*T-/ { c=$5
  if (match(c, /\*\*Chạm:\*\*/)) { s=substr(c, RSTART+RLENGTH)
    if (match(s, /\*\*[^*]+:\*\*/)) s=substr(s,1,RSTART-1)
    if (split(s,b,"·") > 3) print $2 } }' task.md
# 2. sau đó: git diff --stat của một session bất kỳ phải là TẬP CON của mẩu Chạm: đã khai
```

**Vế 2 mới là vế thật.** Khai xong mà không ai đối chiếu thì `Chạm:` chỉ là thêm một dòng chữ —
đúng thứ [F-42](#f-42) đã dạy: luật tự giác không đóng được cái gì.

**Bẫy khi làm:** cấm backfill 48 dòng đang mở. 10 dòng đã dài > 800 byte; thêm 2 nhãn vào tất cả là
một commit thuần sổ vài KB rơi đúng khoảng đo của `T-52` ([F-39](#f-39)) — cảnh báo đã ghi sang mục
đó. Điền cho dòng **mới hoặc đang sửa vì lý do khác**; ba dòng `T-79`–`T-81` làm mẫu.

**Đã cố ý *không* làm** (rà xong thấy không có hậu quả — ghi ra để không ai đề xuất lại): cột
*"đối tượng đọc"* — đã khai **một lần** ở đầu [task.md](task.md), thêm vào 78 dòng là chép (§2.1);
mẩu *"các bước suy nghĩ"* cho từng dòng — [§3](CLAUDE.md) đã là chuỗi 8 bước dùng chung. Vế *phân
vai + chuỗi suy nghĩ* giải bằng cột *Prompt mở session*, và khi `T-81` xong thì cột đó **sinh được
bằng lệnh**, không phải chép tay.

---

### F-62

Mở 2026-08-13 bởi `T-77`, phát hiện **trong lúc** sửa 2 con trỏ của [F-57](#f-57) ở cùng file.
Không sửa kèm (§7): sửa kèm là cách diff nuốt việc ngoài kế hoạch, và vế này cần biên nhận riêng.

[design/backend/02-luat.md:4](design/backend/02-luat.md#L4) — dòng header — khai:

```
> Sự thật BE khác: thiết kế → 01-thiet-ke.md · hiện trạng → 03-hien-trang.md · yêu cầu khi làm việc → 04-yeu-cau.md — 03 và 04 chưa tạo (lane BE), link đặt trước.
```

*(Trích ở trên đã **bỏ cú pháp link**, đổi dạng `ngoặc-vuông + ngoặc-tròn` thành `chữ → đích`
— câu này **cố ý không viết ra cú pháp đó**, vì viết ra là lại đẻ một dòng ⛔ nữa. Chép nguyên văn vào
khối ``` làm `make status` đẻ thêm **3 dòng ⛔ `finding.md`** — `01/03/04-yeu-cau.md` giải từ gốc
repo chứ không từ `design/backend/`. Đúng cảnh báo [F-60](#f-60) đã ghi và **đây là lần thứ hai**:
`scripts/status.sh` quét văn bản thô, code fence không che được gì. Đã sửa trong cùng commit `T-77`,
số dòng ⛔ `finding.md` về lại **4** như trước.)*

Mệnh đề sau dấu gạch ngang **sai từ `T-68`** (`857561b`, 2026-08-12): `git mv` đã tạo cả
[03-hien-trang.md](design/backend/03-hien-trang.md) lẫn [04-yeu-cau.md](design/backend/04-yeu-cau.md).
Chính `T-77` vừa sửa dòng 111 của `03-hien-trang.md` — file mà header này khai là chưa tồn tại.

**Vì sao không công cụ nào bắt được:** hai link **trỏ đúng file có thật**, nên
`scripts/status.sh` im lặng — nó kiểm *đích của link*, không kiểm *câu văn quanh link*. Đây là
**lời khai sai**, khác loại với con trỏ gãy của [F-50](#f-50)/[F-52](#f-52)/[F-57](#f-57)/[F-60](#f-60):
bốn cái kia `make status` bắt được, cái này thì không bao giờ. Cùng họ với dòng `02-luat.md:262`
mà [F-57](#f-57) phải `grep` tay mới thấy, và với [F-53](#f-53).

**Hại thật, không phải lỗi chính tả:** header là thứ session BE đọc **đầu tiên**. Nó nói hai file
trong gói nạp của lane (§1) chưa tồn tại ⇒ session tin và không mở, tức là làm việc thiếu đúng
phần *hiện trạng* + *yêu cầu*. Cùng cơ chế [F-60](#f-60) đã xử: gói nạp sai làm hỏng mọi session sau.

Lệnh đọc lại (đóng đúng = `0`):

```bash
grep -c 'chưa tạo (lane BE)' design/backend/02-luat.md   # nay 1, đóng đúng = 0
```

**Đóng đúng:** bỏ mệnh đề `— 03 và 04 chưa tạo (lane BE), link đặt trước`, giữ nguyên 3 link;
`make check` EXIT=0; đổi ngày *Cập nhật* cùng commit (§10). **Bẫy:** đừng lấy `make status` làm
biên nhận cho finding này — nó xanh cả trước lẫn sau.

---

### F-63
**🟡 Cột *Finding phải đóng* của `task.md` mang hai nghĩa ngược nhau** *(S12, 2026-08-13)*

Phát hiện khi owner hỏi *"chỉ đọc `task.md` thì làm sao biết thứ tự ưu tiên?"* — dò tới cột này
thì nó tự mâu thuẫn. Mục *Cách đọc cột Finding* trong [task.md](task.md) định nghĩa rõ:

> **Finding phải đóng** = finding phải ở trạng thái ✅ **ĐÓNG** … **trước khi bắt đầu** task.

Nhưng 8 dòng đang mở điền vào đó **chính finding mà task ấy sẽ đóng**. Đọc đúng luật thì cả 8 vĩnh
viễn không được mở: điều kiện để bắt đầu chỉ có thể thoả **sau khi** đã làm xong.

```bash
awk -F'|' '/^\| \*\*T-/ { g=$7; o=$8; list=""
  while (match(g, /F-[0-9]+/)) { f=substr(g,RSTART,RLENGTH); g=substr(g,RSTART+RLENGTH)
    if (index(o, f) > 0) list = list " " f }
  if (list != "") { gsub(/^ +| +$/,"",$2); print $2 ":" list } }' task.md
# → T-06: F-55 F-56 · T-70: F-51 · T-71: F-52 · T-72: F-53 · T-73: F-54
#   T-80: F-61 · T-82: F-62 · T-23: F-59      (8 dòng thật)
#   T-21: F-01 — DƯƠNG TÍNH GIẢ, ô ghi `—`, F-01 đã ✅ ĐÓNG ở T-36. Không sửa dòng này.
```

**Không phải lỗi của người điền.** Cột *Đầu ra* đã giữ vế *"task này đóng finding nào"*, nên khi một
dòng vừa mở finding vừa đóng nó, chỗ trống duy nhất trông có vẻ hợp lý là cột này. `T-80` do chính
session `T-79` viết ra và cũng mắc y hệt — tức cái bẫy nằm ở **khuôn**, không ở người.

**Hậu quả thật:** cột này là **cổng chặn duy nhất** của bảng task. Bị dùng lẫn hai nghĩa thì không
lệnh nào lọc được *"task nào mở được ngay bây giờ"*, và câu hỏi thứ tự ưu tiên mất một tầng lọc —
phải quay về đọc tay từng dòng, đúng thứ [F-39](#f-39) đang cố cắt.

> **Đừng nhầm danh sách này với một thứ tự ưu tiên.** Cùng ngày, owner lấy đúng 8 dòng ở trên làm
> thứ tự làm việc và chốt thành `⚑1`…`⚑8` (`T-85`). Chúng ở đây vì **cùng một lỗi cột**, không vì
> cùng độ gấp — thứ tự in ra là thứ tự `awk` gặp trong file. Hai lệch đã báo owner trước khi ghi:
> `T-23` (`⚑8`) đang bị `T-04` chặn, và `T-07`/`T-08` — đường găng — **không** có trong danh sách.
> `T-84` (dọn cột) và `T-85` (thứ tự `⚑`) là **hai việc khác nhau** dùng chung một danh sách.

**Đóng bằng `T-84`:** xoá phần trùng ở 8 dòng, **giữ nguyên định nghĩa**. Sửa định nghĩa cho khớp 8
dòng là cách rẻ và sai — bảng sẽ hết cổng chặn, và [§7](CLAUDE.md) (*"finding còn 🔓 MỞ thì task
chưa được mở"*) không còn chỗ nào thi hành.

---

## Thứ tự đóng finding

Chọn theo *rủi ro trên mỗi phút bỏ ra*, không theo độ khó:

| Ưu tiên | Finding | Vì sao trước |
|---|---|---|
| ~~1~~ | ~~[F-22](#f-22) `git commit` + push~~ | ✅ **ĐÓNG HẲN 2026-08-12** — `git ls-remote --heads origin` ra `main`, không còn vế nợ nào. Đẻ ra [F-56](#f-56): remote đang public, `T-06` chốt riêng tư |
| ~~2~~ | ~~[F-01](#f-01) + [F-10](#f-10) migration `open_key`~~ | ✅ **ĐÓNG** — migration `000004` đã chạy, test hồi quy chứng minh bắt được lỗi. Còn lại: phần đồng thời [F-18](#f-18), và khoá gọi thêm món ở FE khi bàn `billing` |
| 3 | ~~[F-23](#f-23) `Makefile`~~ ✅ + [F-24](#f-24) lint | Cổng chất lượng phải tồn tại trước khi code nhiều lên. `make check` đã có; còn thiếu `lint` trong đó |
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

### ✅ Đã gộp về một sổ (2026-08-10)

Trước đây có **hai hệ đánh số `F-xx` chạy song song**: một ở file này, một trong mục *Sổ Finding* của
[task.md](task.md). Cùng mã, khác nội dung — `F-02` ở đây là `session.total` là cache, còn `F-02` bên kia
là "chưa có `Makefile`". Nói "làm F-02" là mơ hồ, và nguy hiểm hơn: dễ tưởng một lỗi 🔴 đã xong.

**Đã chốt phương án gộp:**

- Mục *Sổ Finding* trong [task.md](task.md) **đã bỏ**. File này là sổ finding duy nhất.
- [task.md](task.md) chỉ trỏ tới bằng mã, qua hai cột `Finding phải đóng` (điều kiện bắt đầu task)
  và `Đầu ra` (task này đóng finding nào), cộng một bảng **đối chiếu finding → task** ở cuối file đó.
- Comment trong [Makefile](Makefile) đã đổi sang mã của file này: `F-24` (lint), `F-26` (db-test),
  `F-30` (test-fe) — trước đó ghi `F-03`/`F-13`/`F-12` theo số cũ của task.md, tra sang đây ra ba
  finding hoàn toàn khác.

Ánh xạ số cũ của task.md → số ở đây, phòng khi đọc lại commit hoặc ghi chú cũ:

| Số cũ trong task.md | Ở file này |
|---|---|
| `F-01` chưa có commit | [F-22](#f-22) |
| `F-02` chưa có `Makefile` | [F-23](#f-23) |
| `F-03` chưa có `.golangci.yml` | [F-24](#f-24) |
| `F-04` cổng fallback compose | [F-14](#f-14) |
| `F-05` README sai số test | [F-13](#f-13) |
| `F-08` + `F-09` chưa seed `staff`/`tables` | [F-12](#f-12) *(một finding, không phải hai)* |
| `F-10` chưa có `internal/service/` | [F-16](#f-16) |
| `F-11` chưa có `openapi.yaml` | [F-20](#f-20) |
| `F-12` chưa có `fe/` | [F-30](#f-30) |
| `F-13` `.down.sql` chưa chạy thử | [F-26](#f-26) |
| `F-14` log thiếu `request_id` | [F-21](#f-21) + [F-28](#f-28) |
| `F-15` chưa có backup | [F-27](#f-27) |
| `F-16` chưa có CI | [F-25](#f-25) |
| `F-17` chưa có rate limit | [F-21](#f-21) |
| `F-19` chưa gửi Telegram | [F-19](#f-19) *(trùng số, trùng nghĩa — tình cờ)* |

`F-06`, `F-07`, `F-18` vốn đã trùng cả số lẫn nghĩa ở hai file, nên không cần đổi.

Đây là biến thể của bài học ở [F-04](#f-04) và [F-10](#f-10): **cùng một sự thật ghi ở hai nơi
thì sớm muộn cũng lệch.** [F-22](#f-22) là ví dụ sống — file này từng ghi 🔴 MỞ trong khi `task.md`
đã ghi đóng; [F-23](#f-23) lặp lại đúng lỗi đó và chỉ được phát hiện khi dọn hai sổ này.

### F-64

**🟡 Va chạm trước-commit giữa hai session cùng lane — không phép đo nào của §11 thấy** *(tách khỏi
[F-42](#f-42) bởi `T-86`, 2026-08-13)*

`T-86` hạ lệnh `lsof` xuống cảnh báo và đưa cổng chặn về **hai phép đo ghi thật**:

```bash
[ "$H" = "$(git rev-parse HEAD)" ]   # ai đó đã COMMIT chen vào
git status --short                    # ai đó đã GHI vào cây, so với ảnh chụp $S
```

Cả hai chỉ nhìn thấy va chạm **đã đáp xuống cây làm việc**. Hai ca đã đo của `F-42` không đáp xuống:

- **Ca 4** — hai session cùng `grep` mã task lớn nhất trong `task.md`, cùng ra "mã kế tiếp", cùng cấp
  `T-55`. Lúc va chạm xảy ra, chưa file nào đổi và chưa ai commit: hỏng nằm trong **ý định** của hai
  session, hiện ra ở `6248132` sau đó.
- **Ca 5-`T-63`** — hai session cùng lane NON-CODE cùng nhận *"làm T-63"*. Session đến sau đọc lại
  dòng task thì chữ đã khác, vì session kia commit `8f17feb` vào giữa hai lần đọc.

Chung một hình dạng: bước **ĐỊNH VỊ** (§3 — *một task tại một thời điểm*) **không nguyên tử**. Đây
không phải chuyện cây làm việc, nên `git worktree` riêng mỗi lane cũng không chặn — `F-42` đã kết
luận đúng điều đó, và luật mới của `T-86` vẫn không phủ.

**Đóng đúng:** một lệnh chạy được **trước** khi session sửa file, gắn vào ô ĐỊNH VỊ của §3. Mầm đã có
sẵn trong `F-42`, hiện chạy ra rỗng:

```bash
grep -o '^| ~*\**T-[0-9]*' task.md | grep -o 'T-[0-9]*' | sort | uniq -d
```

Nó bắt được ca 4 (trùng mã đã ghi ra file) nhưng **không** bắt được ca 5-`T-63` (trùng *việc*, không
trùng mã). Vế thứ hai còn để ngỏ: cách một session tuyên bố "tôi đang giữ `T-xx`" mà session kia đọc
được — và tuyên bố đó phải rẻ hơn cái hỏng nó chặn, không thì lại là luật tự giác.

---

### F-65

**🟡 Sổ finding gánh hai việc — danh sách lỗi và backlog xây dựng nằm chung một bảng** *(mở bởi lượt
giải phẫu 64 finding, 2026-08-14)*

Đếm trên chính bảng tổng hợp:

```bash
grep -E '^\| \[F-[0-9]+\]' finding.md | grep -v '\[F-65\]' | grep -ciE 'chưa (có|từng|ai|tạo|code|test)'
```

Ra **23**/65 (loại chính dòng này ra, vì nó cũng chứa chữ "chưa có"). Đó là những dòng dạng *"chưa có backup"*, *"chưa có CI"*, *"chưa có `openapi.yaml`"*, *"chưa
có tầng `service/`"*, *"chưa có `fe/`"*. Chúng **không phải phát hiện** — chúng là lộ trình xây dựng,
nhà của chúng là [task.md](task.md) và [step.md](step.md) (§2: *one fact one home*).

Hai hậu quả đo được:

- Những dòng ấy **không thể đóng** trước khi sản phẩm xây xong, nên chúng đọng vĩnh viễn ở cột MỞ. Con
  số 43 MỞ đọc như "hệ thống đang hỏng 43 chỗ", trong khi phần lớn là món nợ chưa tới lượt.
- Mức 🔴/🟠 mất nghĩa: `F-27` (chưa backup — mất dữ liệu thật) nằm cùng hạng với `F-20` (chưa viết
  `openapi.yaml` — chỉ là việc tuần sau). Sổ kêu đều thì không còn là chuông báo.

Nhóm thứ hai cùng bệnh nhưng khác nguyên nhân, ghi ở [quality/06 §3.5](quality/06-lich-su-du-an.md):
7 dòng (`F-13` `F-40` `F-34` `F-11` `F-55` `F-62` `F-54`) đều sinh ra vì tài liệu **ghi con số/phiên bản
thay vì ghi lệnh sinh ra chúng** — đúng thứ §10 đã cấm, nhưng §10 không có lệnh nào cưỡng chế.

**Cách sửa — vế 1 đã làm 2026-08-14 (`T-89`):** nguyên nhân gốc là **không có định nghĩa nào phân biệt hai sổ**,
nên chỉ đánh nhãn thì lần sau lại lẫn. Phép thử đã vào [CLAUDE.md §7](CLAUDE.md): *chạy hết kế hoạch y như nó
viết thì dòng này còn không? Còn ⇒ finding · Mất ⇒ task*. Bỏ hướng "thêm cột *Loại*" — cột đó chỉ dán nhãn cho
thứ **sai nhà**, giữ nó lại trong sổ thêm một vòng nữa; nhãn đúng của nhóm `nợ` là **một dòng trong task.md**.

**Còn nợ:** `T-90` chạy phép thử trên từng dòng đang mở, ghi danh sách `nợ` vào chính mục này · `T-91` dời
chúng sang [task.md](task.md), mỗi dòng gỡ đi phải có mã task nhận, để lại con trỏ. Lane NON-CODE, chẻ theo §9.

**Đóng đúng:** lệnh đếm ở trên ra ≤ 5, **và** bảng *Đối chiếu finding → task* ở cuối [task.md](task.md)
không còn dòng nào trỏ tới finding đã gỡ.

**Bẫy:** gỡ dòng khi chưa có task nhận = mất việc, không phải dọn sổ. Và đừng hạ mức 🔴/🟠 của nhóm `nợ`
cho "sổ đỡ đỏ" — mức đo hậu quả khi chạy thật, không đo việc đã tới lượt hay chưa.

---

### F-66

**🟡 Trần "mỗi mục ≤ 14 dòng" ([§12](CLAUDE.md)) chưa từng đúng với chính CLAUDE.md — 4 mục đầu vượt, không
lệnh nào đo** *(lộ ra khi `T-89` chạy biên nhận trần cho §7, 2026-08-14)*

```sh
awk '/^## /{if(n)print h" = "n; h=$0; n=0}{if(h)n++}END{print h" = "n}' CLAUDE.md | awk -F' = ' '$2>14'
```

Ra **4** dòng: §1 = 26 · §2 = 25 · §3 = 17 · §4 = 15 (số đếm gồm cả dòng trắng ngăn mục). Chạy lệnh trên
`git show HEAD:CLAUDE.md` ra **đúng 4 dòng đó** ⇒ không phải `T-89` làm hỏng, nó vượt từ trước.

Hai vế sai, và vế thứ hai mới là vế đắt:

- **Luật sai với chính file nó cai quản.** §12 là trần duy nhất chặn CLAUDE.md phình ra, mà 4/12 mục đã vượt.
  Session nào tin trần này khi sửa §1/§2 sẽ thấy mình "đã vượt sẵn" và bỏ luôn ý định giữ ngắn.
- **Trần chỉ được đo khi có người nhớ ra.** `T-86`, `T-88`, `T-89` đều tự chạy `awk` bằng tay và chỉ đo **mục
  mình chạm**; không target nào của [Makefile](Makefile) đo. Đây đúng khuôn [quality/06 §3.5](quality/06-lich-su-du-an.md):
  luật viết ra nhưng không có lệnh cưỡng chế thì hỏng âm thầm.

**Cách sửa đề xuất:** chọn **một** rồi làm cho lệnh và chữ khớp nhau — (a) sửa §12 nói rõ trần **14 dòng văn
xuôi**, bảng đếm riêng (§1/§2 gần như toàn bảng), hoặc (b) giữ trần và chẻ §1/§2 sang file lane. Ưu tiên (a):
bảng ở §1/§2 là *một sự thật một dòng*, chẻ ra là đẻ nhà thứ hai (§2.1). Sau đó thêm target `check-docs` đo
`wc -l` + trần mục + `length>400` để §12 có lệnh gác thay vì trông vào trí nhớ.

**Đóng đúng:** `make check-docs` (hoặc lệnh tương đương ghim trong [Makefile](Makefile)) chạy ra EXIT=0 trên
CLAUDE.md hiện tại, **và** lệnh `awk` ở trên ra rỗng theo đúng nghĩa mà §12 vừa chốt lại.

**Bẫy:** đừng nâng trần lên 26 cho "hết đỏ" — trần 14 là thứ giữ file này đọc được trong một màn hình; nâng
trần là bỏ luật chứ không phải sửa luật. Và đừng đóng bằng một lượt `awk` chạy tay: chính việc *chỉ đo khi
nhớ ra* là vế thứ hai của finding này ([F-41](#f-41): biên nhận kiểu allowlist).

### F-67

**🟡 `project_preparation/prompt-fullstack.md` là bản chép có chủ đích của bảng giá + schema + API — nhà thứ
hai, sẽ trôi im lặng** *(mở ngay lúc tạo file, 2026-08-14)*

File được owner đặt làm **prompt bàn giao cho agent ngoài repo**: agent đó không mở được
`design/data_base/01-thiet-ke.md`, nên link không thay được nội dung — đây là ngoại lệ hiếm mà §2.1 không
cứu được bằng con trỏ. Đổi lại, nó nhận đúng bệnh mà §2.1 sinh ra để chống: đổi `price_delta` trong
[seed.sql](code/be/migrations/seed.sql) hoặc thêm một migration, bản chép **vẫn xanh** vì không lệnh nào đọc nó.

Hai lệnh dò tối thiểu (chạy tay được ngay, nhưng chạy tay không đóng được finding này):

```sh
grep -c '^CREATE TABLE' code/be/migrations/*.up.sql            # tổng phải khớp con số "16 bảng" ở §3.5
grep -oE '[0-9]+\.000' project_preparation/prompt-fullstack.md | sort -u   # đối chiếu với seed.sql
```

**Cách sửa đề xuất:** thêm target `check-prompt` vào [Makefile](Makefile) so ba mẩu đếm được — số bảng, tập
giá, danh sách route đã đăng ký — giữa bản chép và nhà thật; lệch ⇒ EXIT≠0. Ba mẩu đó đúng là ba thứ
[§10](CLAUDE.md) gọi là *con số hỏng sớm nhất*. Phần văn xuôi (luồng nghiệp vụ, nguyên tắc giao diện) không
đo được thì chấp nhận, nhưng phải ghi rõ trong header của file là **chỉ số liệu mới có lệnh gác**.

**Đóng đúng:** `make check-prompt` EXIT=0 trên bản hiện tại, **và** thử nghịch một lần — sửa một giá trong
`seed.sql` ⇒ lệnh phải đỏ, hoàn tác ⇒ xanh (đỏ-trước-xanh-sau, [CLAUDE.md §3](CLAUDE.md)).

**Bẫy:** đừng đóng bằng cách xoá file — owner cần một prompt tự đứng được. Và đừng đóng bằng "đã đọc lại
thấy khớp": đúng cái đó là [F-41](#f-41) — biên nhận kiểu allowlist, chỉ đúng vào ngày người ta nhớ ra.

### F-68

**🟠 Thành phần suất món lẻ vừa được owner chốt, `seed.sql` chưa biết — bếp nhận phiếu thiếu 4 bánh mỗi suất
trứng / giò** *(owner bổ sung khi rà [prompt-fullstack.md](project_preparation/prompt-fullstack.md), 2026-08-14)*

Sự thật mới, nhà của nó là [00-scope §4.4](project_preparation/00-scope.md):
**suất trứng = 1 trứng + 4 bánh · suất giò = 1 giò + 4 bánh**. Đây là **thành phần bếp**, không phải giá —
bảng giá 4.2 không đổi một đồng nào.

Vì sao nó là finding chứ không phải task (phép thử [§7](CLAUDE.md)): chạy hết kế hoạch hiện tại **y như nó
viết**, `seed.sql` vẫn chỉ có `product_components` cho 3 combo, và `service` vẫn nổ việc theo đúng bảng đó
⇒ dòng này **còn nguyên**. Nó đang sai ngay bây giờ, không phải việc chưa tới lượt.

```sh
grep -c 'INSERT INTO product_components' code/be/migrations/seed.sql   # có khai
grep -A4 'INSERT INTO product_components' code/be/migrations/seed.sql  # chỉ combo 6,7,8 — không có món 2,3,4,5
```

Thứ làm finding này đắt hơn vẻ ngoài của nó: **hoá đơn vẫn đúng**. Khách trả 8.000đ cho suất trứng như
thường lệ, doanh thu khớp sổ giấy, mọi query đối chiếu bất biến ở [quality/00 §1](quality/00-system-design.md)
ra 0 dòng — chỉ có **đĩa bưng ra bàn là thiếu**. Không tầng biên nhận nào của dự án bắt được loại lỗi này;
nó chỉ lộ ra khi khách phàn nàn.

**Vế người đã đóng — `T-BA-02`, 2026-08-19, commit `06aa0a9` + `afc470f`.** Owner chốt cả 3 câu, bảng
thành phần đầy đủ nay nằm ở [00-scope §4.4](project_preparation/00-scope.md):
**(1)** 4 cái bánh đi kèm suất trứng / suất giò **có** nhận tuỳ chọn nhân, mặc định **nhân thịt, lượng
thường**; giò vẫn không nhận nhân. **(2)** "3 bánh cuốn" trong combo là **3 cái**, không phải 3 suất.
**(3)** "1 trứng" / "1 giò" của combo là **chỉ quả trứng và chiếc giò** — combo có **5 phần** (3+1+1),
không phải 3+4+4 ⇒ ví dụ nổ combo ở [design/backend/01 §3.5](design/backend/01-thiet-ke.md) và
[prompt-fullstack §9.4](project_preparation/prompt-fullstack.md) **đúng như đang viết**, không phải tính lại.

**Phần còn lại của finding này (vẫn 🔓 MỞ, lane DB):** `seed.sql` vẫn chỉ khai `product_components` cho 3
combo ⇒ suất trứng và suất giò vẫn nổ **thiếu 4 bánh**. Đóng nốt ở `T-94`: migration thêm components cho
món 2,3,4 (1 trứng + 4 bánh) và món 5 (1 giò + 4 bánh), `inherits_options` = **TRUE** cho 4 cái bánh đi
kèm (theo câu 1) và **FALSE** cho giò. Đóng vì "owner đã trả lời" là **bóp nhỏ finding** ([§7](CLAUDE.md)).

**Cách sửa đề xuất:** owner trả lời 3 câu → migration mới (`00000X_components_mon_le`) thêm `product_components`
cho món 2,3,4 (trứng) và 5 (giò), `inherits_options` đặt theo câu trả lời số 1 → cập nhật ví dụ nổ việc ở
`design/backend/01` **trong cùng commit** ([§10](CLAUDE.md)).

**Đóng đúng:** test nổ việc chạy thật — gọi **1 suất trứng tái** ⇒ sinh đúng các dòng `order_tasks` có
**số bánh = 4**; gọi **1 suất giò** ⇒ có 4 bánh. Đỏ trên seed hiện tại, xanh sau migration (dán cả hai output).

**Bẫy:** đừng tự đoán "4 bánh luôn chay" cho code chạy tiếp. Đoán sai thì bếp làm sai **mỗi đơn**, mà tiền
vẫn đúng nên finding này sẽ nằm im vài tháng — đúng kiểu lỗi mà [§7](CLAUDE.md) bắt phải nổi lên thay vì tự xử.

### F-70

**🟡 4 file của 4 lane trỏ vào đường dẫn code đã chết sau khi `code/be/internal/` dời sang module-first** *(2026-08-18)*

Lane BE dời `code/be/internal/{handler,store,config}/` thành `code/be/internal/{menu,order,shop}/` +
`code/be/internal/platform/` + `code/be/test/integration/` (commit `d03abc1`, chốt ở
[design/backend/01 §3.0](design/backend/01-thiet-ke.md)). Bốn file **ngoài lane BE** còn trỏ vào
đường dẫn cũ, và không lệnh nào của repo bắt được:

```bash
grep -rn 'code/be/internal/handler\|code/be/internal/store/\|code/be/internal/config/\|internal/store\b' \
  README.md quality/ status/ design/data_base/ step.md
```

| File | Lane | Dòng sai | Task đóng |
|---|---|---|---|
| [README.md](README.md) | NON-CODE | dạy chạy `go test ./internal/store/ -v` — **fail ngay**, package không còn | `T-96` |
| [quality/00-system-design.md](quality/00-system-design.md) | NON-CODE | link `code/be/internal/store/session_openkey_integration_test.go` | `T-96` |
| [design/data_base/01-thiet-ke.md](design/data_base/01-thiet-ke.md) | DB | cùng link đó — nay ở `code/be/test/integration/session_openkey_test.go` | `T-97` |
| [status/04-devops.md](status/04-devops.md) | DEVOPS | khai `ok banhcuon/internal/store` + `code/be/internal/config/config.go` | `T-98` |

**Vì sao nó là finding chứ không phải task** (phép thử [§7](CLAUDE.md)): chạy hết
[step.md](step.md) + [task.md](task.md) y như đang viết thì bốn dòng này **vẫn sai** — không kế
hoạch nào nói tới chúng, nên chúng không tự mất đi. `make status` im lặng vì nó kiểm **đích của
link markdown**, không kiểm **lệnh nằm trong khối ```bash** và không kiểm chuỗi đường dẫn trong văn xuôi
(cùng hình dạng [F-62](#f-62)).

**Cách sửa đề xuất.** Bốn file thuộc ba lane khác nhau, lane BE **không** được sửa hộ
([§2.4](CLAUDE.md)) ⇒ đã chẻ theo lane ngay lúc phát hiện: `T-96` (NON-CODE) · `T-97` (DB) ·
`T-98` (DEVOPS). Vế thứ năm — **chưa có lệnh nào bắt được lệch loại này** — là `T-95`: đưa 5 luật
biên giới module ở [§3.0](design/backend/01-thiet-ke.md) vào `make check-arch`, cùng chỗ thì thêm
một lệnh dò đường dẫn `code/be/internal/*` chết trong tài liệu.

**Đóng đúng:** lệnh dò trên ra **rỗng**, lệnh `go test` trong README chạy thật, và `make check-arch`
tồn tại + EXIT=0. Đóng khi mới sửa 4 link là **bóp nhỏ finding cho vừa cái đã làm** — đúng thứ
[§7](CLAUDE.md) cấm.

**Bẫy:** đừng sửa bằng cách xoá dòng lệnh trong README. Người mới đọc README để biết cách chạy test
tích hợp; xoá đi là đổi một dòng sai lấy một khoảng trống, còn khó phát hiện hơn.

### F-71

**🔴 `sed` hàng loạt viết lại bằng chứng lịch sử trong sổ finding** *(2026-08-18)*

**Mệnh đề đang sai.** Commit `3b99610` dời `be/` → `code/be/` (75 file). Cùng lượt đó một lượt thay
chuỗi hàng loạt chạy qua `finding.md`, đổi **mọi** `be/` thành `code/be/` — kể cả chỗ không phải link
mà là **nguyên văn output của lệnh đã chạy**. Đo được tại [F-42](#f-42) Ca thứ 11:

```
git show --name-status --format= e6f8303 | grep config.go
→ R100  be/internal/config/config.go   be/internal/platform/config/config.go     ← git nói
văn bản trong sổ: R100 code/be/internal/config/config.go → code/be/…             ← sổ khai
```

`e6f8303` có trước cuộc dời nên **không thể** chứa `code/be/`. Sổ đang khai một điều lệnh git bác bỏ.

**Vì sao là finding chứ không phải task.** Phép thử [§7](CLAUDE.md): chạy hết [task.md](task.md) +
[step.md](step.md) y như đã viết thì dòng này **vẫn còn** — không task nào nói tới nó. Nó đang sai ngay bây giờ.

**Hỏng thành cái gì.** Nặng hơn link chết một bậc. Link chết thì `make status` bắt được và người đọc
biết là hỏng. Cái này **trông vẫn đúng**: session sau đọc Ca 11, đi tìm `code/be/…` trong `e6f8303`,
không thấy, rồi kết luận sai rằng bản ghi bịa. Sổ finding chỉ có một tài sản — **bằng chứng đọc lại
được** — và lượt sed vừa rồi tiêu đúng tài sản đó. Cùng họ [F-13](#f-13) nhưng tệ hơn: đây là bằng
chứng, không phải con số trang trí.

**Cách sửa đề xuất.**
1. Đọc lại từng khối mã và từng chuỗi dạng output lệnh trong `finding.md`, trả về nguyên văn lúc đo.
   **Cấm sed ngược** — nó sẽ đụng cả những link *đúng ra phải* đổi.
2. Chốt quy ước phân biệt hai loại chuỗi để lượt dời thư mục sau không giẫm lại: **link sống** (đổi
   được, phải đổi) vs **trích dẫn lịch sử** (bất biến). Rẻ nhất: trích dẫn lịch sử luôn nằm trong khối
   mã hoặc sau `>`; công cụ dời đường dẫn bỏ qua hai vùng đó.
3. Gắn lệnh gác vào `make check-docs` (`T-92`): mỗi `<SHA>` được trích trong `finding.md` phải kể đúng
   chuyện `git show --name-status <SHA>` kể; lệch ⇒ đỏ.

**Kiểm chứng khi đóng.**

```bash
git show --name-status --format= e6f8303 | grep config.go     # phải ra be/ , không phải code/be/
grep -c 'R100 code/be/internal/config/config.go' finding.md   # phải = 0
```

**Gốc chung với [F-42](#f-42).** Cả hai là hậu quả của **nhiều session cùng một cây làm việc**: F-42 đo
phần *commit nuốt việc*, F-71 đo phần *nội dung bị viết đè*. Lượt sed này không session nào khai, không
lệnh nào chặn, và nó chạy qua **file của mọi lane** cùng lúc — vi phạm [§2.4](CLAUDE.md) ở quy mô toàn repo.

---

### F-72

**🔴 `qr_token` 11 bàn sinh bằng `UUID()` — token đoán được** *(2026-08-19)*

**Mệnh đề đang sai.** [seed.sql:122-133](code/be/migrations/seed.sql) sinh token QR của cả 11 bàn bằng
`REPLACE(UUID(), '-', '')`. `UUID()` của MySQL trả **UUID version 1** = timestamp + MAC address, không
phải số ngẫu nhiên. Tài liệu MySQL nói thẳng: *"Although UUID() values are intended to be unique, they
are not necessarily unguessable or unpredictable. If unpredictability is required, UUID values should be
generated some other way."*

11 bàn được seed **trong cùng một câu `INSERT`**, cách nhau vài chục micro giây ⇒ 11 token **chung 12 ký
tự MAC**, chỉ khác vài ký tự cuối của phần timestamp.

**Vì sao là finding chứ không phải task.** Phép thử [§7](CLAUDE.md): chạy hết [task.md](task.md) +
[step.md](step.md) y như đã viết thì dòng `REPLACE(UUID(), …)` vẫn nằm đó — không task nào nói tới nó.

**Hỏng thành cái gì.** Đúng bằng thứ mà [01-thiet-ke §2.3](design/data_base/01-thiet-ke.md) sợ khi chọn
`CHAR(32)` random thay vì số bàn: khách ngồi ăn một lần, nhìn URL trên điện thoại mình, **suy ra token
của 10 bàn còn lại** ⇒ gọi món ghi nợ vào hoá đơn bàn khác (`POST t/:token/orders`) và đọc hoá đơn bàn
khác (`GET t/:token/bill`).

**Nghịch lý phải ghi lại.** [01-thiet-ke §2.5](design/data_base/01-thiet-ke.md) **đã có** comment
`-- qr_token phải RANDOM — dùng lệnh create-tables ở mục 3.6 để sinh`. Tức là **đã biết**. Nhưng file
`.sql` vẫn để `UUID()` làm đường mặc định, và đường mặc định là đường sẽ được chạy.
**Cảnh báo bằng comment không phải là ràng buộc** — cùng bài học với [F-78](#f-78).

**Cách sửa đề xuất.**

1. `seed.sql` dùng CSPRNG có sẵn của MySQL 8: `LOWER(HEX(RANDOM_BYTES(16)))` → 32 ký tự hex, vừa `CHAR(32)`.
2. Đổi cột sang `CHAR(32) CHARACTER SET ascii COLLATE ascii_bin` (gộp cùng lượt với [F-73](#f-73), vì cả hai
   đều là `ALTER` rebuild — làm một lần khi bảng còn trống).
3. Thêm đường **xoay token**: cột `qr_token_rotated_at` + `POST admin/tables/:id/rotate-qr`. Không có đường
   xoay thì lộ một lần là hỏng vĩnh viễn.

**Kiểm chứng khi đóng.**

```bash
grep -c 'UUID()' code/be/migrations/seed.sql          # phải = 0
# sau khi seed: 11 token không được chung tiền tố dài
mysql "$DSN" -e "SELECT qr_token FROM tables" | cut -c1-12 | sort -u | wc -l   # phải = 11
```

---

### F-73

**🔴 `utf8mb4_unicode_ci` cho cả 16 bảng — MySQL nêu đích danh tiếng Việt** *(2026-08-19)*

**Mệnh đề đang sai.** [02-luat §1](design/data_base/02-luat.md) nâng `utf8mb4_unicode_ci` thành **"quy tắc
bất di bất dịch"** với lý do *"`utf8` (3 byte) làm hỏng tiếng Việt và emoji"*. Lý do đúng về **charset**,
nhưng kết luận về **collation** thì lệch — hai thứ đang bị gộp làm một:

| | Bộ ký tự (charset) | Cách so sánh/sắp xếp (collation) |
|---|---|---|
| Vấn đề thật | `utf8` 3 byte làm hỏng emoji | `_unicode_ci` hỗ trợ UCA **một phần** |
| Dự án chọn | `utf8mb4` ✅ **đúng, không bàn lại** | `utf8mb4_unicode_ci` ❌ **lệch** |

Tài liệu MySQL 8.4 cảnh báo trực tiếp:

```
"The _xxx_unicode_ci collations have only partial support for the Unicode Collation
 Algorithm. Some characters are not supported, and combining marks are not fully
 supported. This affects languages such as Vietnamese, Yoruba, and Navajo."
```

`utf8mb4_unicode_ci` bám **UCA 4.0.0 (2003)**. Mặc định của MySQL 8 là `utf8mb4_0900_ai_ci` (UCA 9.0.0),
và MySQL 8 còn có collation riêng cho tiếng Việt: `utf8mb4_vi_0900_ai_ci`.

**Hỏng thành cái gì.**

1. **Sắp xếp menu sai thứ tự tiếng Việt** — `ă â đ ê ô ơ ư` là **chữ cái riêng**, không phải "a có dấu".
2. **`UNIQUE` chạy dưới luật so sánh lỏng hơn ta tưởng** — `products.slug`, `orders.code`, `staff.username`,
   `tables.qr_token`, `tables.name`. Với cột định danh, luật đúng là **so từng byte**.
3. **Cột hash là bẫy đặt sẵn.** `pin_hash CHAR(60)` và `password_hash VARCHAR(255)` đang nằm dưới collation
   **case-insensitive**. Code Go hiện so bằng `bcrypt.CompareHashAndPassword` nên chưa lộ — nhưng cột vẫn
   chờ session sau viết một câu `WHERE pin_hash = ?`.

**Cách sửa đề xuất** — chia theo **vai trò cột**, không dùng một collation cho tất cả:

| Loại cột | Ví dụ | Nên dùng | Vì sao |
|---|---|---|---|
| Văn bản người đọc | `products.name`, `description`, `full_name`, `label` | `utf8mb4_vi_0900_ai_ci` | sắp đúng tiếng Việt; `_ai` cho phép gõ "banh cuon" ra "bánh cuốn" — **là tính năng ở đây** |
| Định danh máy đọc | `slug`, `code`, `qr_token`, `username` | `ascii_bin` | so từng byte; index gọn hơn nhiều |
| Hash | `password_hash`, `pin_hash` | `ascii_bin` | bcrypt là ASCII, **phân biệt hoa/thường bắt buộc** |

**Bẫy về thời điểm.** `ALTER TABLE … CONVERT TO CHARACTER SET` là **rebuild bảng + rebuild mọi index**.
Bảng còn trống ⇒ gần như miễn phí. Có 6 tháng đơn hàng rồi ⇒ phải chạy sau 11h, có backup, và khoá bảng.
Chi phí của việc hoãn tăng theo từng ngày có dữ liệu thật.

**Kiểm chứng khi đóng.**

```bash
# 0 cột định danh/hash còn nằm dưới collation _ci
mysql "$DSN" -N -e "SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema=DATABASE()
    AND column_name IN ('slug','code','qr_token','username','password_hash','pin_hash')
    AND collation_name LIKE '%\_ci';"    # phải = 0
```

---

### F-74

**🟠 Ba nơi dạy dùng `products.is_active` — cột đó không tồn tại** *(2026-08-19)*

**Mệnh đề đang sai.** `CREATE TABLE products` chỉ có `is_available`, `is_featured`, `is_combo` —
**không có `is_active`**. Nhưng ba nơi đều dạy dùng nó:

```bash
sed -n '/CREATE TABLE products/,/^)/p' code/be/migrations/000001_menu.up.sql | grep -c is_active
# → 0
grep -rn 'is_active' design/data_base/02-luat.md design/data_base/03-hien-trang.md \
   code/be/migrations/000005_order_constraints.up.sql
# → 3 hit, cả 3 đều khuyên "món ngừng bán dùng is_active, không DELETE"
```

**Hỏng thành cái gì.** Luật chống xoá cứng món — thứ giữ cho đơn cũ không mất tên món — đang trỏ vào
một cột không có. Session nào làm theo sẽ viết `UPDATE products SET is_active = FALSE` và nhận lỗi SQL.

**Vế thứ hai, quan trọng hơn: hai khái niệm đang bị gộp vào một cột.**

| | Nghĩa | Ai bật/tắt | Tần suất |
|---|---|---|---|
| "Hết món hôm nay" | tạm hết nguyên liệu, mai bán lại | nhân viên quầy, giữa giờ bán | vài lần/tuần |
| "Ngừng bán" | bỏ khỏi menu, đơn cũ vẫn phải đọc được | chủ quán | vài lần/năm |

Gộp một cột ⇒ sáng mai nhân viên bật lại "hết món" là **món đã bỏ menu sống lại** trên web khách.

**Cách sửa đề xuất.** Thêm `is_active BOOLEAN NOT NULL DEFAULT TRUE` (soft delete thật), giữ
`is_available` cho "hết hôm nay". Menu khách lọc `is_active = TRUE`; badge "Hết" bật theo
`is_available = FALSE`. Đây là **quyết định của owner** — phương án (b) "sửa 3 dòng chữ thành
`is_available`" rẻ hơn nhưng bỏ mất vế thiết kế trên.

**Kiểm chứng khi đóng.**

```bash
grep -c 'is_active' code/be/migrations/*.up.sql       # ≥ 1 nếu chọn (a)
grep -rn 'is_active' design/data_base/                 # mọi hit khớp cột thật
```

**Bẫy.** Sửa 3 dòng chữ rồi đóng là **bóp nhỏ finding** ([§7](CLAUDE.md)) — vế thứ hai là *một cột đang
gánh hai nghĩa*, và vế đó không tự mất đi khi sửa chữ.

---

### F-75

**🟠 `design/data_base` lệch `code/be/migrations` ở 2 chỗ đọc được bằng lệnh** *(2026-08-19)*

**Mệnh đề đang sai.** Hai chỗ, cùng một nguyên nhân (tài liệu chép rồi trôi — [§2.1](CLAUDE.md)):

| # | Tài liệu khai | Code thật | Lệnh |
|---|---|---|---|
| a | [01-thiet-ke:159](design/data_base/01-thiet-ke.md) — `pin_code CHAR(60)` | [000002:18](code/be/migrations/000002_tables_staff.up.sql) — `pin_hash CHAR(60)` | `grep -n 'pin_' …` |
| b | [03-hien-trang:69](design/data_base/03-hien-trang.md) — *"Seed `tables` — chưa có bàn nào, chưa sinh `qr_token`"* | [seed.sql:122-133](code/be/migrations/seed.sql) insert **đủ 11 bàn** | `grep -c "REPLACE(UUID()" …` → **11** |

Vế (a): **code đúng hơn** — tên `pin_hash` nói thật rằng đây là bcrypt chứ không phải PIN trần.

**Hỏng thành cái gì.** Vế (b) nguy hơn một lỗi chính tả: nó **che mất [F-72](#f-72)**. Ai đọc
`03-hien-trang` sẽ tưởng token chưa sinh nên chưa cần lo bảo mật, trong khi seed **đang sinh token yếu**.
Tài liệu không chỉ sai — nó sai theo hướng làm người đọc yên tâm.

**Đã kiểm vế còn lại của cùng bảng đó.** *"Seed `staff` — chưa có tài khoản chủ quán"* là **đúng**:

```bash
grep -c 'INSERT INTO staff' code/be/migrations/seed.sql   # → 0
```

**Cách sửa đề xuất.** Sửa (a) thành `pin_hash`; sửa (b) thành *"đã seed 11 bàn, nhưng `qr_token` sinh
bằng `UUID()` — xem [F-72](#f-72)"*. Cả hai trong **cùng một commit** với dòng `Cập nhật` mới ([§10](CLAUDE.md)).

**Kiểm chứng khi đóng.**

```bash
grep -c 'pin_code' design/data_base/01-thiet-ke.md          # phải = 0
grep -n 'chưa có bàn nào' design/data_base/03-hien-trang.md # phải rỗng
```

---

### F-76

**🟠 `TEST_DB_DSN` mẫu thiếu `loc=` — test đọc `TIMESTAMP` lệch đúng 7 tiếng** *(2026-08-19)*

**Mệnh đề đang sai.**

| Nơi | DSN |
|---|---|
| [.env.example:9](.env.example) | `…?parseTime=true&charset=utf8mb4&loc=Asia%2FHo_Chi_Minh` ✅ |
| [testdb.go:7](code/be/internal/platform/testdb/testdb.go) | `…?parseTime=true&charset=utf8mb4` ❌ **thiếu `loc`** |

`go-sql-driver/mysql` mặc định `loc=UTC`. Server chạy `--default-time-zone=+07:00`
([docker-compose.yml:23](deploy/docker-compose.yml)) ⇒ cùng một hàng `TIMESTAMP`, production đọc ra
`06:30 +07`, test đọc ra `06:30 UTC`. **Lệch đúng 7 tiếng** — đúng con số mà
[prompt-fullstack §4.7](project_preparation/prompt-fullstack.md) cảnh báo.

**Vì sao chưa cháy.** Chưa có test nào so mốc thời gian tuyệt đối. Nhưng test **đầu tiên** kiểm luật giờ
bán 6h–11h sẽ đỏ — hoặc tệ hơn, **xanh nhầm** — mà không ai đoán được vì sao.

**Ghi nhận phần làm đúng.** `--default-time-zone=+07:00` (offset cố định thay vì `Asia/Ho_Chi_Minh`) là
lựa chọn **đúng**, không phải ẩu: Việt Nam không có DST từ 1975, nên offset cố định là tương đương *và*
không phụ thuộc bảng timezone của MySQL (thứ phải nạp bằng `mysql_tzinfo_to_sql`, thiếu thì
`CONVERT_TZ()` âm thầm trả `NULL`). Sai chỉ nằm ở DSN của test.

**Cách sửa đề xuất.** Thêm `&loc=Asia%2FHo_Chi_Minh` vào dòng ví dụ trong `testdb.go` **và** vào
`TEST_DB_DSN` mẫu ở [Makefile:18](Makefile). Kèm **một test** so mốc giờ tuyệt đối, nếu không thì lần
sau vẫn không lệnh nào bắt được.

**Kiểm chứng khi đóng.**

```bash
grep -c 'loc=Asia' code/be/internal/platform/testdb/testdb.go Makefile   # cả hai ≥ 1
make test-int TEST_DB_DSN='…'   # test so giờ xanh
```

---

### F-77

**🟠 Luật "Lượng nhân chỉ hiện khi nhân ≠ Chay" chỉ nằm một nửa trong dữ liệu** *(2026-08-19)*

**Mệnh đề đang sai.** `product_option_groups.depends_on_option_id` là **một** khoá ngoại ⇒ trỏ được
**đúng một** option. Luật thật của quán là *"hiện khi nhân **≠ Chay**"* — phụ thuộc vào **tập**
{`thit`, `thit_mocnhi`}. Chính [seed.sql:78-80](code/be/migrations/seed.sql) viết ra chỗ hụt:

```
-- depends_on_option_id trỏ tới option 'Thịt' của cùng món (gợi ý cho FE).
-- Luật đầy đủ "chỉ áp dụng khi nhân != chay" nằm ở service/pricing.go,
-- vì nhóm này phải hiện với CẢ 'Thịt' lẫn 'Thịt + mộc nhĩ'.
```

Hai vấn đề trong ba dòng đó:

1. **"gợi ý cho FE"** — một cột trong DB tự nhận mình chỉ là gợi ý, đúng lúc
   [02-luat](design/data_base/02-luat.md) mở đầu bằng *"DB là tầng cuối cùng còn giữ được dữ liệu đúng khi
   BE có bug. Mọi ràng buộc quan trọng phải nằm ở đây, không chỉ ở Go."*
2. **`service/pricing.go` không còn tồn tại** sau lần chuyển module-first (`9b4b883`). File thật là
   [code/be/internal/menu/pricing.go](code/be/internal/menu/pricing.go). Con trỏ duy nhất từ dữ liệu tới
   nửa luật còn lại **đang trỏ vào chỗ trống** — cùng họ [F-70](#f-70).

**Hỏng thành cái gì.** [prompt-fullstack §4.6](project_preparation/prompt-fullstack.md) xếp
*"chọn `Chay` + `Nhiều nhân` phải bị TỪ CHỐI"* vào loại **vi phạm là làm lại**, với lý do nghiệp vụ: bếp
nhận phiếu mâu thuẫn là hỏng món. Luật đó hiện được bảo vệ bằng **một dòng comment trong file `.sql`**.
Ai sửa seed mà không đọc code Go sẽ thấy `depends_on_option_id` trỏ `thit` và tưởng đó là toàn bộ luật.

**Cách sửa đề xuất.**

```sql
CREATE TABLE option_group_dependencies (
  group_id            BIGINT UNSIGNED NOT NULL,   -- nhóm 'Lượng nhân'
  required_option_id  BIGINT UNSIGNED NOT NULL,   -- 'thit' HOẶC 'thit_mocnhi'
  PRIMARY KEY (group_id, required_option_id)
);
-- nhóm hiện khi ÍT NHẤT MỘT required_option được chọn; không dòng nào = luôn hiện
```

Thêm loại nhân thứ 4 sau này chỉ là **một dòng**, không phải sửa code Go.

**Rẻ hơn nếu chưa muốn đổi schema:** ít nhất viết **một test** đóng đinh **cả hai** vế — `(chay, nhieu)`
bị từ chối **và** `(thit_mocnhi, nhieu)` được chấp nhận.

**Kiểm chứng khi đóng.**

```bash
grep -n 'service/pricing.go' code/be/migrations/seed.sql   # phải rỗng
cd code/be && go test ./internal/menu/ -run 'Nhan|LuongNhan' -v   # cả 2 vế xanh
```

**Bẫy.** Chỉ sửa đường dẫn trong comment rồi đóng = bỏ mất vế mô hình (vế 1).

---

### F-78

**🟡 Luật "tiền là số nguyên" có query gác nhưng không lệnh nào chạy nó** *(2026-08-19)*

**Mệnh đề đang sai.** [02-luat §3](design/data_base/02-luat.md) viết sẵn query `information_schema` bắt
mọi cột `%price%`/`%total%`/`%amount%`/`%fee%` không thuộc kiểu nguyên, kèm câu *"Query trả về dòng nào là
CI đỏ"* và *"thêm vào CI, chạy trên DB sau migration"*. Nhưng:

```bash
grep -c 'information_schema' Makefile    # → 0
```

Không target `make` nào gọi nó. [CI gọi lại `make`](CLAUDE.md) ([§2](CLAUDE.md)) ⇒ query này **chưa bao
giờ chạy**.

**Đây đo cái gì.** Đo **chỗ hở của lệnh gác**, không đo dữ liệu sai — hiện **chưa cột tiền nào sai**
(`base_price`, `price_delta`, `unit_price`, `line_total`, `total`, `amount` đều `INT`/`INT UNSIGNED`).
Finding vẫn hợp lệ theo [§7](CLAUDE.md): mệnh đề *"luật này đang được gác"* là **sai ngay bây giờ**.

**Hỏng thành cái gì.** Cùng họ [F-66](#f-66) và [F-69](#f-69): luật viết ra mà không lệnh nào đo thì nó
là ý kiến, không phải luật. Migration thứ 6 thêm một cột `DECIMAL` sẽ đi lọt trong im lặng.

**Cách sửa đề xuất.** Một target trong [Makefile](Makefile) chạy query và trả EXIT≠0 khi có dòng, gắn vào
`make check`. Nên gộp cùng lượt với `make check-docs` của `T-92`.

**Kiểm chứng khi đóng.**

```bash
grep -c 'information_schema' Makefile     # ≥ 1
# cố tình thêm 1 cột DECIMAL vào DB test ⇒ target phải đỏ
```

**Bẫy.** Chạy tay một lượt rồi đóng = tái phát ([F-41](#f-41)): lệnh gác phải nằm trong `make`.
