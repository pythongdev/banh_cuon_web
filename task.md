# task.md — Việc tiếp theo là gì

> Cập nhật **2026-08-12**. File này nối [status/](status/) (đang có gì) với [step.md](step.md)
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

## Cách đọc cột Lane và Context

Hai cột này trả lời câu hỏi của **session chưa từng đọc repo**: *lấy gì để bắt đầu?*

- **Lane** = lane sở hữu các file task này chạm ([CLAUDE.md §1](CLAUDE.md)). Đây là **khoá tra**:
  §1 mới giữ gói nạp + biên nhận của lane, file này không chép lại (§2.1).
  `A ⚠️+B` = task chạm 2 lane ⇒ vượt kích cỡ [§9](CLAUDE.md), **chẻ trước khi làm**; lane đứng
  trước là lane có biên nhận. Lọc việc của mình: `grep '^| \*\*T-' task.md | grep '| BE |'`.
- **Context** = **đầu vào** của task, ba mẩu, đủ để mở task mà không phải dò lại lịch sử:
  - **Nạp:** file + đúng mục phải đọc trước khi sửa dòng đầu tiên (ngoài gói lane — §1.3 bắt nói lý do trước khi mở file thứ 4).
  - **Đã chốt:** quyết định **đã có nhà**, trỏ tới chứ không chép. Quyết lại một lần nữa là đẻ nhà thứ hai (§2.1).
  - **Bẫy:** chỗ đã cắn hoặc chắc chắn sẽ cắn — thường là lý do task này từng bị làm sai.
