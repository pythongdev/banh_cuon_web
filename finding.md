# Finding — tổng hợp toàn bộ phát hiện qua các session

> Cập nhật **2026-08-12**. Gom mọi phát hiện từ 5 session làm việc trên repo này về **một chỗ có ID cố định**,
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

| ID | Mức | Finding | Lane | Trạng thái | Chặn việc gì | Context |
|---|---|---|---|---|---|---|
| [F-01](#f-01) | 🔴 | `open_key` vẫn chỉ tính `status='open'` trong migration thật | DB | ✅ ĐÓNG | — | — |
| [F-22](#f-22) | 🔴 | Repo có `.git` nhưng **0 commit** | DEVOPS | ✅ ĐÓNG | — | — |
| [F-27](#f-27) | 🔴 | Chưa có backup, chưa từng restore thử | DEVOPS | 🔓 MỞ | Chạy thật ở quán | **Nạp:** [quality/04](quality/04-devops.md) · [step.md Bước 6](step.md) · **Đã chốt:** 3 việc bắt buộc khi có backup, liệt kê ở [mục F-27](#f-27) · **Đóng đúng:** restore **thật** vào DB tạm rồi đối chiếu số đơn + doanh thu với sổ giấy; dump `gzip -t` xanh, size > 10KB, **nằm ngoài VPS** · **Bẫy:** viết xong script mà chưa restore lần nào = chưa đóng |
| [F-02](#f-02) | 🟠 | `session.total` là cache, chưa có `RecalcSession` | BE | 🔓 MỞ | `service/order.go`, checkout | **Nạp:** [quality/00 §1 bất biến I2](quality/00-system-design.md) · [F-16](#f-16) · **Đã chốt:** 3 lớp phải làm **cả ba**, mô tả ở [mục F-02](#f-02) · **Đóng đúng:** đúng **một** hàm `RecalcSession(ctx, tx, sessionID)` ghi `subtotal/discount/total`, checkout tính lại từ đầu không tin cache, query đối chiếu I2 ra **0 phiên lệch** sau test huỷ/sửa món |
| [F-03](#f-03) | 🟠 | Bàn `free` ⟺ phiên chưa đóng — hai nguồn sự thật (I8) | NON-CODE+BE ⚠️ | 🔓 MỞ | Luồng dọn bàn | **Nạp:** [quality/00 §1 bất biến I8](quality/00-system-design.md) · [000002_tables_staff.up.sql](be/migrations/000002_tables_staff.up.sql) · **Đã chốt:** hai hướng đã liệt kê ở [mục F-03](#f-03), việc còn lại là **chọn một** · **Đóng đúng:** hướng đã chọn ghi vào [design/data_base/01-thiet-ke.md](design/data_base/01-thiet-ke.md), code theo đúng nó, query đối chiếu I8 ra **0 bàn lệch** |
| [F-05](#f-05) | 🟠 | 3 việc trong scope chưa có thiết kế | NON-CODE | 🔓 MỞ | Luồng ship, quầy sửa/huỷ món | **Nạp:** [00-scope.md](project_preparation/00-scope.md) · bảng 3 dòng ở [mục F-05](#f-05) · **Đã chốt:** cả 3 việc đã có đề xuất sẵn — không phải nghĩ lại từ đầu · **Đóng đúng:** 2 việc đầu (đóng gói, sửa/huỷ món) thành mục thật trong [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md) đủ chi tiết để code thẳng; việc gộp/tách phiếu ghi rõ **hoãn sang v2** |
| [F-06](#f-06) | 🟠 | `order_tasks.status` có `waiting` chưa ai định nghĩa | NON-CODE+DB ⚠️ | 🔓 MỞ *(đã có đề xuất chốt)* | Nổ combo thành việc bếp | **Nạp:** [README quy tắc #5](README.md#quy-tắc-không-được-phá) · [000003_orders.up.sql:67](be/migrations/000003_orders.up.sql#L67) · **Đã chốt:** bảng `channel → task sinh ở đâu` + 2 hệ quả nằm sẵn ở [mục F-06](#f-06) · **Đóng đúng:** bảng đó thành **comment của `ENUM` trong migration**, kèm màn trạm query `IN ('todo','doing')` và đồng hồ chờ đếm từ lúc lên `todo` · **Bẫy:** chốt xong chỉ ghi vào tài liệu thì người viết code không thấy |
| [F-07](#f-07) | 🟠 | `orders.status` 8 giá trị, không có bảng chuyển trạng thái | BE | 🔓 MỞ | `service/order.go` | **Nạp:** [000003_orders.up.sql](be/migrations/000003_orders.up.sql) (8 giá trị `ENUM`) · [status/02](status/02-backend.md) · **Đóng đúng:** map `from → []to` ở tầng service + test chứng minh bước nhảy sai bị **chặn** (`pending → completed` phải lỗi) · **Bẫy:** `order_status_history` chỉ ghi lịch sử, không chặn — ghi log rồi cho qua là chưa đóng |
| [F-08](#f-08) | 🟠 | Ràng buộc ẩn: BE **chỉ chạy 1 instance** vì SSE in-memory | DEVOPS | 🔓 MỞ | Compose prod | **Nạp:** [step.md Bước 6](step.md) · code SSE ở [be/internal/handler](be/internal/handler) · **Đã chốt:** muốn scale ngang phải có Redis pub/sub trước — không thương lượng lại ở đây · **Đóng đúng:** `docker-compose.prod.yml` có comment cảnh báo **ngay cạnh service `be`**, cấm `replicas > 1` · **Bẫy:** ghi trong tài liệu là chưa đóng, người thêm `replicas` không đọc tài liệu |
| [F-12](#f-12) | 🟠 | `seed.sql` thiếu `staff` và `tables` (không có `qr_token`) | DB | 🔓 MỞ | Auth, toàn bộ luồng QR | **Nạp:** [be/migrations/seed.sql](be/migrations/seed.sql) · [000002_tables_staff.up.sql](be/migrations/000002_tables_staff.up.sql) · **Đóng đúng:** `make test-int` trên DB vừa seed đếm ra ≥ 1 `staff` có PIN hash + 11 `tables`, **mỗi bàn một `qr_token`** · **Bẫy:** test của [F-01](#f-01) đang phải tự tạo bàn tạm vì thiếu seed — đóng đúng thì gỡ được đoạn đó |
| [F-16](#f-16) | 🟠 | Chưa có tầng `internal/service/` | BE | 🔓 MỞ | Đặt đơn (mảnh khoá) | **Nạp:** [be/AGENTS.md](be/AGENTS.md) · [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md) · [design/backend/02-luat](design/backend/02-luat.md) · **Đã chốt:** chuỗi 5 việc trong **một** transaction, viết sẵn ở [mục F-16](#f-16) · **Đóng đúng:** `make check` xanh + test đi trọn transaction đó (product → `CalcItemPrice` → `orders`/`order_items`/`order_item_options` → nổ `order_tasks` → `order_status_history`), lỗi giữa chừng rollback sạch · **Bẫy:** nhét logic vào handler ⇒ QR/POS/bếp mỗi nơi chép lại một bản |
| [F-17](#f-17) | 🟠 | Cột snapshot đã có, **code ghi chưa có** | BE | 🔓 MỞ | Đúng đắn báo cáo doanh thu | **Nạp:** [README quy tắc #2](README.md#quy-tắc-không-được-phá) · [000003_orders.up.sql](be/migrations/000003_orders.up.sql) · **Đóng đúng:** test đặt đơn → đổi `base_price` sản phẩm → đọc lại đơn cũ, `product_name`/`unit_price`/`line_total` **không đổi**. Đóng cùng [F-16](#f-16) |
| [F-18](#f-18) | 🟠 | Chưa có test đồng thời chứng minh `open_key` chặn thật | BE | 🔓 MỞ | Nghiệm thu F-01 | **Nạp:** [session_openkey_integration_test.go](be/internal/store/session_openkey_integration_test.go) — phần tuần tự đã xong · 4 luồng đồng thời ở [mục F-18](#f-18) · **Đóng đúng:** 10 goroutine cùng `OpenSession(tableID)` chạy `-race` → **đúng 1 thành công, 9 nhận lại phiên đang mở**, DB chỉ 1 phiên · **Bẫy:** khai 4 luồng thì đóng 4, hoặc đóng 1 và ghi rõ còn nợ 3 (§7) |
| [F-20](#f-20) | 🟠 | Chưa có `openapi.yaml` | BE | 🔓 MỞ | Sinh type FE | **Nạp:** [be/internal/handler](be/internal/handler) — các endpoint **đang chạy thật** · [quality/03](quality/03-frontend.md) · **Đóng đúng:** `be/api/openapi.yaml` validate được và FE sinh type từ nó **không sửa tay dòng nào** · **Bẫy:** tả endpoint chưa tồn tại = lời hứa, không phải hợp đồng kiểm chứng được (§8) |
| [F-23](#f-23) | 🟠 | Chưa có `Makefile` — `make check` không tồn tại | DEVOPS | ✅ ĐÓNG | — | — |
| [F-24](#f-24) | 🟠 | Chưa có `.golangci.yml`, chưa lint lần nào | BE | ✅ ĐÓNG | — | — |
| [F-35](#f-35) | 🟠 | Migration + test đóng [F-01](#f-01) **chưa vào git**, chỉ nằm trên working tree | DB+BE ⚠️ | ✅ ĐÓNG | — | — |
| [F-25](#f-25) | 🟠 | Chưa có CI | DEVOPS | 🔓 MỞ | — | **Nạp:** [quality/04 §3](quality/04-devops.md) · [Makefile](Makefile) · **Đã chốt:** CI **gọi lại** `make check` — một chỗ định nghĩa, hai nơi dùng · **Đóng đúng:** workflow gọi đúng `make check` + **1 lần chạy xanh trên remote** · **Bẫy:** chép lệnh sang YAML là đẻ nhà thứ hai (§2.1); còn bị chặn bởi vế "chưa có remote" của [F-22](#f-22) |
| [F-26](#f-26) | 🟠 | `.down.sql` viết rồi nhưng **chưa từng chạy thử** | DEVOPS | 🔓 MỞ | Rollback migration | **Nạp:** [Makefile](Makefile) · [be/migrations/](be/migrations/) — 4 cặp up/down · **Đóng đúng:** `up → down -all → up → seed` chạy trọn vòng trên DB sạch, assert **8 món** · **Bẫy:** đây là thao tác của 7h sáng đang cháy, phải xanh ngay lần bấm đầu; seed hiện chỉ có menu ([F-12](#f-12)) nên đừng assert bàn |
| [F-30](#f-30) | 🟠 | Frontend 0% — chưa có thư mục `fe/` | FE | 🔓 MỞ | Toàn bộ trải nghiệm khách | **Nạp:** [fe/AGENTS.md](fe/AGENTS.md) · [quality/03](quality/03-frontend.md) · [step.md Bước 4](step.md) · **Đã chốt:** thứ tự 4 bước ở [mục F-30](#f-30); nhóm route `(shop)/menu` làm được ngay, 3 nhóm còn lại bị BE chặn · **Đóng đúng:** `npm run build` + `tsc --noEmit` xanh và trang `menu` gọi **API thật** · **Bẫy:** mock BE cho xong là cấm (§8) — type phải sinh từ [F-20](#f-20) |
| [F-36](#f-36) | 🟠 | Bước ĐIỂM LÙI (§3) không thi hành được: §3 đòi sạch toàn repo, §11 cấm dọn hộ lane khác | NON-CODE | ✅ ĐÓNG *(vế nguyên nhân; vế kết quả đo ở `T-60`)* | — | **Nạp:** [CLAUDE.md §3](CLAUDE.md) + [§11](CLAUDE.md) — đúng 2 mục, đừng đọc cả file · **Đã chốt:** mâu thuẫn và 2 cách lách đã dùng đều mô tả sẵn ở [mục F-36](#f-36) · **Đóng đúng:** phạm vi "sạch" bám theo lane đã khai ở §1, sửa **tại chỗ không thêm dòng**, `wc -l < CLAUDE.md` ≤ 175, và 6 commit sau không session nào phải tự chế cách lách |
| [F-42](#f-42) | 🟠 | **Nhiều session cùng ghi một cây làm việc** — không luật nào cấm, không lệnh nào bắt | NON-CODE | 🔓 MỞ | Mọi session: điểm lùi (§3) và `git add` từng đường dẫn (§11) đều mất tác dụng | **Nạp:** [CLAUDE.md §6](CLAUDE.md) + [§11](CLAUDE.md) — đúng 2 mục · các ca đã đo ở [mục F-42](#f-42) (đếm: `grep -c '^> \*\*Ca thứ' finding.md`) · **Đã chốt:** đây là **nguyên nhân** của `F-35` và của tỉ lệ sổ/code, không phải hệ quả — chẩn đoán ở [project_issue.md](project_preparation/project_issue.md) `P-14` · **Đóng đúng:** một luật thi hành được (một session một cây, **hoặc** worktree riêng mỗi lane) **và** một lệnh phát hiện được vi phạm; rồi 10 commit liên tiếp không ca nào tái diễn · **Bẫy:** luật tự giác không đóng được finding này — chính §6/§11 đã cấm sẵn mà 3 ca vẫn xảy ra |
| [F-39](#f-39) | 🟠 | §4 bắt chép **một** sự thật vào 4–7 nơi, mâu thuẫn §2.1 — sổ ăn 80% mọi thay đổi | NON-CODE | ✅ ĐÓNG | — | — |
| [F-10](#f-10) | 🟡 | Ba phiên bản `open_key` khác nhau ở ba tài liệu | NON-CODE | ✅ ĐÓNG | — | — |
| [F-11](#f-11) | 🟡 | Index đề xuất trong `design/data_base/02-luat.md` lệch index thực tế | NON-CODE | 🔓 MỞ | — | **Nạp:** [02-luat](design/data_base/02-luat.md) · `SHOW INDEX FROM <bảng>` trên DB đang chạy · **Đóng đúng:** mỗi index trong tài liệu khớp migration thật, **hoặc** bị thay bằng lệnh đọc ra index · **Bẫy:** danh sách chép tay hỏng ngay ở migration sau (§10) |
| [F-13](#f-13) | 🟡 | README ghi "26 unit test", thực tế **32 case** | NON-CODE | 🔓 MỞ | — | **Nạp:** [README §Test](README.md#test) · số thật lấy bằng lệnh đếm · **Đóng đúng:** README ghi **lệnh đếm** thay cho con số (§10) · **Bẫy:** sửa 26 → 32 là đóng sai — tuần sau lại lệch và finding phải mở lại |
| [F-14](#f-14) | 🟡 | Cổng fallback compose `3308/8081` lệch `.env`/README `3306/8080` | DEVOPS | ✅ ĐÓNG | — | — |
| [F-15](#f-15) | 🟡 | `FE_HOST_PORT` khai báo nhưng compose không có service `fe` | DEVOPS | 🔓 MỞ | Chạy FE bằng Docker | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) · [.env.example:17](.env.example#L17) · **Đóng đúng:** có service `fe` dùng thật biến đó và `make up` mở được trang, **hoặc** gỡ biến khỏi `.env.example` · **Bẫy:** chặn bởi [F-30](#f-30) — chưa có FE thì chọn vế gỡ biến, đừng viết service rỗng |
| [F-19](#f-19) | 🟡 | `JWT_SECRET`/`QR_SECRET`/`TELEGRAM_*` đọc vào config, chưa code nào dùng | BE | 🔓 MỞ | — | **Nạp:** [be/internal/config](be/internal/config) · **Đóng đúng:** cả 3 nhóm secret có code dùng thật (auth · sinh token bàn · báo đơn ship), **hoặc** bị gỡ khỏi config · **Bẫy:** "đã có trong env" ≠ "đã chạy" |
| [F-21](#f-21) | 🟡 | Chưa có rate limit và `request_id` trong log | BE | 🔓 MỞ | Chống spam QR, debug sự cố | **Nạp:** [be/cmd/server/main.go:120](be/cmd/server/main.go#L120) · [design/backend/02-luat](design/backend/02-luat.md) · **Đóng đúng:** một `request_id` truy được qua **nhiều dòng log** của cùng request; test bắn quá hạn mức theo token bàn (vd 6 đơn/5 phút) → **429**; `/staff/login` chặn brute force PIN 4 số |
| [F-28](#f-28) | 🟡 | Log plaintext, chưa xoay vòng | DEVOPS | 🔓 MỞ | Ổ đĩa VPS | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) mục `logging:` · **Đóng đúng:** log có trần dung lượng + số file, đọc ra được từ container đang chạy · **Bẫy:** đi kèm [F-21](#f-21) — xoay vòng mà log không có `request_id` thì vẫn không truy được sự cố |
| [F-29](#f-29) | 🟡 | Build tại chỗ, không tag theo git SHA → không rollback 30s | DEVOPS | 🔓 MỞ | Quy trình deploy | **Nạp:** [quality/04 §6](quality/04-devops.md) · **Đóng đúng:** image mang tag = git SHA và **bấm giờ rollback thật** về SHA trước ≤ 30 giây · **Bẫy:** chỉ cần khi đã có production; cần [F-22](#f-22) trước — không có commit thì không có SHA để tag |
| [F-31](#f-31) | 🟡 | Ràng buộc UI đã chốt là **nghiệp vụ**, dễ bị coi là gu thẩm mỹ | FE | 🔓 MỞ | Trang `menu/[slug]` | **Nạp:** 4 ràng buộc ở [mục F-31](#f-31) · [step.md Bước 4](step.md) · **Đã chốt:** cả 4 là **yêu cầu nghiệp vụ**, không mở lại bằng lý do thẩm mỹ · **Đóng đúng:** cả 4 thành **test tự động** (chọn Chay ⇒ hàng "Lượng nhân" biến mất hẳn; nút to không dropdown; task quá 7 phút đổi đỏ; nút disable khi đang gửi) · **Bẫy:** ghi vào checklist review là chưa đóng |
| [F-33](#f-33) | 🟡 | `AGENTS.md` được khai là "tự nạp" — Claude Code 2.1.131 **không** nạp tên file đó | NON-CODE | 🔓 MỞ | Mọi quyết định dựa trên "luật lane tự vào context" | **Nạp:** [CLAUDE.md §1](CLAUDE.md) · 5 file `AGENTS.md` của các lane · **Đóng đúng:** chứng minh bằng **một session thật** rằng luật lane vào được context, **hoặc** sửa chữ cho khớp hành vi thật (§1 bắt mở tay) · **Bẫy:** đóng bằng "đọc lại thấy ổn" là cấm (§7) — phải có phiên chạy thật |
| [F-34](#f-34) | 🟡 | [design/backend/02-luat §1](design/backend/02-luat.md) chép mẫu `.golangci.yml` **schema v1**, file thật là v2 | NON-CODE | 🔓 MỞ | Ai chép theo thước sẽ được config linter không chạy | **Nạp:** [design/backend/02-luat §1](design/backend/02-luat.md) · [be/.golangci.yml](be/.golangci.yml) · **Đóng đúng:** `grep -c "linters-settings" design/backend/02-luat.md` = 0 — khối YAML chép tay thay bằng **link tới file thật** + lý do chọn bộ linter · **Bẫy:** cập nhật khối YAML cho đúng v2 là đóng sai, nó sẽ lệch lần nữa (§2.1) |
| [F-37](#f-37) | 🟡 | `make lint` chỉ kiểm golangci-lint **có tồn tại**, không ghim version → hai máy "lint xanh" bằng hai bộ linter khác nhau | DEVOPS | 🔓 MỞ | Ý nghĩa của `make check` | **Nạp:** target `lint` trong [Makefile](Makefile) · [be/.golangci.yml](be/.golangci.yml) — version cài đã ghi ở đó · **Đóng đúng:** `make lint` in ra version đang dùng và **dừng có báo lỗi** khi lệch version đã ghim |
| [F-38](#f-38) | 🟡 | Nâng `mysql:8.0` → `8.4` là **một chiều**; mới diễn tập trên volume dev, chưa trên dữ liệu thật | DEVOPS | 🔓 MỞ | Ngày nâng MySQL trên VPS | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) · ghi chú ở [mục F-38](#f-38) · **Đóng đúng:** diễn tập nâng trên **bản sao dữ liệu thật**, giữ dump 8.0 làm đường lùi, chạy ngoài giờ bán 6h–11h · **Bẫy:** volume dev rỗng nâng trơn tru không chứng minh được gì; hạ cấp ngược thì không có đường |
| [F-40](#f-40) | 🟡 | [status/02-backend.md:3](status/02-backend.md#L3) ghi `Go 1.25`, [be/go.mod](be/go.mod) là `1.26.0` — file **sửa cùng ngày** ở `T-45` mà vẫn lệch | BE | 🔓 MỞ | — | **Nạp:** [status/02-backend.md:3](status/02-backend.md#L3) — đúng 1 dòng · `awk '/^go /{print $2}' be/go.mod` · **Đã chốt:** `make status` đã có sẵn phép đối chiếu này, không cần nghĩ lại cách đo · **Đóng đúng:** `make status` mục *LỆCH PHIÊN BẢN* ra `✅` · **Bẫy:** sửa `1.25 → 1.26` là đóng sai, lần nâng Go sau lại lệch — bỏ hẳn số version khỏi dòng đó, ai cần thì đọc `go.mod` (§10) |
| [F-41](#f-41) | 🟡 | Biên nhận dạng *"grep ra 0 hit danh sách chuỗi cũ"* không chứng minh được đồng bộ — nó là **allowlist**, chỉ phủ những chuỗi đã nghĩ ra | NON-CODE | 🔓 MỞ | Mọi task dọn tài liệu hàng loạt | **Nạp:** biên nhận `T-45` trong [task.md](task.md) · [scripts/status.sh](scripts/status.sh) mục *LỆCH PHIÊN BẢN* · **Đã chốt:** ca cụ thể là [F-40](#f-40) — `T-45` grep `golang:1\.25` (chuỗi image) nên `Go 1.25` (văn xuôi) sống sót, biên nhận vẫn báo **0 hit** · **Đóng đúng:** hai kiểm tra của `make status` (*lời khai* + *lệch phiên bản*) chạy trong `make check` và **đỏ được**: cố ý ghi sai một dòng → `make check` exit ≠ 0 · **Bẫy:** thêm chuỗi mới vào danh sách grep là vá đúng cái đang hỏng — phải đổi sang **derive từ nguồn thật** |
| [F-43](#f-43) | 🟡 | [be/AGENTS.md:5](be/AGENTS.md#L5) trỏ `migrations/AGENTS.md` — file đã dời sang [design/data_base/04-yeu-cau.md](design/data_base/04-yeu-cau.md) (2026-08-12), link **gãy** | BE | 🔓 MỞ | Lane BE mở gói làm việc, không tìm ra luật lane DB | **Nạp:** [be/AGENTS.md:5](be/AGENTS.md#L5) — đúng 1 dòng · **Đã chốt:** nhà mới là `design/data_base/04-yeu-cau.md`, đường dẫn tương đối từ `be/` là `../design/data_base/04-yeu-cau.md` · **Đóng đúng:** `make status` mục *KIỂM TRA LỜI KHAI* không còn dòng `be/AGENTS.md → migrations/AGENTS.md` · **Bẫy:** NON-CODE gây ra nhưng **không được tự sửa** — `be/AGENTS.md` là file lane BE (§2.4), sửa hộ là đúng thói quen đã sinh ra [F-42](#f-42) |
| [F-44](#f-44) | 🟡 | Dời 4 file DB xong nhưng `be/migrations/` **không còn `AGENTS.md`** — mất cơ chế "vào thư mục nào nạp luật thư mục đó" | NON-CODE | ✅ ĐÓNG | — | — |
| [F-45](#f-45) | 🟡 | [02-luat §2](design/data_base/02-luat.md) đòi `CHECK (quantity > 0)` cho `order_items`/`order_tasks` — migration thật không có, `UNSIGNED` chỉ chặn âm, **không chặn 0** | DB | ✅ ĐÓNG | — | — |
| [F-46](#f-46) | 🟡 | `order_items.product_id` **không có FK** — mâu thuẫn [02-luat §2](design/data_base/02-luat.md) "FK đầy đủ tất cả bảng con", trong khi §7 cùng file đã cấm `DELETE FROM products` | DB | ✅ ĐÓNG | — | — |
| [F-47](#f-47) | 🟡 | `orders.channel` × `fulfillment` không có CHECK chéo — DB nhận tổ hợp vô nghĩa như `(qr_table, delivery)` | DB | ✅ ĐÓNG | — | — |
| [F-48](#f-48) | 🟡 | Luật "Lượng nhân hiện khi nhân **≠ Chay**" chỉ nằm trong [groupApplicable()](be/internal/menu/pricing.go#L171) — `depends_on_option_id` chỉ trỏ được option `thit`; FE đọc cột này sẽ **ẩn nhầm** nhóm khi khách chọn `thit_mocnhi` | FE | 🔓 MỞ | Trang `menu/[slug]` ([F-30](#f-30)) | **Nạp:** [pricing.go:166-176](be/internal/menu/pricing.go#L166-L176) — comment trên hàm tự khai hạn chế · [F-31](#f-31) · **Đóng đúng:** hợp đồng [F-20](#f-20) mang luật hiển thị (server tính sẵn, hoặc spec ghi thành quy tắc) + test FE chọn Thịt + mộc nhĩ → hàng Lượng nhân **vẫn hiện** · **Bẫy:** không lệnh nào đỏ — BE chỉ từ chối option **thừa**, không ai bắt lỗi option bị FE **giấu**; khách không gọi được "nhiều nhân", thu thiếu 1.000–4.000đ/suất im lặng |
| [F-49](#f-49) | 🟡 | Dòng khai lane (§1) bị bỏ qua **im lặng** — session `T-64` định tuyến đúng nhưng không khai, không lệnh nào đỏ | NON-CODE | 🔓 MỞ | Owner mất chốt chặn định tuyến ở dòng đầu; người chấm mất chỉ báo — [F-44](#f-44) phải đo lại vì đúng vụ này | **Nạp:** mục [F-49](#f-49) · [CLAUDE.md §1](CLAUDE.md) đoạn *"Mở lời bằng một dòng khai báo"* · **Đóng đúng:** cơ chế **đỏ được** khi session thiếu dòng khai (lệnh dò ghim ở mục [F-49](#f-49)), rồi 10 session liền không ca nào thiếu — vế cơ chế chốt cùng `T-57` ([F-42](#f-42)), không phủ được thì tách task riêng · **Bẫy:** viết thêm câu luật nhắc nhở là vô ích — §1 đã bắt sẵn mà session vẫn bỏ qua |
| [F-50](#f-50) | 🟡 | Sau đợt dời BE về `design/backend/` (`T-67`): con trỏ lane khác còn trỏ nhà cũ, `03/04` chưa tạo | BE+DB ⚠️ | 🔓 MỞ | `make status` đỏ mục *LỜI KHAI* tới khi lane BE/DB dọn xong | **Nạp:** [mục F-50](#f-50) — liệt kê từng dòng kèm lệnh đọc lại · **Đã chốt:** NON-CODE **không sửa hộ** (§2.4 — vết xe [F-43](#f-43)); phần BE là `T-68`, phần DB là `T-69` · **Đóng đúng:** `make status` mục *KIỂM TRA LỜI KHAI* hết mọi dòng ghi ở [mục F-50](#f-50) · **Bẫy:** sửa hộ từ session NON-CODE là tái diễn đúng ca [F-42](#f-42)/[F-43](#f-43) đã ghi |
| [F-51](#f-51) | 🟡 | 3 con trỏ sót lại từ đợt dời `T-61` — trỏ nhà cũ ở `step.md`, cộng một số dòng chết trong `CLAUDE.md` | NON-CODE | 🔓 MỞ | Session đọc `T-38`/`T-21` bị dẫn tới mục đã dời đi | **Nạp:** [mục F-51](#f-51) — 3 dòng kèm bản vá và lệnh đọc lại · **Đã chốt:** bản vá đã viết ở `1da4623` rồi **lùi lại** ở commit sau (owner bắt tách, §7 cấm sửa kèm) — `git show 1da4623 -- task.md CLAUDE.md` lấy nguyên · **Đóng đúng:** 3 lệnh đọc lại ở [mục F-51](#f-51) đều đạt, trong **một** commit của `T-70` · **Bẫy:** `CLAUDE.md:32` bỏ hẳn số, thay số mới là đẻ [F-13](#f-13) lần nữa |
| [F-09](#f-09) | 🟢 | Múi giờ đã đúng — giữ test case `23:30 UTC` | BE | 🔓 MỞ | — | **Nạp:** test giờ mở cửa hiện có trong [be/internal](be/internal) · **Đây là finding canh gác**, không phải việc phải làm · **Đóng đúng:** chỉ khi ràng buộc hết ý nghĩa (vd bỏ MySQL khỏi Docker) · **Bẫy:** ai xoá case `23:30 UTC` (= 06:30 VN hôm sau) → quán **MỞ** thì mở lại finding, đừng sửa test cho vừa code |
| [F-32](#f-32) | 🟢 | 5 mẩu dữ liệu thật còn thiếu (STK, ảnh món, logo, địa chỉ, domain) | owner | 🔓 MỞ | Trang thanh toán VietQR | **Nạp:** — **không lane nào tự đóng được**, phải chờ owner cấp 5 mẩu · **Đóng đúng:** đã nhập qua Admin › Cài đặt và trang thanh toán sinh QR **quét được bằng app ngân hàng thật** · **Bẫy:** chỉ STK chặn thật; 4 mẩu còn lại không chặn code, đừng lấy chúng làm cớ dừng việc |
| [F-04](#f-04) | 🟡 | Sơ đồ ER vẽ thiếu đường `payments → orders` | NON-CODE | ✅ ĐÓNG | — | — |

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
-- be/migrations/000002_tables_staff.up.sql:38  (bản cũ, có lỗi)
open_key BIGINT UNSIGNED GENERATED ALWAYS AS (IF(status = 'open', table_id, NULL)) STORED,
```

[design/data_base/03-hien-trang.md](design/data_base/03-hien-trang.md) cũng ghi ràng buộc này "chặn mỗi bàn tối đa 1 phiên" —
đúng chữ nhưng bỏ sót đúng lỗ hổng.

**Đã đóng bằng** (2026-08-10):
1. [000004_fix_open_key.up.sql](be/migrations/000004_fix_open_key.up.sql) — bỏ `UNIQUE` + cột sinh, tạo lại với
   `IF(status IN ('open','billing'), table_id, NULL)`. Biểu thức cột sinh STORED không sửa tại chỗ được nên phải
   drop rồi add. Có [`.down.sql`](be/migrations/000004_fix_open_key.down.sql) quay về bản cũ.
2. Comment cảnh báo "ĐỪNG COPY DÒNG DƯỚI" ngay tại
   [000002:38](be/migrations/000002_tables_staff.up.sql#L38) — dòng SQL giữ nguyên vì migration đó đã chạy ở máy khác.
3. Test `TestOpenKeyChanPhienThuHaiKhiBanDangBilling`
   ([be/internal/store](be/internal/store/session_openkey_integration_test.go)): mở phiên → `billing` →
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

[000003_orders.up.sql:67](be/migrations/000003_orders.up.sql#L67) cho phép cả hai, nhưng chưa có code nào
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
[000005_order_constraints.up.sql](be/migrations/000005_order_constraints.up.sql) ràng đúng
4 tổ hợp của [00-scope §2](project_preparation/00-scope.md). Kiểm chứng: INSERT
`(channel='qr_table', fulfillment='delivery')` trả `ERROR 3819 … 'chk_order_channel_fulfillment'
is violated`; `make test-int` xanh trên schema mới.

---

## B. Lệch giữa tài liệu và code

### F-10
**🟡 Ba phiên bản `open_key` khác nhau ở ba tài liệu** *(S4 · đóng 2026-08-10, cùng [F-01](#f-01))*

| Nơi | Bản từng ghi | Bây giờ |
|---|---|---|
| [be/migrations/000002:38](be/migrations/000002_tables_staff.up.sql#L38) | `BIGINT`, `IF(status = 'open', table_id, NULL)` ← có lỗi [F-01](#f-01) | giữ nguyên SQL (đã chạy ở máy khác) + comment "ĐỪNG COPY", trỏ sang 000004 |
| [step.md §2.3](step.md) | `BIGINT`, `IF(status IN ('open','billing'), …)` ← bản đúng | giữ, thêm ghi chú schema thật nằm ở 000004 |
| [design/data_base/02-luat.md §2](design/data_base/02-luat.md) | `VARCHAR(64)`, `IF(closed_at IS NULL, CONCAT('T', table_id), NULL)` ← bản thứ ba | chép nguyên văn từ 000004, kèm cảnh báo vì sao không được dùng `closed_at IS NULL` |

Nguồn duy nhất bây giờ là [000004_fix_open_key.up.sql](be/migrations/000004_fix_open_key.up.sql); ba nơi còn lại đều trỏ về nó.
Điều kiện `closed_at IS NULL` ở bản `quality/01` cũ **cũng sai kiểu khác**: phiên `cancelled` chưa set `closed_at` sẽ tiếp tục khoá bàn.

### F-11
**🟡 Index đề xuất lệch index thực tế** *(S4)*

[design/data_base/02-luat.md §5](design/data_base/02-luat.md) đề xuất `table_sessions(closed_at, table_id)`,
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
Cùng nguyên tắc với [config.go:50-58](be/internal/config/config.go#L50-L58) — fail fast lúc khởi động,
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
gốc là thước **trỏ** sang `be/.golangci.yml` chứ đừng chép lại nội dung nó (§2.1).

**Đóng bằng** (`T-40`, lane NON-CODE): thay khối YAML trong design/backend/02-luat.md §1 bằng link tới
[be/.golangci.yml](be/.golangci.yml) + một câu giải thích *vì sao* chọn bộ linter đó. Biên nhận:
`grep -c "linters-settings" design/backend/02-luat.md` = 0.

---

### F-35
**🟠 Bản vá đóng [F-01](#f-01) chưa vào git — chỉ nằm trên working tree** *(S8, 2026-08-11)*

`git ls-files be/migrations/` không có `000004_fix_open_key.up.sql` / `.down.sql`, và
`be/internal/store/session_openkey_integration_test.go` cũng chưa được theo dõi. Cả ba đang là `??`
trong `git status --short`.

Nghĩa là: finding này ghi F-01 **✅ ĐÓNG**, nhưng thứ đóng nó không có trong lịch sử repo. Một
`git clean -fd`, một lần clone sang máy khác, hay đúng cái ổ cứng này hỏng ([F-22](#f-22) còn nợ phần
remote) là **lỗi mất tiền nặng nhất repo quay lại**, trong khi tài liệu vẫn ghi đã vá. Đây chính là
kiểu lệch "tài liệu nói đã sửa mà code chưa" mà [CLAUDE.md §2.2](CLAUDE.md) bắt mở lại finding —
lần này lệch không phải ở code mà ở **chỗ code được lưu**.

Cùng cảnh: `be/AGENTS.md`, `design/data_base/04-yeu-cau.md`, `deploy/AGENTS.md`,
`project_preparation/AGENTS.md`, `CLAUDE.md` — toàn bộ luật lane cũng chưa vào git.

**Đóng bằng** (`T-41`, lane DevOps): commit từng nhóm file theo lane (`git add` đường dẫn cụ thể,
không `-A`). Biên nhận: `git ls-files be/migrations/000004_fix_open_key.up.sql` ra đúng 1 dòng và
`git status --short | grep -c '^??'` = 0 cho các file kể trên.

**Đã đóng bằng** (2026-08-11, S10, commit `c61765e`). Biên nhận:

```
git ls-files be/migrations/000004_fix_open_key.up.sql   → 1 dòng
git ls-files be/internal/store/session_openkey_integration_test.go → 1 dòng
git ls-files CLAUDE.md be/AGENTS.md design/data_base/04-yeu-cau.md deploy/AGENTS.md \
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
[Makefile](Makefile) và [be/.golangci.yml](be/.golangci.yml) — comment thì không thi hành được gì).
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
status/02 1, be/AGENTS.md 1, cộng commit message. Riêng để đánh ✅ cho T-03 phải sửa **6 vị trí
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

**Không được cắt cái gì:** khối *"Đã đóng bằng"* + lệnh kiểm chứng trong mục chi tiết là **bằng
chứng**, không phải sổ thừa — [§4](CLAUDE.md) đòi nó và nó đã bắt được bẫy `max-same-issues`
([F-24](#f-24)). Cắt nhầm chỗ đó là quay về "đóng finding vì đọc lại thấy ổn" mà [§7](CLAUDE.md) cấm.

### F-40

**🟡 `status/02-backend.md:3` ghi `Go 1.25`, `be/go.mod` là `1.26.0`** *(S11, 2026-08-11)*

```bash
awk '/^go /{print $2}' be/go.mod          # → 1.26.0
sed -n '3p' status/02-backend.md          # → ... · Go 1.25, Gin v1.12, ...
```

Dòng đó mang ngày *"Cập nhật 2026-08-11"* và nằm trong file đã được sửa **cùng ngày** bởi `T-45`,
một task tên là *"đồng bộ version trong tài liệu với stack thật"*. Tức doc lệch **trong vòng vài
giờ**, không tín hiệu nào — đúng dạng hỏng mà [§10](CLAUDE.md) chống. Vì sao nó lọt: [F-41](#f-41).

**Đóng đúng là bỏ số, không phải sửa số.** Header đó không cần biết Go bản mấy; ai cần thì
`go.mod` là nhà. Sửa `1.25 → 1.26` chỉ mua được tới lần nâng Go kế tiếp, và finding này sẽ
phải mở lại — đúng cái bẫy đã ghi sẵn ở [F-13](#f-13).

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
2. **`be/.golangci.yml` mọc ra trong 20 giây** giữa hai lần `git status` — tức có session đang làm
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

> **Ca thứ 5, đo được (2026-08-12, `T-63`): hai session cùng làm một mã task.** Owner giao *"làm T-63"*
> cho một session; session đó `grep` dòng `T-63` lúc HEAD còn `178dc9a` — cột đầu ra là câu ngắn
> *"Một session lane DB thật mở đúng gói…"*. Vài phút sau, đọc lại **đúng dòng đó** thì chữ đã thành
> *"Ngưỡng ghim trước khi chạy"*: commit `8f17feb` (`NON-CODE/T-63: ghim ngưỡng đo F-44`) rơi vào
> **giữa hai lần đọc**, do một session khác cũng đang làm chính `T-63` trên cùng cây. Khác ca 1
> (ảnh chụp hết hạn nói chung): đây là trùng **cả mã task** — bước ĐỊNH VỊ "một task tại một thời điểm"
> (§3) không nguyên tử, cùng họ với ca 4 (hỏng ở nội dung file, không phải ở cây), và cả hai session
> cùng lane NON-CODE nên `git worktree` riêng **mỗi lane** cũng không chặn được — thêm một vế `T-57` phải tính.
> May: session đến sau phát hiện trước khi sửa file, dừng theo §11 (*dừng và báo*), không có commit đôi.

### F-43

Phát hiện 2026-08-12, ngay trong session dời 4 file DB về `design/data_base/`.
`git mv be/migrations/AGENTS.md design/data_base/04-yeu-cau.md` làm gãy dòng 5 của `be/AGENTS.md`:
dòng đó trỏ tới `migrations/AGENTS.md`, đường dẫn không còn tồn tại.

Mọi link khác trong repo đã được đổi trong cùng commit (§10). Dòng này **cố ý để nguyên**:
`be/AGENTS.md` thuộc lane BE, và §2.4 nói sửa file lane khác — kể cả một dòng — là việc của lane đó.
Sửa hộ chính là thói quen mà [F-42](#f-42) đang đo.

Bản vá 1 dòng, lane BE chỉ việc dán:

```
> Lane DB có file riêng: [design/data_base/04-yeu-cau.md](../design/data_base/04-yeu-cau.md).
```

Kiểm chứng: `make status` mục *KIỂM TRA LỜI KHAI* hết dòng `be/AGENTS.md → migrations/AGENTS.md`.

### F-44

Cùng session, cùng nguyên nhân, nhưng đây là **đánh đổi thiết kế** chứ không phải link gãy.

Trước 2026-08-12, `be/migrations/AGENTS.md` nằm ngay cạnh các file `.sql`. Ai mở thư mục đó
là thấy luật của thư mục đó. Sau khi dời, `be/migrations/` chỉ còn `.sql` + `seed.sql`, và
lối vào duy nhất là bảng §1 của [CLAUDE.md](CLAUDE.md).

Cái được: 4 sự thật DB (thiết kế · luật · hiện trạng · yêu cầu) ở chung một nhà, khớp §2 —
trước đó chúng nằm rải ở `step.md`, `quality/`, `status/`, `be/migrations/`, và mỗi lần muốn
biết "DB thế nào" phải mở 4 chỗ.

Cái mất: cơ chế **cục bộ** — vào thư mục nào nạp luật thư mục đó. Nó phụ thuộc hoàn toàn vào
việc §1 có thật sự được đọc hay không, mà đúng câu hỏi đó đang mở ở [F-33](#f-33).

**Dấu hiệu đầu tiên, chưa phải bằng chứng** (2026-08-12, commit `a7dc6c3`): một session rà soát
thiết kế DB mở `F-45`–`F-47` và trích đúng `02-luat §2`, `§7`, `04-yeu-cau luật 1` — tức là **có**
tìm ra nhà mới. Không dùng để đóng finding này, vì không biết session đó cold-start hay được owner
nhắc đường dẫn. `T-63` ghim ngưỡng đo lại trong điều kiện kiểm soát được.

Nên hai finding này gắn nhau: `F-33` xanh thì `F-44` đóng được bằng một session thật;
`F-33` đỏ thì `F-44` phải dựng lại lối vào ở `be/migrations/` bằng cách **không** vi phạm §2.3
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
grep -c 'CONSTRAINT chk' be/migrations/000003_orders.up.sql   # 3: chk_order_dinein, chk_pay_target, chk_settings_singleton
```

`SMALLINT UNSIGNED` chặn số âm nhưng **không chặn 0** — dòng `order_item` quantity 0 vẫn INSERT được.
Vế `CHECK (unit_price >= 0)` cùng bảng luật thì `UNSIGNED` đã phủ, **không** tính là thiếu.
Hai đường đóng (§10 không có lựa chọn thứ ba): migration mới thêm CHECK, hoặc bỏ dòng đòi hỏi
khỏi luật kèm lý do. Đóng ở `T-64`.

**Đóng 2026-08-12 (`T-64`)** — đi đường thêm CHECK: `chk_items_qty` + `chk_tasks_qty` trong
[000005_order_constraints.up.sql](be/migrations/000005_order_constraints.up.sql). Kiểm chứng:
INSERT `quantity=0` vào `order_items` trả `ERROR 3819 … 'chk_items_qty' is violated`, vào
`order_tasks` trả `ERROR 3819 … 'chk_tasks_qty' is violated`; dòng `quantity=1` vẫn vào được;
`make test-int` xanh; vòng `migrate down 1 → up` của 000005 chạy thật (version `5→4→5`, `dirty=0`).

### F-46

Cùng session với [F-45](#f-45). `order_items.product_id` khai cột nhưng **không có FOREIGN KEY** —
`grep 'fk_items' be/migrations/000003_orders.up.sql` ra đúng 1 hit (`fk_items_order`).

Mâu thuẫn nội bộ trong [02-luat.md](design/data_base/02-luat.md): §2 đòi "FK đầy đủ tất cả bảng con",
còn bảng bẫy §7 đã cấm `DELETE FROM products` (dùng `is_active`). Nếu đã cấm xoá thì FK không mất gì
và chặn được `product_id` rác; nếu *cố ý* bỏ FK để snapshot tự đứng thì §2 phải ghi ngoại lệ.
Để nguyên thì session sau sẽ "sửa giúp" theo một trong hai hướng — và hai hướng cho ra hai schema
khác nhau mà không lệnh nào đỏ. Đóng ở `T-64`: chọn một, hai sổ phải khớp.

**Đóng 2026-08-12 (`T-64`) — chọn hướng thêm FK**: `fk_items_product` (RESTRICT mặc định,
không CASCADE) trong [000005_order_constraints.up.sql](be/migrations/000005_order_constraints.up.sql).
Lý do: §7 đã cấm `DELETE FROM products` (ngừng bán = `is_active`), nên FK không cản nghiệp vụ nào,
chỉ chặn `product_id` rác — luật §2 "FK đầy đủ" giữ nguyên, hai sổ khớp mà không cần ghi ngoại lệ.
Kiểm chứng: INSERT `product_id=99999` trả `ERROR 1452 … CONSTRAINT 'fk_items_product'`;
`.down.sql` gỡ cả FK lẫn index MySQL tự sinh cùng tên (đếm `information_schema.STATISTICS` sau
down ra 0).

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
**🔴 Repo có `.git` nhưng 0 commit** *(S3 · S4 kiểm lại · S5 đóng 2026-08-10)*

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
2. Chưa có remote. Repo nằm đúng một chỗ trên máy này ⇒ **về mặt chống mất dữ liệu vẫn bằng không**.
   Ổ cứng hỏng là mất cả 2 commit. Đẩy lên remote riêng tư mới thực sự đóng được rủi ro gốc.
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
1. [be/.golangci.yml](be/.golangci.yml) — đủ 10 linter trên, `errcheck` bật `check-type-assertions`
   + `check-blank`. Đặt ở `be/` chứ không phải gốc repo, đúng như [design/backend/02-luat §1](design/backend/02-luat.md)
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
[store.go:324](be/internal/store/store.go) bị giấu. "Sửa hết cảnh báo" dựa trên một báo cáo bị cắt
là lời nói dối. Config đã tắt cả `max-same-issues` lẫn `max-issues-per-linter`.

**Kiểm chứng:** `make lint` — 7 issues trên commit `d02035e`, `0 issues.` trên `783bbe2`;
`make check` EXIT=0.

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

### F-48

Phát hiện 2026-08-12, cùng session [F-45](#f-45)–[F-47](#f-47) — bẫy nằm ở mối nối DB → API → FE.

Luật scope: "Lượng nhân" hiện khi nhân **≠ Chay**, tức với cả `thit` lẫn `thit_mocnhi`. Nhưng
`product_option_groups.depends_on_option_id` chỉ trỏ được **một** option — seed trỏ vào `thit`.
Luật thật nằm ở [groupApplicable()](be/internal/menu/pricing.go#L171), comment ngay trên hàm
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
⛔ be/AGENTS.md              →  ../quality/02-backend.md      (KHÔNG TỒN TẠI)   — lane BE, T-68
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

## Thứ tự đóng finding

Chọn theo *rủi ro trên mỗi phút bỏ ra*, không theo độ khó:

| Ưu tiên | Finding | Vì sao trước |
|---|---|---|
| ~~1~~ | ~~[F-22](#f-22) `git commit`~~ | ✅ **ĐÓNG** — còn lại: đẩy lên remote riêng tư, vì 2 commit nằm cùng một ổ cứng thì vẫn chưa chống được mất dữ liệu |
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