- **Context không nói "thế nào là xong"**: vế đó ở cột *Đầu ra kiểm chứng được* (lệnh chạy thật),
  còn định nghĩa XONG chung ở [quality/05](quality/05-checklist.md#a-định-nghĩa-xong--cho-mỗi-tính-năng).
  Đầu vào và đầu ra là hai sự thật khác nhau, mỗi cái một ô.
  *(Cột `Context` của [finding.md](finding.md) gộp thêm vế "đóng thế nào mới là đúng" vì file đó
  **không có** cột đầu ra; ở đây vế ấy đã có nhà riêng nên không gộp — chép vào là nhà thứ hai.)*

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

| # | Lane | Task | Context | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|---|------|---------|----------------|-------------------|------------------------|
| ~~**T-01**~~ ✅ | DEVOPS | `git commit` mốc hiện tại | **Nạp:** [04](status/04-devops.md#thứ-tự-nên-làm) | — | — | `git log --oneline` ra ≥ 1 dòng → **đã đóng [F-22](finding.md#f-22)** (2026-08-10, `b5a7e21`). Còn nợ: **chưa có remote** — 2 commit cùng một ổ cứng thì chưa chống được mất dữ liệu |
| ~~**T-02**~~ ✅ | DEVOPS | `Makefile`: `check = go build && go vet && go test -race` | **Nạp:** [quality/04 §1](quality/04-devops.md) · [04](status/04-devops.md#chưa-có) | T-01 | — | `make check` xanh, `make help` liệt kê 14 target → đóng **[F-23](finding.md#f-23)** (2026-08-10) |
| ~~**T-03**~~ ✅ | BE | `.golangci.yml` + sửa hết cảnh báo | **Nạp:** [quality/02](quality/02-backend.md) | T-02 | [F-23](finding.md#f-23) ✅ | `make lint` 7 issues → `0 issues.`; `make check` = build → vet → lint → test, EXIT=0 → đóng **[F-24](finding.md#f-24)** (2026-08-11, `783bbe2`) |
| ~~**T-36**~~ ✅ | DB | **Migration `000004_fix_open_key`**: `IF(status IN ('open','billing'), table_id, NULL)` + `.down.sql` + comment "ĐỪNG COPY" ở migration 2 + ba tài liệu về **một bản duy nhất** | **Nạp:** [finding.md F-01](finding.md#f-01) | T-02 | — | Test `TestOpenKeyChanPhienThuHaiKhiBanDangBilling` PASS trên schema mới và **FAIL trên schema cũ**; `SHOW CREATE TABLE` ra `in ('open','billing')` → đóng **[F-01](finding.md#f-01)**, **[F-10](finding.md#f-10)** (2026-08-10). Phần đồng thời vẫn là [F-18](finding.md#f-18) ở T-21 |
| **T-04** | DEVOPS ⚠️+NON-CODE | Dọn tài liệu một commit: bỏ hẳn fallback cổng compose (`${VAR:?...}`), sửa số test trong README, sửa index đề xuất trong `02-luat` cho khớp migration | **Nạp:** [finding.md F-14](finding.md#f-14) · [04](status/04-devops.md#lỗi-lệch-cần-sửa) · `deploy/docker-compose.yml`, `README.md`, `design/data_base/02-luat.md` · **Đã chốt:** cổng thật là `3306/8080` ở `.env`; bản vá 2 dòng nằm sẵn trong [F-14](finding.md#f-14) · **Bẫy:** số test đếm được bằng lệnh ⇒ ghi lệnh, đừng ghi số ([F-13](finding.md#f-13), §10) | — | — | `docker compose up` thiếu `--env-file` → **dừng ngay kèm câu tiếng Việt**, không lên sai cổng → đóng **[F-14](finding.md#f-14)**, **[F-13](finding.md#f-13)**, **[F-11](finding.md#f-11)** |
| **T-05** | DEVOPS | `make db-test`: `up → down -all → up → seed → assert 8 món` | **Nạp:** [quality/04](quality/04-devops.md) · [03](design/data_base/03-hien-trang.md#chưa-có) · `Makefile`, `be/migrations/*.down.sql`, [seed.sql](be/migrations/seed.sql) · **Đã chốt:** seed hiện **chỉ có menu**, chưa có `staff`/`tables` ([F-12](finding.md#f-12)) ⇒ assert 8 món, đừng assert bàn · **Bẫy:** `.down.sql` chưa từng chạy thật ([F-26](finding.md#f-26)) — vòng `down -all` là chỗ nó vỡ lần đầu | T-02, T-36 ✅ | [F-23](finding.md#f-23) ✅ | Lệnh chạy trọn vòng, xanh → đóng **[F-26](finding.md#f-26)** |
| **T-06** | DEVOPS | Đẩy repo lên remote riêng tư + CI GitHub Actions gọi **đúng** `make check` | **Nạp:** [quality/04 §3](quality/04-devops.md) · `Makefile` · **Đã chốt:** CI **gọi lại** `make check`, cấm chép lệnh sang workflow (§2 — Makefile là nhà của lệnh kiểm tra) · **Bẫy:** tạo repo riêng tư + `push` là việc **owner** (§11), agent không tự chạy | T-03, T-05 | [F-23](finding.md#f-23) ✅, [F-24](finding.md#f-24) | Push lên → CI xanh → đóng **[F-25](finding.md#f-25)**, và đóng nốt phần "chưa có remote" còn nợ của [F-22](finding.md#f-22) |
| ~~**T-41**~~ ✅ | DB+BE ⚠️ | **Đưa bản vá F-01 vào git**: `000004_fix_open_key.{up,down}.sql` + `session_openkey_integration_test.go` + 5 file luật lane, commit theo từng lane (`git add` đường dẫn cụ thể) | **Nạp:** [finding.md F-35](finding.md#f-35) | — | — | `git ls-files be/migrations/000004_fix_open_key.up.sql` ra 1 dòng → đóng **[F-35](finding.md#f-35)** (2026-08-11, `c61765e`). ⚠️ **Lệch kịch bản**: gom 1 commit thay vì chia theo lane — xem [F-35](finding.md#f-35) |
| ~~**T-42**~~ ✅ | NON-CODE | Phạm vi "sạch" của bước ĐIỂM LÙI bám theo lane đã khai ở §1, không phải toàn repo. Hoá ra là **2 dòng** chứ không phải 1: `CLAUDE.md:71` (§3, định nghĩa bước) **và** `:146` (§11, cơ chế) — sửa mỗi `:71` thì §11 vẫn ra lệnh `git restore` file lane khác, tức đóng mâu thuẫn bằng mâu thuẫn mới. Cả 2 dòng đều nằm trong mục *Nạp* dưới đây | **Nạp:** [finding.md F-36](finding.md#f-36) · `CLAUDE.md` §3 (dòng 71) + §11 · **Đã chốt:** mâu thuẫn §3 ↔ §11 và **2 cách lách** đã dùng đều mô tả sẵn trong [F-36](finding.md#f-36) — không phải điều tra lại · **Bẫy:** trần §12, sửa tại chỗ **không thêm dòng** (`wc -l` đang 157/175) | — | — | `sed -n '71p' CLAUDE.md` in ra chữ mới; `wc -l` = **157** ≤ 175; dòng dài nhất **373** ≤ 400; `grep -n 'git restore' CLAUDE.md` = **1 hit và là câu cấm** (2026-08-11). Đóng **[F-36](finding.md#f-36)** vế nguyên nhân; vế kết quả ở `T-55` |
| **T-40** | NON-CODE | Thay khối YAML `.golangci.yml` chép trong `quality/02 §1` bằng **link** tới `be/.golangci.yml` + lý do chọn bộ linter | **Nạp:** [finding.md F-34](finding.md#f-34) · `quality/02-backend.md` §1, [be/.golangci.yml](be/.golangci.yml) · **Đã chốt:** file thật là **schema v2** (golangci-lint 2.12.2, T-43), mẫu đang chép là v1 nên config chạy hụt · **Bẫy:** thay bằng **link**; chép lại v2 là đẻ [F-34](finding.md#f-34) lần hai | T-03 ✅ | — | `grep -c "linters-settings" quality/02-backend.md` = 0 → đóng **[F-34](finding.md#f-34)** |
| ~~**T-48**~~ ✅ | NON-CODE | **Trạng thái finding về một nhà**: giữ ở cột *Trạng thái* bảng tổng hợp `finding.md`; bỏ chữ trạng thái khỏi mọi dòng tiêu đề `### F-xx`, mục chi tiết chỉ còn **bằng chứng** (ngày + *"Đã đóng bằng"* + lệnh). Sửa luôn **F-35 đang lệch** | **Nạp:** [finding.md F-39](finding.md#f-39) | — | — | `awk '/^### F-/{getline; if (/✅ ĐÓNG\|🔓 MỞ\|⚠️ MỞ LẠI/) print NR}' finding.md` ra **rỗng**; trạng thái chỉ còn ở 39 dòng bảng tổng hợp; 7 ngày đóng không mất chỗ nào (2026-08-11, `f0654b5`) |
| ~~**T-49**~~ ✅ | NON-CODE | Bỏ bảng *Đối chiếu finding → task* (32 dòng chép tay) ở cuối `task.md`, thay bằng **một dòng lệnh** dò ngược: `grep -n 'finding.md#f-' task.md` | **Nạp:** [finding.md F-39](finding.md#f-39) | T-48 | — | Bảng 43 dòng → 16 dòng; `sed -n '/Đối chiếu finding/,$p' task.md \| grep -c '^\| \[F-'` = 0; lệnh dò **BỎ RƠI** chạy thật ra rỗng = mọi finding 🔓 MỞ đều có task (2026-08-11) |
| ~~**T-50**~~ ✅ | NON-CODE | Khối *Task tiếp theo* đầu `task.md` rút còn **1 dòng trỏ** tới dòng task chưa `✅` đầu tiên. Chuyện session trước đã nằm ở `finding.md` + `git log`, không kể lại | **Nạp:** [finding.md F-39](finding.md#f-39) | T-49 | — | Khối 39 dòng → **5 dòng**: `sed -n '/^## Task tiếp theo/,/^---/p' task.md \| wc -l` = 5 (2026-08-11) |
| ~~**T-51**~~ ✅ | NON-CODE | Sửa **§4 `CLAUDE.md`** cho khớp §2.1: ghi **một** lần vào nhà của sự thật, nơi khác đặt link; thêm luật *suy ra được bằng lệnh thì cấm chép thành bảng* | **Nạp:** [finding.md F-39](finding.md#f-39) | T-48 ✅, T-49 ✅, T-50 ✅ | — | `wc -l < CLAUDE.md` = 157 ≤ 175; §4 = 12 dòng ≤ 14; dòng dài nhất 373 ≤ 400; `grep -c 'khối đầu file' CLAUDE.md` = 0 → đóng **[F-39](finding.md#f-39)** (2026-08-11). Vế con số còn ở **T-52** |
| **T-52** | NON-CODE | **Đo kết quả F-39**: sau khi có 12 commit mới, chạy lại đúng lệnh ghim ở [F-39](finding.md#f-39) trên khoảng commit mới | **Nạp:** [finding.md F-39](finding.md#f-39) — lệnh `git log --numstat` ghim sẵn trong mục đó · **Đã chốt:** mốc trước khi cắt **4,0×**, ngưỡng đạt **< 1,5×** · **Bẫy:** chỉ đo khi đã đủ **12 commit mới**; cấm nới ngưỡng cho vừa số đo (§7) | T-51 ✅ | — | Tỉ lệ sổ/code **< 1,5×** (trước khi cắt: 4,0×). Đỏ ⇒ mở lại [F-39](finding.md#f-39), cấm sửa ngưỡng cho vừa số đo (§7) |
| ~~**T-53**~~ ✅ | NON-CODE | **`finding.md` khai lane cho từng finding**: cột `Khu vực` (trộn lane với miền `Thiết kế`/`Kiến trúc`/`Nội dung`, trong khi §7 bắt cột này ghi lane) → cột `Lane` = lane §1 đóng được nó; sửa 1 chữ tham chiếu ở `CLAUDE.md:106` | **Nạp:** [CLAUDE.md §1](CLAUDE.md) · [§7](CLAUDE.md) | T-48 ✅ | — | `grep -c '\| Khu vực \|' finding.md CLAUDE.md` = 0/0; 39/39 dòng có Lane hợp lệ (awk dò giá trị lạ ra **rỗng**); `wc -l < CLAUDE.md` = 157 ≤ 175 (2026-08-11) |
| ~~**T-54**~~ ✅ | NON-CODE | **`finding.md` thêm cột `Context` thật** (4 mẩu **Nạp / Đã chốt / Đóng đúng / Bẫy**, cùng bộ nhãn với file này): mỗi finding đang mở tự nói lấy thông tin ở đâu và **thế nào mới gọi là đóng đúng**, để session mới không phải đọc hết mục `### F-xx` mới đoán ra | **Nạp:** [finding.md](finding.md) bảng tổng hợp · `CLAUDE.md` §1 · **Đã chốt:** nhãn lấy đúng của `T-53`+task.md, thêm vế *Đóng đúng* vì finding.md không có cột *Đầu ra kiểm chứng được* · **Bẫy:** chỉ đặt link, chép nội dung mục chi tiết lên bảng là đẻ nhà thứ hai (§2.1) | T-53 ✅ | — | 39/39 dòng đúng 7 cột; **31/31 dòng 🔓 MỞ** có đủ `Nạp:` + `Đóng đúng:` (awk dò dòng thiếu ra **rỗng**); 8 dòng ✅ ĐÓNG để `—`; trạng thái vẫn chỉ ở bảng tổng hợp (2026-08-11) |
| **T-60** | NON-CODE | **Đo kết quả F-36**: sau khi có 6 commit làm dưới luật ĐIỂM LÙI mới, chạy lại lệnh ghim ở [F-36](finding.md#f-36) | **Nạp:** [finding.md F-36](finding.md#f-36) — lệnh ghim trong mục đó · **Đã chốt:** mốc cả lịch sử **5** hit `điểm lùi`; ngưỡng đạt **0** trên 6 commit **mới** · **Bẫy:** đo hôm nay ra 0 là **giả** — 6 commit đó có trước luật mới; cấm nới ngưỡng cho vừa số đo (§7) | T-42 ✅ | — | `git log --oneline -6 \| grep -c 'điểm lùi'` = **0** trên 6 commit làm **sau** `T-42`, và không commit nào gom file lane khác. Đỏ ⇒ mở lại [F-36](finding.md#f-36) |
| ~~**T-43**~~ ✅ | BE | **BE — nâng Go lên bản official mới nhất**: `go.mod` `go 1.26.0` + `toolchain go1.26.5`, `go get -u ./... && go mod tidy`, `.golangci.yml` ghi lệnh cài v2.12.2 kèm `GOTOOLCHAIN` | **Nạp:** [be/go.mod](be/go.mod) | T-03 ✅ | — | `make check` xanh: build + vet + `0 issues.` + test `-race` (2026-08-11, `05ebb9e`). 3 dep trực tiếp đã là bản mới nhất, 20 dep gián tiếp lên mới |
| ~~**T-44**~~ ✅ | DEVOPS | **DEVOPS — nâng image lên bản official mới nhất**: `golang:1.26-alpine`, `alpine:3.24`, `mysql:8.4` LTS, `migrate/migrate:v4.19.1`, `Makefile` sửa lệnh cài linter | **Nạp:** [deploy/docker-compose.yml](deploy/docker-compose.yml) · [04](status/04-devops.md) | T-43 ✅ | — | `make up && make ps && curl -s localhost:8080/healthz` → `{"status":"ok",...}`; `SELECT VERSION()` → `8.4.11`; `/etc/alpine-release` → `3.24.1`; `make test-int` xanh (2026-08-11, `383dc91`). Mở **[F-38](finding.md#f-38)** |
| ~~**T-45**~~ ✅ | NON-CODE | **NON-CODE — đồng bộ version trong tài liệu** với stack thật: `step.md` §Stack + §4.1 + compose mẫu, `quality/01`, `quality/03`, `quality/04` | **Nạp:** [finding.md §10](finding.md) | T-44 ✅ | — | `grep -rnE "mysql:8\.0\|golang:1\.25\|alpine:3\.20\|migrate:v4\.17\|Next\.js 14\|caddy:2-alpine\|@v2\.6\.0" --include="*.md" --include="*.yml" --include=Dockerfile --include=Makefile .` = **0 hit** (2026-08-11, `4e9575e`) |
| **T-46** | DEVOPS | `make lint` **tự đối chiếu version** golangci-lint: đọc `GOLANGCI_VERSION` từ một chỗ duy nhất trong `Makefile`, lệch thì đỏ kèm lệnh cài đúng | **Nạp:** [finding.md F-37](finding.md#f-37) · `Makefile` target `lint`, [be/.golangci.yml](be/.golangci.yml) · **Đã chốt:** version đang dùng **2.12.2**, lệnh cài kèm `GOTOOLCHAIN` đã ghi ở `.golangci.yml` (T-43) · **Bẫy:** số version giữ ở **một** chỗ; `make check` gọi `lint` nên hỏng ở đây là hỏng cả cổng chất lượng | T-44 ✅ | — | Cài cố ý bản khác → `make lint` **đỏ**; cài đúng bản → xanh. Dán cả hai output → đóng **[F-37](finding.md#f-37)** |
| **T-47** | DEVOPS | **Diễn tập nâng MySQL 8.0 → 8.4 trên bản sao dữ liệu thật**: restore dump vào 8.0, dựng 8.4 lên đúng volume, bấm giờ, rồi chứng minh restore ngược 8.0 chạy được | **Nạp:** [finding.md F-38](finding.md#f-38) · [F-27](finding.md#f-27) · **Đã chốt:** stack đang `mysql:8.4` (T-44) và nâng là **một chiều** · **Bẫy:** cần dump **dữ liệu thật** ⇒ chờ T-33; `docker compose down -v` và `DROP` trên DB thật là việc **owner** (§11) | **T-33** (F-27 backup) | [F-27](finding.md#f-27) 🔴 | Thời gian nâng đo được (phải lọt ngoài 6h–11h) + `SELECT VERSION()` cả hai chiều → đóng **[F-38](finding.md#f-38)** |
| **T-39** | NON-CODE | Sửa **1 dòng** lý do "tự nạp" ở `project_preparation/AGENTS.md:7` — autoload `AGENTS.md` là hành vi của Codex/Cursor, **không** của Claude Code; lý do thật là định tuyến §1 | **Nạp:** [finding.md F-33](finding.md#f-33) · `project_preparation/AGENTS.md:7` · **Đã chốt:** Claude Code **không** autoload `AGENTS.md` (số đo trong [F-33](finding.md#f-33)); cơ chế thật là định tuyến §1 · **Bẫy:** `AGENTS.md` của lane khác **không đụng** (§2.4) — sửa đúng 1 dòng lý do | — | — | `grep -n "tự nạp" project_preparation/AGENTS.md` ra đúng 1 hit đã sửa; `strings -a <claude.exe> \| grep -ic 'agents\.md'` = 4, cả 4 trong prompt `/init` → đóng **[F-33](finding.md#f-33)** |
| ~~**T-55**~~ ✅ | DEVOPS | **`make status`** — [scripts/status.sh](scripts/status.sh) in ảnh chụp derive từ `git` + `go.mod` + code, thêm hai kiểm tra repo chưa từng có: *lời khai* (link `.md` phải trỏ vào file có thật **và đã vào git**) và *lệch phiên bản* (`Go 1.xx` trong `.md` ↔ `go.mod`) | **Nạp:** [Makefile](Makefile) · [deploy/AGENTS.md](deploy/AGENTS.md) · **Đã chốt:** báo cáo thuần, luôn `EXIT=0` — cổng đỏ/xanh vẫn là `make check`; gắn vào `check` là **T-58** · **Bẫy:** đăng ký sau khi làm (task này viết lúc ghi sổ, không phải trước) | T-02 ✅ | — | `make status` chạy ra số; bắt được ngay [F-40](finding.md#f-40) + 2 link gãy; in `tỉ lệ md:code` mà **T-52** cần và `3/25 commit chạm code` (2026-08-11, `4d45545`) |
| ~~**T-56**~~ ✅ | NON-CODE | **Bỏ trạng thái viết tay** ở [README.md](README.md) (bảng ✅/⬜) và [status/README.md](status/README.md) (bảng *"DB ~90% · BE ~20% · DEVOPS ~45%"*), trỏ vào `make status`. Bỏ luôn 2 khối chép nhà khác: *"3 việc nên làm tiếp"* (nhà là file này) và *"Hai điểm lệch"* (nhà là finding.md) | **Nạp:** [README.md](README.md) · [status/README.md](status/README.md) · **Đã chốt:** giữ lại phần **không derive được** — ràng buộc DB chặn sai lầm nào, ranh giới tầng BE, nhóm route FE bị chặn · **Bẫy:** `status/0X` là của lane sở hữu (§8) — task này **chỉ** chạm file tổng, không sửa 4 file lane | T-55 ✅ | — | 4 lệnh đọc lại đều ra **0**: `grep -c '% ước tính' status/README.md` · `grep -cE '\*\*~[0-9]+%\*\*' status/README.md` · `grep -c '✅ Chạy được' README.md` · `grep -c 'việc nên làm tiếp' status/README.md`. `status/README.md` 67 → 51 dòng (2026-08-11, `ce0bf36`) |
| **T-57** 🔺 | NON-CODE | **Một session một cây làm việc** — chốt cơ chế cho [F-42](finding.md#f-42): hoặc luật owner chỉ mở 1 session, hoặc `git worktree` riêng mỗi lane; kèm **lệnh phát hiện vi phạm** | **Nạp:** [finding.md F-42](finding.md#f-42) — 3 ca đã đo · [CLAUDE.md §6](CLAUDE.md) + [§11](CLAUDE.md) · **Đã chốt:** luật tự giác **không** đóng được — §6/§11 đã cấm sẵn mà 3 ca vẫn xảy ra · **Bẫy:** đây là nguyên nhân gốc của [F-35](finding.md#f-35) và của tỉ lệ **T-52** đang đo; làm T-52 trước khi đóng cái này là đo trong lúc nguồn nhiễu vẫn chạy | — | — | Cơ chế ghi vào [CLAUDE.md](CLAUDE.md) (§6 hoặc §11, **sửa tại chỗ**, `wc -l` ≤ 175) + một lệnh chạy thật phát hiện được ca 2 session cùng cây; 10 commit sau không ca nào tái diễn → đóng **[F-42](finding.md#f-42)** |
| **T-58** | DEVOPS | Gắn **hai kiểm tra** của `make status` (*lời khai* + *lệch phiên bản*) vào `make check` — tách ra target đỏ được, `status` vẫn là báo cáo `EXIT=0` | **Nạp:** [scripts/status.sh](scripts/status.sh) 2 mục cuối · [Makefile](Makefile) target `check` · **Đã chốt:** dạng đúng là **derive từ nguồn thật**, không phải thêm chuỗi vào danh sách grep ([F-41](finding.md#f-41)) · **Bẫy:** [F-40](finding.md#f-40) đang mở ⇒ gắn vào là `make check` **đỏ ngay** — làm T-59 trước, hoặc chấp nhận đỏ và sửa liền | T-55 ✅ | — | Cố ý ghi sai 1 dòng version → `make check` **exit ≠ 0**; sửa lại → `EXIT=0`. Dán cả hai output → đóng **[F-41](finding.md#f-41)** |
| **T-59** | BE | Sửa [status/02-backend.md:3](status/02-backend.md#L3): **bỏ hẳn** `Go 1.25, Gin v1.12, ...` khỏi dòng header, không thay bằng số mới | **Nạp:** [finding.md F-40](finding.md#f-40) · [status/02-backend.md:3](status/02-backend.md#L3) — đúng 1 dòng · **Đã chốt:** bỏ số, **không** sửa số — `go.mod` là nhà, `make status` in ra khi cần (§10, bẫy đã ghi ở [F-13](finding.md#f-13)) · **Bẫy:** file của lane BE, lane khác không đụng (§2.4); cùng file còn *"6 file Go, 1.146 dòng"* và *"13 hàm test"* — cùng loại, chẻ ra task riêng nếu vượt kích cỡ | — | — | `make status` mục *LỆCH PHIÊN BẢN* ra `✅` → đóng **[F-40](finding.md#f-40)** |
| ~~**T-61**~~ ✅ | NON-CODE | **Gom 4 sự thật DB về `design/data_base/`** — thiết kế (`step.md` Bước 2) · luật (`quality/01`) · hiện trạng (`status/01`) · yêu cầu (`be/migrations/AGENTS.md`), rồi đổi mọi link trỏ vào | **Nạp:** [CLAUDE.md §2](CLAUDE.md) · 4 file nguồn · **Đã chốt:** **dời** bằng `git mv`, không chép — chép là đẻ nhà thứ hai (§2.1); `step.md` Bước 2 giữ tiêu đề + con trỏ · **Bẫy:** vượt kích cỡ §9 (11 file) — phần sang lane BE để lại [F-43](finding.md#f-43) | — | [F-43](finding.md#f-43) [F-44](finding.md#f-44) mở mới | `make status` mục *KIỂM TRA LỜI KHAI* còn đúng 1 dòng gãy đã ghi ở [F-43](finding.md#f-43) (2026-08-12) |
| **T-62** | BE | Sửa [be/AGENTS.md:5](be/AGENTS.md#L5) — 1 dòng, trỏ lại `design/data_base/04-yeu-cau.md` | **Nạp:** [finding.md F-43](finding.md#f-43) · [be/AGENTS.md:5](be/AGENTS.md#L5) — đúng 1 dòng · **Đã chốt:** bản vá 1 dòng nằm sẵn trong [F-43](finding.md#f-43), dán là xong · **Bẫy:** file lane BE, NON-CODE đã cố ý không sửa hộ (§2.4) — đừng gộp vào commit tài liệu | T-61 ✅ | — | `make status` mục *KIỂM TRA LỜI KHAI* hết dòng `be/AGENTS.md → migrations/AGENTS.md` → đóng **[F-43](finding.md#f-43)** |
| **T-63** | NON-CODE | **Lối vào lane DB sau khi dời** — `be/migrations/` không còn `AGENTS.md`; chốt xem §1 có đủ không, hay cần cơ chế khác | **Nạp:** [finding.md F-44](finding.md#f-44) · [CLAUDE.md §1 dòng DB](CLAUDE.md) · **Đã chốt:** đây là đánh đổi có ý thức, không phải sơ suất; gắn với [F-33](finding.md#f-33) (`AGENTS.md` có tự nạp không) · **Bẫy:** đặt lại một `AGENTS.md` chỉ chứa 1 link là file điều hướng — §2.3 cấm | T-61 ✅, [F-33](finding.md#f-33) | — | Một session lane DB thật mở đúng gói mà **không** cần ai nhắc, dán lại dòng khai lane (§1) → đóng **[F-44](finding.md#f-44)** |

### Giai đoạn 1 — Backend đặt đơn (mảnh khoá lớn nhất)

> Xong giai đoạn này thì QR bàn, POS và màn hình bếp **đều dùng lại cùng một service**.
> Đây là tuần 3 trong [lộ trình 8 tuần](step.md#lộ-trình-8-tuần).

| # | Lane | Task | Context | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|---|------|---------|----------------|-------------------|------------------------|
| **T-07** | NON-CODE ⚠️+DB | **Chốt ngữ nghĩa trạng thái** — `waiting` vs `todo` (bảng đề xuất đã có sẵn ở [F-06](finding.md#f-06)); bảng chuyển `orders.status` hợp lệ. Ghi thẳng vào comment `ENUM` trong migration | **Nạp:** [step.md §3.4](step.md) · [03](design/data_base/03-hien-trang.md#rủi-ro-cần-theo-dõi) · [000003_orders.up.sql:67](be/migrations/000003_orders.up.sql#L67) · **Đã chốt:** bảng `waiting`/`todo` theo `channel` **đã có sẵn** trong [F-06](finding.md#f-06), kèm 2 hệ quả bắt buộc (trạm chỉ query `todo,doing` · đồng hồ đếm từ lúc lên `todo`) — task này **duyệt và ghi**, không thiết kế lại · **Bẫy:** ghi comment vào migration = file lane DB ⇒ chẻ task (§9) | — | — | Bảng chuyển trạng thái viết ra markdown + comment migration → đóng **[F-06](finding.md#f-06)**, **[F-07](finding.md#f-07)**. **Task giấy tờ, không code — nhưng bỏ qua là mỗi trạm hiểu một kiểu** |
| **T-38** | NON-CODE | Chốt 3 việc trong scope chưa có thiết kế: trạm đóng gói cho luồng ship · quầy sửa/huỷ món · gộp/tách phiếu (**đẩy v2**) | **Nạp:** [finding.md F-05](finding.md#f-05) · [00-scope.md](project_preparation/00-scope.md) · **Đã chốt:** [F-05](finding.md#f-05) có sẵn đề xuất cả 3 (đóng gói cho `gap_banh`, phân biệt bằng `order.channel` · task `done` thì **không** huỷ món, chỉ giảm giá phiên · gộp/tách phiếu **đẩy v2**) · **Bẫy:** ghi vào [step.md](step.md), không mở file thiết kế mới (§2.3) | — | — | Ba quyết định ghi vào [step.md](step.md) → đóng **[F-05](finding.md#f-05)** |
| **T-08** | BE | `internal/service/order.go` — transaction: `CalcItemPrice` → `orders` + `order_items` + `order_item_options` (**snapshot tên + giá**) → `order_status_history` | **Nạp:** [step.md §3.4](step.md) · [02](status/02-backend.md#việc-tiếp-theo) · [pricing.go](be/internal/menu/pricing.go), [store.go](be/internal/store/store.go) · **Đã chốt:** I3 + I7 ([quality/00 §1](quality/00-system-design.md)) — BE tính lại giá từ DB, snapshot tên+giá vào `order_items`; ngữ nghĩa `waiting`/`todo` do T-07 chốt · **Bẫy:** `CalcItemPrice` **đã có** ở `internal/menu/pricing.go` — gọi lại, đừng viết lại; `internal/service/` chưa tồn tại ([F-16](finding.md#f-16)) | T-07, T-38 | [F-06](finding.md#f-06), [F-07](finding.md#f-07), [F-23](finding.md#f-23) ✅ | Đặt đơn bằng `curl`, `SELECT` ra `order_items` có snapshot tên+giá → đóng **[F-16](finding.md#f-16)**, **[F-17](finding.md#f-17)** |
| **T-37** | BE | `RecalcSession(ctx, tx, sessionID)` — **một hàm duy nhất** ghi `subtotal/discount/total`; checkout tính lại từ đầu; query đối chiếu bất biến I2 + I8 chạy mỗi tối | **Nạp:** [quality/00 §1](quality/00-system-design.md) — bất biến **I2** + **I8** và query đối chiếu viết sẵn trong mục đó · **Đã chốt:** `session.total` là **cache**, chỉ **một** hàm được ghi ([F-02](finding.md#f-02)); bàn `free` ⟺ phiên chưa đóng đang là 2 nguồn sự thật ([F-03](finding.md#f-03)) · **Bẫy:** checkout **tính lại từ đầu**, không tin cache | T-08 | [F-07](finding.md#f-07) | Huỷ món → tổng phiên đúng ngay; query đối chiếu ra 0 dòng lệch → đóng **[F-02](finding.md#f-02)**, **[F-03](finding.md#f-03)** |
| **T-09** | BE | **Nổ combo → `order_tasks`** theo `product_components` × `product_stations` | **Nạp:** [step.md §3.5](step.md) — bảng 6 task của "Đầy đủ tái" nằm ngay trong mục đó · **Đã chốt:** task sinh ở `waiting` hay `todo` **phụ thuộc `orders.channel`** (bảng ở [F-06](finding.md#f-06)) · **Bẫy:** nổ combo đọc từ `product_components` × `product_stations` (migration 000001), không hardcode danh sách trạm | T-08 | [F-06](finding.md#f-06) | Gọi 1 "Đầy đủ tái" → sinh đúng 6 task như bảng [§3.5](step.md); có test |
| **T-10** | BE | `POST /api/v1/orders` + `GET /api/v1/orders/:code?phone=` | **Nạp:** [step.md §3.2](step.md) — danh sách API đầy đủ · **Đã chốt:** tra đơn bằng **mã + SĐT**, không auth · **Bẫy:** thêm/đổi endpoint ⇒ `be/api/openapi.yaml` (T-13) lệch ngay — hợp đồng BE↔FE là **file**, không phải lời hứa (§8) | T-08 | — | Đặt đơn ship qua `curl`, tra lại được bằng mã + SĐT |
| **T-11** | BE | Kiểm tra giờ mở cửa + `is_accepting_orders` chặn đặt đơn | **Nạp:** [step.md §3.4 bước 1](step.md) · `store_settings` trong [seed.sql](be/migrations/seed.sql) · **Đã chốt:** múi giờ **đã đúng** — [F-09](finding.md#f-09) 🟢 bắt **giữ nguyên** test `23:30 UTC` (= 06:30 VN hôm sau) · **Bẫy:** `is_accepting_orders` là công tắc tay của quán, **khác** giờ mở cửa — chặn đủ cả hai mới xong | T-08 | — | Gọi API lúc 12h → 503 kèm giờ mở cửa; **giữ test `23:30 UTC` của [F-09](finding.md#f-09)** |
| **T-12** | BE | Log JSON + `request_id` + middleware recovery + xoay vòng log | **Nạp:** [quality/04 §4](quality/04-devops.md) · [main.go](be/cmd/server/main.go) · **Đã chốt:** [F-21](finding.md#f-21) có 2 vế, task này chỉ vế `request_id` (vế rate limit ở T-19) · **Bẫy:** xoay vòng log là [F-28](finding.md#f-28) — đóng thiếu vế nào phải ghi ra (§7) | T-02 | — | Một request truy được qua nhiều dòng log → đóng **[F-28](finding.md#f-28)** và **nửa `request_id` của [F-21](finding.md#f-21)** (nửa rate limit ở T-19) |
| **T-13** | BE | `be/api/openapi.yaml` cho toàn bộ endpoint đang chạy | **Nạp:** [quality/03](quality/03-frontend.md) · toàn bộ handler đang chạy trong [be/internal/handler/](be/internal/handler/) · **Đã chốt:** file này là **hợp đồng BE↔FE** (§8), T-24 sinh type từ nó · **Bẫy:** tả **endpoint đang chạy thật**, không tả endpoint dự định — code thắng tài liệu (§2.2) | T-10 | — | Spec validate được → đóng **[F-20](finding.md#f-20)** |
| **T-14** | BE | Gửi Telegram khi có đơn web (ngoài transaction, lỗi chỉ log) | **Nạp:** [step.md §3.4 bước 13](step.md) · [config.go](be/internal/config/config.go) — `TELEGRAM_BOT_TOKEN`/`CHAT_ID` **đã đọc vào config, chưa code nào dùng** ([F-19](finding.md#f-19)) · **Bẫy:** gửi **ngoài** transaction, lỗi chỉ log — Telegram chết không được kéo theo rollback đơn | T-10 | — | Đặt đơn ship → Telegram báo ≤ 5 giây → đóng **phần `TELEGRAM_*` của [F-19](finding.md#f-19)** |

### Giai đoạn 2 — Auth, QR bàn, POS, SSE

> Tuần 4. Không bắt đầu khi giai đoạn 1 chưa `curl` được — [step.md](step.md#lộ-trình-8-tuần) nói rõ điều này.

| # | Lane | Task | Context | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|---|------|---------|----------------|-------------------|------------------------|
| **T-15** | DB+BE ⚠️ | Seed `staff` + CLI `create-staff` (bcrypt + PIN hash) | **Nạp:** [step.md §6.6](step.md) · [03](design/data_base/03-hien-trang.md#chưa-có) · [seed.sql](be/migrations/seed.sql), [be/cmd/](be/cmd/) · **Đã chốt:** seed **không có hàng `staff`/`tables` nào** ([F-12](finding.md#f-12)); mật khẩu bcrypt, PIN cũng hash · **Bẫy:** [F-12](finding.md#f-12) gồm 2 vế — task này đóng **nửa `staff`**, nửa `tables` ở T-17 | T-02 | — | Có 1 hàng `owner` trong DB → **nửa `staff` của [F-12](finding.md#f-12)** |
| **T-17** | DB+BE ⚠️ | Seed `tables` + CLI `create-tables` sinh `qr_token` 32 ký tự bằng `crypto/rand` | **Nạp:** [step.md §3.6, §6.6](step.md) · [03](design/data_base/03-hien-trang.md#chưa-có) · [seed.sql](be/migrations/seed.sql) · **Đã chốt:** token 32 ký tự bằng `crypto/rand` — **không** dùng số bàn, **không** `UUID()` của MySQL ([F-12](finding.md#f-12)); 11 bàn theo scope · **Bẫy:** token đoán được = ai cũng đặt món cho bàn người khác | T-02 | — | 11 bàn có token random (không đoán được, **không phải số bàn**) → đóng nốt **[F-12](finding.md#f-12)** |
| **T-16** | BE | `POST /staff/login` (password + PIN) + middleware JWT phân quyền `role` | **Nạp:** [step.md §3.2, §3.8](step.md) · [config.go](be/internal/config/config.go) — `JWT_SECRET` đã có, chưa dùng ([F-19](finding.md#f-19)) · **Đã chốt:** phân quyền theo `role`; [checklist B](quality/05-checklist.md) đòi **test 403** · **Bẫy:** T-15 chưa seed `staff` thì không có gì để đăng nhập | T-08, T-15 | [F-12](finding.md#f-12) | Login ra token; gọi endpoint sai role → **403 có test** ([checklist B](quality/05-checklist.md)) → đóng **phần `JWT_SECRET` của [F-19](finding.md#f-19)** |
| **T-18** | BE | Luồng QR bàn: `GET /t/:token`, `POST /t/:token/orders`, `GET /t/:token/bill` | **Nạp:** [step.md §3.2](step.md) · [QĐ-005 quality/00](quality/00-system-design.md) · **Đã chốt:** I5 — đơn QR ở `pending`, task `waiting`, **chưa xuống bếp** cho tới khi quầy duyệt ([F-06](finding.md#f-06)); bàn đang `billing` **khoá gọi thêm món** (QĐ-005) · **Bẫy:** `open_key` chặn phiên trùng gồm cả `billing` (migration 000004) | T-08, T-09, T-17 | [F-01](finding.md#f-01) ✅, [F-12](finding.md#f-12) | Đơn QR sinh task ở trạng thái `waiting`, **chưa** hiện ở bếp |
| **T-19** | BE | Rate limit `POST /t/:token/orders` theo token bàn + `/staff/login` chống brute force PIN | **Nạp:** [step.md §3.8](step.md) · **Đã chốt:** ngưỡng nghiệm thu là đơn thứ **6 trong 5 phút** → 429; đây là **nửa còn lại** của [F-21](finding.md#f-21) (nửa `request_id` ở T-12) · **Bẫy:** đếm theo **token bàn**, không theo IP — cả quán chung một wifi | T-16, T-18 | — | Đơn thứ 6 trong 5 phút → 429, có test → đóng nốt **[F-21](finding.md#f-21)** |
| **T-20** | BE | POS: `POST /staff/sessions`, `.../orders`, `PATCH .../confirm\|cancel`, `.../checkout`, `PATCH /tables/:id/cleaned` | **Nạp:** [step.md §3.2](step.md) · **Đã chốt:** `RecalcSession` (T-37) là **hàm duy nhất** ghi tổng; I1 `open_key` đã chặn phiên trùng kể cả khi bàn `billing` · **Bẫy:** `checkout` tính lại từ đầu, không tin `session.total` ([F-02](finding.md#f-02)); huỷ món phải `RecalcSession` ngay trong cùng transaction | T-16, T-18, T-37 | [F-01](finding.md#f-01) ✅, [F-02](finding.md#f-02), [F-03](finding.md#f-03) | Chạy trọn luồng bàn bằng `curl`: mở phiên → gọi 2 lần → thu tiền → bàn `cần dọn` |
| **T-21** | BE | Test đồng thời: 10 goroutine cùng mở phiên bàn 5 · 2 trạm cùng bấm "xong" 1 task · bấm đúp đặt đơn · checkout 2 lần | **Nạp:** [step.md §2.3](step.md) · [session_openkey_integration_test.go](be/internal/store/session_openkey_integration_test.go) làm mẫu test tích hợp · **Đã chốt:** đây là **nghiệm thu** của [F-01](finding.md#f-01)/I1; chạy `-race`, biên nhận `make test-int` · **Bẫy:** test phải **đỏ trên code cũ** mới tính là chứng minh (§3 KIỂM CHỨNG) | T-20 | — *([F-01](finding.md#f-01) ✅ đã đóng ở T-36)* | Đúng 1 phiên được tạo, 9 lỗi duplicate key, chạy với `-race` → đóng **[F-18](finding.md#f-18)** (đây cũng là nghiệm thu của [F-01](finding.md#f-01)) |
| **T-22** | BE | SSE `GET /staff/stream?station=`; màn hình trạm chỉ query `status IN ('todo','doing')` | **Nạp:** [step.md §3.7](step.md) · **Đã chốt:** trạm **chỉ** query `status IN ('todo','doing')` — query `!= 'done'` là đơn QR xuống bếp khi chưa ai duyệt ([F-06](finding.md#f-06) hệ quả 1) · **Bẫy:** SSE giữ kết nối **in-memory** ⇒ BE chỉ chạy **1 instance** ([F-08](finding.md#f-08)), ràng buộc này T-32 phải ghi lại vào compose prod | T-20 | [F-06](finding.md#f-06) | `curl -N` thấy `event: task.created` **khi quầy confirm**, không phải khi khách đặt |

### Giai đoạn 3 — Frontend

> Tuần 5–7. Nhóm `(shop)/menu` **không bị backend chặn** — có thể bắt đầu song song từ cuối giai đoạn 1.

| # | Lane | Task | Context | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|---|------|---------|----------------|-------------------|------------------------|
| **T-23** | FE ⚠️+DEVOPS | `create-next-app` + service `fe` trong compose (dùng `FE_HOST_PORT` đang treo) + `tsconfig` strict | **Nạp:** [step.md §4.1](step.md) · [03](status/03-frontend.md) — **0%** · [deploy/docker-compose.yml](deploy/docker-compose.yml), `.env` — `FE_HOST_PORT` khai rồi nhưng **không có service `fe`** ([F-15](finding.md#f-15)) · **Đã chốt:** `tsconfig` strict; biên nhận FE hiện là `npm run build` + `tsc --noEmit`, `make test-fe` gắn ở chính task này (§1) · **Bẫy:** cổng compose đang lệch `.env` ([F-14](finding.md#f-14)) ⇒ **T-04 phải xong trước** | T-04 | [F-14](finding.md#f-14) | `docker compose up` lên đủ 3 tầng → đóng **[F-15](finding.md#f-15)** và mở đường cho **[F-30](finding.md#f-30)** |
| **T-24** | FE | API client + `npm run gen:api` từ OpenAPI + hàm format tiền VN dùng chung | **Nạp:** [step.md §5.1](step.md) · `be/api/openapi.yaml` (T-13 sinh ra) · **Đã chốt:** type sinh **tự động**, cấm `any` · **Bẫy:** chưa có spec thì **đứng lại**, cấm tự mock BE — mock là cách 2 lane trôi khỏi nhau mà không lệnh nào đỏ (§8) | T-13, T-23 | [F-20](finding.md#f-20) | Type FE sinh tự động, **không `any`** |
| **T-25** | FE | `(shop)/menu` + `menu/[slug]` — 2 hàng nút bấm to, ẩn **hẳn** "Lượng nhân" khi chọn Chay | **Nạp:** [step.md §4.3](step.md) · [F-31](finding.md#f-31) · **Đã chốt:** ẩn **hẳn** hàng "Lượng nhân" khi chọn Chay là **ràng buộc nghiệp vụ**, không phải gu thẩm mỹ ([F-31](finding.md#f-31)) · **Bẫy:** giá hiển thị lấy từ BE, FE **không tự tính** (I3) | T-24 | — | Thử ở 360px và 768px; chọn Chay → hàng "Lượng nhân" **biến mất hẳn** (ràng buộc nghiệp vụ ở [F-31](finding.md#f-31), không phải gu thẩm mỹ) |
| **T-26** | FE | `cart` + `checkout` + `orders/[code]` (Zustand, `makeKey` có sort, disable nút khi đang gửi) | **Nạp:** [step.md §4.4](step.md) — Zustand + localStorage · **Đã chốt:** `makeKey` phải **sort** option trước khi ghép, không thì cùng một món ra 2 dòng giỏ · **Bẫy:** disable nút khi đang gửi — bấm đúp tạo 2 đơn là đúng ca nghiệm thu của [F-30](finding.md#f-30) | T-10, T-25 | — | Đặt đơn thật từ điện thoại; bấm đúp nút gửi không tạo 2 đơn → đóng **[F-30](finding.md#f-30)** |
| **T-27** | FE | `t/[token]/` — menu bàn + tạm tính | **Nạp:** [step.md §4.2](step.md) · **Đã chốt:** đơn QR chờ quầy duyệt (I5); bàn `billing` khoá gọi thêm (QĐ-005, [quality/00](quality/00-system-design.md)) · **Bẫy:** nghiệm thu bằng **điện thoại thật** quét QR, không phải trình duyệt máy tính | T-18, T-26 | [F-01](finding.md#f-01) ✅ | Quét QR bàn 5 bằng điện thoại thật, đặt được món |
| **T-28** | FE | `staff/` — login PIN, POS sơ đồ bàn, màn hình trạm (tên ≥ 24px, số lượng ≥ 40px, màu theo thời gian chờ **tính từ lúc lên `todo`**), dọn bàn | **Nạp:** [step.md §4.3](step.md) — nguyên tắc giao diện theo từng loại người dùng · **Đã chốt:** tên ≥ 24px, số lượng ≥ 40px; màu theo thời gian chờ **đếm từ lúc lên `todo`**, không phải `created_at` ([F-06](finding.md#f-06) hệ quả 2) · **Bẫy:** đếm sai mốc thì đơn QR vừa duyệt đã đỏ, màu cảnh báo mất sạch ý nghĩa | T-20, T-22, T-27 | [F-06](finding.md#f-06) | Diễn thử một bữa ăn hoàn chỉnh trong quán; màn hình trạm đọc được từ 1 mét → đóng nốt **[F-31](finding.md#f-31)** |
| **T-29** | FE | `admin/` — settings (nhập **STK ngân hàng**, địa chỉ, logo), products, tables (tải QR), staff, reports **cộng cả 2 nguồn `payments`** | **Nạp:** [step.md §4.2](step.md) · [F-32](finding.md#f-32) · **Đã chốt:** báo cáo **cộng cả 2 nguồn `payments`** — tiền gắn đơn *hoặc* gắn phiên, ràng buộc `chk_pay_target` ([F-04](finding.md#f-04)) · **Bẫy:** 5 mẩu dữ liệu thật (STK, ảnh món, logo, địa chỉ, domain) là việc **owner** ([F-32](finding.md#f-32)) — thiếu thì trang VietQR không chạy thật được | T-28 | — | Chủ quán tự sửa được giá và thông tin quán; trang VietQR chạy thật → đóng **[F-32](finding.md#f-32)** |
| **T-30** | FE ⚠️+DEVOPS | 3 luồng E2E (không nhiều hơn) | **Nạp:** [quality/03](quality/03-frontend.md) · `Makefile` · **Đã chốt:** **đúng 3 luồng**, không nhiều hơn · **Bẫy:** gắn E2E vào `make check` là sửa `Makefile` (lane DEVOPS) ⇒ chẻ task (§9) | T-28 | — | `make check` chạy luôn E2E, vẫn xanh |

### Giai đoạn 4 — Production

> Tuần 8. [status/04](status/04-devops.md#thứ-tự-nên-làm) khuyên **để sau**: làm sớm chỉ tạo cấu hình chờ mốc meo.

| # | Lane | Task | Context | Cần xong trước | Finding phải đóng | Đầu ra kiểm chứng được |
|---|---|------|---------|----------------|-------------------|------------------------|
| **T-31** | DEVOPS | `Caddyfile` — nhớ `flush_interval -1` cho route SSE | **Nạp:** [step.md §6.4](step.md) · **Đã chốt:** route SSE cần `flush_interval -1` — thiếu là bếp **không nhận** món mới dù HTTPS vẫn xanh · **Bẫy:** chỉ làm sau khi T-22 + T-28 chạy được ở localhost, không thì debug 2 tầng cùng lúc | T-22, T-28 | — | Màn hình bếp nhận món mới qua HTTPS thật |
| **T-32** | DEVOPS | `docker-compose.prod.yml` — không expose 3306/8080, **comment cảnh báo BE chỉ chạy 1 instance** | **Nạp:** [step.md §6.5](step.md) · [F-08](finding.md#f-08) · **Đã chốt:** BE **chỉ 1 instance** vì SSE in-memory — ghi thành **comment cạnh `replicas`** để người sau không tự scale · **Bẫy:** không expose 3306/8080 ra ngoài | T-31 | — | `nmap` từ ngoài chỉ thấy 80/443; comment `replicas` có mặt trong file → đóng **[F-08](finding.md#f-08)** |
| **T-33** | DEVOPS | `deploy/backup.sh` (`gzip -t` + kiểm size, đẩy **rời khỏi VPS**) + **diễn tập restore thật** | **Nạp:** [step.md §6.7](step.md) · [F-27](finding.md#f-27) 🔴 · **Đã chốt:** *backup phải restore được* là 1 trong **3 thứ không thoả hiệp** ([quality/05 §G](quality/05-checklist.md)); bản dump phải nằm **rời khỏi VPS** · **Bẫy:** T-47 đang chờ **dump thật** của task này; backup chưa restore thử thì coi như chưa có | T-32 | — | Restore vào DB tạm, số đơn và doanh thu khớp → đóng **[F-27](finding.md#f-27)** |
| **T-34** | DEVOPS | Tag image theo git SHA + thử rollback 30 giây | **Nạp:** [quality/04 §6](quality/04-devops.md) · [F-29](finding.md#f-29) · **Đã chốt:** phải có remote + CI (T-06) mới có chỗ đẩy image tag theo SHA · **Bẫy:** `push --force` và xoá branch là việc **owner** (§11) | T-06, T-32 | [F-22](finding.md#f-22) | Rollback về SHA trước, đo đúng ≤ 30s → đóng **[F-29](finding.md#f-29)** |
| **T-35** | NON-CODE | Đào tạo nhân viên + chạy song song sổ giấy 1 tuần | **Nạp:** [step.md §7](step.md) · **Đã chốt:** chạy **song song sổ giấy 1 tuần**, 3 ngày liên tiếp khớp mới tính; **không deploy giờ bán 6h–11h** ([quality/05 §G](quality/05-checklist.md)) · **Bẫy:** task của **owner + nhân viên**, agent chỉ chuẩn bị tài liệu và số liệu đối chiếu | T-34 | — | 3 ngày liên tiếp số hệ thống khớp sổ giấy |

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
