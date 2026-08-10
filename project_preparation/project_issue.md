phần 1: project issue
1. read path.
2. quản lý đầu ra của session.
3. quản lý đầu vào session 
4. quản lý session quá dài
5. quản lý finding warning trong sesson.
6. one fact one home.
7. agent.md cho db, be, fe, devops
8. vòng lăp làm việc
9. Duplicate Phase State
10. Document Staleness with No Signal
11. Uneven Task Granularity
12. Navigation-only index files cause multi-file context switching
13. Unwanted code changes with no clean rollback point (2026-06-05)
Phần 2 — Kiến Trúc Đúng Từ Đầu
1. File Hierarchy (3 Tầng Rõ Ràng)
TẦNG 1: Rules + Pointers + Current Work ONLY
2. one fact one home
3. "CLAUDE.md Is a Map, Not a Territory"
4. 

---
---

# Bản điền — 2026-08-09, HEAD `c6e1b32` *(agent điền theo outline trên; owner giữ 20 dòng đầu)*

**Là gì.** Bản đồ toàn cảnh: cái gì đang hỏng · đang nợ · đang chưa đo được. §1 đi đúng **13 mục
Phần 1** ở trên, giữ nguyên thứ tự owner viết.

**Nạp khi.** Owner muốn nhìn toàn cảnh, hoặc trước khi chọn lát cắt kế. **Không** nạp lúc session
start — off read-path, và ⑥ đang đỏ.

> ⚠ **File này không phải một cái thước** và **không giữ sự thật** (hard rule 2). Mỗi dòng là **con
> trỏ** tới nhà thật: `harness/FINDINGS.md` (row `F#`) · `harness/TASKS.md` (AC) · `quality/*.md`
> (thước). Mâu thuẫn ⇒ **nhà thật thắng**, dòng ở đây là bug phải sửa.
> Nó ngồi trong `quality/` theo yêu cầu trực tiếp của owner, lệch [`README.md`](README.md) luật 1 và
> luật 5 — cùng ngoại lệ đã khai của [`AGENTS_MD.md`](AGENTS_MD.md). Khai thẳng thay vì giấu.
>
> **Cập nhật:** chấm lại ⇒ **sửa tại chỗ + đổi ngày**. Cấm section *"lần 2"*, cấm `*_LOG.md`
> (README luật 4) — vì ledger thứ hai là cách v2 tới 92 dòng mở / 29 dòng đóng.

---

## 0. Ảnh chụp hôm nay — 5 lệnh, không ô nào viết tay

| Đo cái gì | Lệnh | Kết quả `2026-08-09` |
|---|---|---|
| Ship rate (chỉ số headline) | `head -1 harness/SESSION.md` | **0 trang / 14 ngày** |
| Gate chất lượng | `./harness/tools/check.sh` | **3/11 ĐỎ** — ③ ⑥ ⑩ |
| Lát cắt đang mở | `./harness/tools/status.sh 0` | **ĐỎ** — `make verify-P0` exit 2 |
| Nợ đang mở | `check.sh` ④ | **30 🔵 + 3 🟡 / trần 40** (+14 dòng đã xoá) |
| Cân code ↔ harness | `git log --name-only` | **33** lần chạm `actual_code/` · **259** lần chạm `harness\|quality\|project_preparation` |

Inventory `P0`: **2/18 migration** · sqlc `—` · repo `—` · service `—` · handler `—` · route `—` ·
FE page `—` · chưa có `actual_code/e2e/` ⇒ **mọi seam AC chưa chạy được lần nào**.

> **Đọc một câu:** luật và hạ tầng gần xong, **sản phẩm chưa bắt đầu**. Theo chính thước của harness
> (`quality/HARNESS.md` §1.4): trục A (ship rate) FAIL ⇒ **toàn bài FAIL**, bất kể 7 trục kia xanh.

---

## 1. Mười ba mục Phần 1 — hiện trạng đo được

### 1. Read path

| Đo | Số hôm nay |
|---|---|
| ⑥ route budget | **15131 / 15000 ĐỎ** |
| `FINDINGS.md` | 17 253 B = **38 % ngân sách** |
| `CLAUDE.md` · `SESSION.md` · `PAGES.md` | 10 404 · 5 318 · 4 918 B |
| lane lớn nhất (`DB.md`) · output `status.sh` | 5 694 B · 783 B |

- **`P-1` Ngân sách chống lại chính thứ nó bảo vệ.** ⑥ đếm cả `FINDINGS.md` và output `status.sh`.
  Ghi thêm một rủi ro ⇒ ⑥ đỏ thêm; ship thêm migration/route ⇒ `status.sh` dài ra ⇒ ⑥ cũng đỏ thêm.
  Hôm nay đã đỏ với **2/18 migration và 0 handler**. Chưa có row — §4.
- **`P-2` Van xả không giữ được.** `H-26` kéo ⑥ `15277 → 14962` bằng tay; **một commit sau** đã 15131.
  Drain thủ công chỉ mua được một session.
- **`P-3` Read-path phần lớn là *giáo lý*, không phải *state*** (`quality/HARNESS.md` trục F ⚠️).
  `SESSION.md:5` đã **465 byte** ⇒ ③ đỏ.

### 2. Quản lý đầu ra của session

| Đo | Số hôm nay |
|---|---|
| Row `TASKS.md` **không có biên nhận** | **28 / 57** |
| Anchor `r-*` trong `VERIFICATION.md` | 36 |
| Commit gần nhất qua được gate | **0** — 2 commit cuối đều `--no-verify` |

- **`P-4` Không phân biệt được *chưa làm* với *làm rồi chưa ghi*.** `H-17` **có** `r-H-17` mà ô
  `Biên nhận` vẫn `—`; `H-15`·`H-16`·`H-24`·`H-25` đã landed mà **0 anchor**. Lane code còn
  `status.sh` đối chiếu; task NON_CODE **không lệnh nào derive được**.
- **`P-5` `git log` đọc như đã làm, thật ra mới đăng ký.** `c6e1b32` mang nhãn `S-10` + `P0-FE-7`,
  nhưng `grep -rnE 'Next(\.js)? 14'` vẫn **3 hit** và `fe/AGENTS.md` vẫn nguyên tên ⇒ **cả hai AC
  chưa đạt**. Message commit đang là lời khai, không phải biên nhận.
- **`P-6` CHECKPOINT không còn là cửa** khi ⑩ đỏ vì lý do sai (`F55`): mọi commit phải `--no-verify`,
  và `--no-verify` dùng quen tay thì hook thành đồ trang trí.
- **`P-7` `SESSION.md` kịch trần** — ⑧ báo `resume 15/15`: session sau **không thêm được dòng nào**,
  buộc viết đè lên trạng thái cũ.

### 3. Quản lý đầu vào session

- **`P-8` Nguồn thật không nằm trên đường đọc** (`F57` 🚨): kho v2 có **DDL đã chạy thật** + **menu
  thật**, **0 lane file trỏ tới** ⇒ `P0-DB-1` viết migration bằng suy diễn, biên nhận phải hạ ✅ → ⚠️.
- **`P-9` AC đóng được mà không nhìn vào code** (`F11`): `S-1` chốt `src/stores/` bằng `grep` 3 thư
  mục **doc**, không `grep actual_code/` — luật *"code thắng"* đóng bằng lệnh không đọc code.
- **`P-10` Bảng nguồn task thiếu một nguồn đang chạy thật** (`L4`): `lanes/NON_CODE.md` khai 3 nguồn
  hợp lệ, nhưng **"owner đặt hàng"** đã mở task 2 lần (`S-4`, phiên `AGENTS.md`) mà chưa vào bảng.
- **`P-11` `AGENTS.md` là đầu vào lúc IMPLEMENT nhưng không thuộc trần nào** (`L3`) — không ⑥, không ⑧.

### 4. Quản lý session quá dài

Cơ chế: rule 7 (≤ **160k**, ⚠ 100k) + check ⑤ đọc transcript đang chạy. Hôm nay **64k/160k**. Giá đã
trả: **8 session 134k–225k ngày 08-07 ⇒ 9 commit harness, 0 dòng code**.

- **`P-12` ⑤ chỉ *báo*, không *tách*.** Nó đỏ **sau khi** session đã dài; tách task hoàn toàn tự giác.
- **`P-13` AC vẫn được viết to hơn một session.** `P0-DB-1` từng gánh **18 migration**, phải chẻ 4
  cụm (`H-24`) sau khi đã tồn tại nhiều ngày. Sizing là lời khuyên, không phải checker.
- **`P-14` Nhiều session cùng lúc = crosstalk** (`F16` 🟡, **10 ca**): `git add -A` nuốt task của
  nhau · 3 session cùng sửa một dòng `TASKS.md` · merge nhánh đẻ **trùng id `F46`**. Ngả worktree
  chốt 2026-08-08 nhưng **chưa có checker**; ca "hai session cùng một cây" vẫn hở.

### 5. Quản lý finding / warning trong session

- **`P-15` Đóng vì hết chỗ, không phải vì xong.** 14/14 dòng ở §Đã xoá ghi lý do dạng *"drain ✅ lấy
  chỗ read-path"*. Van xả đang bị dùng như một cái **bơm**, và chỉ chạy khi ⑥ đỏ.
- **`P-16` Đóng hình thức** (`F58` 🚨): `Due` trỏ task mà **AC task đó không có vế nào đóng dòng
  này** — ⑨ khớp id, **không đọc AC**.
- **`P-17` Finding bị bóp cho vừa biên nhận** (`F44` 🚨): `F19` khai **5** cổng, lúc đóng ✅ còn **3**.
- **`P-18` Cấp id hở đúng lane code** (`F0104`): ⑪ rút số nhánh bằng `tr -cd '0-9'` ⇒ `p0-fe-1`·
  `p0-be-1`·`p0-db-1` **đều ra block `01`**.
- **`P-19` Sweep cuối session (rule 6) chưa có checker** — tự khai. Nó tồn tại vì `F58`: rủi ro nói
  3 lượt, 0 lượt thành row có người đóng.
- **`P-20` Ba nơi cùng nhận số check ⑫**: `H-23` (giữ `quality/`) · `H-27` (`Due` ↔ AC) ·
  `AGENTS_MD.md` §M3 (quét `AGENTS.md`). Ai land trước lấy số, hai cái sau **trôi im lặng**. §4.

### 6. One fact one home

| Sự thật | Nhà A | Nhà B | Ai thắng |
|---|---|---|---|
| Version Next | spec `14.2` (3 hit) | code `16.2.12` | code — `F53`/`S-10` **chưa chạy** |
| DDL | spec (0 `CREATE TABLE`) | migration v2 đã chạy thật | code v2 — `F57`·`F54` |
| Đơn hàng | server | localStorage `order_cache_<id>` | server — `F41`, **dữ liệu tiền** |
| Font | token `Be Vietnam Pro` | `layout.tsx` nạp Geist | chưa ai — `F0103` |
| Trạng thái → màu | 7 `orders.status` · 3 `item_status` | 3 token màu | **không hàm nào nối** — `F14` |
| Thư mục store | `src/store/` | `src/stores/` | `S-1`, đóng bằng lệnh không đọc code — `F11` |
| Luật Next lane FE | `lanes/FE.md` | `fe/AGENTS.md` (**đã chép 3 luật**) | `L2` — sẽ trôi, không ai đỏ |
| Số hiệu check ⑫ | `H-23` · `H-27` | `AGENTS_MD` M3 | chưa ai — `P-20` |
| Tiến độ lát cắt | `status.sh` (derive) | `SESSION.md` §Resume (tay) | xem `P-23` |

### 7. `AGENTS.md` cho DB · BE · FE · DevOps

| Lane | Có? | Vấn đề |
|---|---|---|
| FE | ✅ tracked, 25 dòng | **đã chép 3 luật Next** từ `P0-FE-3` (`L2`) · `P0-FE-7` đổi tên ⇒ ra khỏi autoload của Claude Code·Codex·Cursor (`F59`), **chưa chạy** |
| BE | ❌ | lane **duy nhất** có ① thật (docs pin đúng version trong module cache) ⇒ giá trị cao nhất, chưa ai mở task |
| DB | ❌ | nhắm `F54` (chỉ thị `schema.sql`) |
| DEVOPS | ❌ | bị chặn tới khi `M1` xong |
| root repo | ❌ | **vô chủ** (`L1`): DEVOPS sở hữu file gốc nhưng không sở hữu thư mục gốc ⇒ ⑩ đỏ với mọi lane |

- **`P-21` M1·M2·M3 đã chốt nhưng 0 row `TASKS.md`** — quyết định không có người sở hữu là ý kiến.
- **`P-22` ⑫ đếm dòng, không đọc ngữ nghĩa** (tự khai): file 24 dòng chép nguyên 3 luật lane vẫn xanh.

### 8. Vòng lặp làm việc

`ĐỊNH VỊ → READ → PLAN → checkpoint commit → IMPLEMENT → SELF-REVIEW → VERIFY → CHECKPOINT`

| Bước | Đang hỏng chỗ nào |
|---|---|
| checkpoint commit | **không checker nào kiểm nó có tồn tại** — xem `P-31` |
| PLAN (scope contract) | chỉ ⑩ gác, **hậu kiểm** + cửa sổ 10 commit ⇒ lúc ghi vẫn là tự giác |
| SELF-REVIEW | thước lane phần lớn ⬜ *chưa đo được* ở `P0` ⇒ bước này gần như no-op |
| VERIFY | luật *đỏ-trước-xanh-sau* **không lệnh nào kiểm** có đủ 2 output; ② chỉ gác anchor trùng |
| CHECKPOINT | **đang bị chặn cả cây** (`N-1`) ⇒ vòng lặp đứt đúng ở bước ghi nhận |
| Tier | chấm tự giác; Full đòi *plan mode → owner duyệt → build cùng session* ⇒ đụng trần token (`P-12`) |

### 9. Duplicate phase state

- **`P-23`** `SESSION.md` khai *"chỉ được chứa 2 thứ"* (ship rate + lát cắt đang mở), nhưng 15 dòng
  resume hôm nay chứa **13 task id và 8 dấu ✅** — tức chép lại `VERIFICATION.md` + `TASKS.md`.
  ⑧ chỉ **đếm dòng**, không đọc nội dung ⇒ vi phạm đi qua xanh trơn.
- **`P-24`** Trạng thái một lát cắt sống ở **5 chỗ**: `status.sh` (derive) · `SESSION.md` (tay) · ô
  `Biên nhận` `TASKS.md` · anchor `VERIFICATION.md` · cột `Chặn` `PAGES.md`. Chỉ chỗ đầu là sự thật;
  4 chỗ sau là con trỏ — và `P-4` chứng minh chúng **đã** lệch.
- Đây đúng ca đã giết v2: ô status viết tay **sai 4 lần** trước khi bị xoá.

### 10. Document staleness with no signal

| Doc | Lệch gì | Có tín hiệu không |
|---|---|---|
| `quality/HARNESS.md` | chấm ở HEAD `94aee9e` (**21 commit**), nay đã **75 commit** | ❌ không lệnh nào so ngày chấm với HEAD |
| `spec/REBUILD.md` | `Next 14.2` vs code `16.2.12` (`F53`) | ❌ `S-10` mới đăng ký |
| `AGENTS_MD.md` §M3 | khai `fe/AGENTS.md` *"đang untracked"*; `git ls-files` nói **đã tracked** | ❌ lệch trong vòng 1 ngày |
| `TASKS.md` ô `Biên nhận` | 28/57 trống, có cái đã có anchor (`P-4`) | ⚠️ ⑨ khớp id, không khớp trạng thái |
| `quality/*` nói chung | `F21`: **không lệnh nào giữ `quality/`** | ❌ đang chờ `H-23` |

- **`P-25`** Doc lệch **im lặng** là chế độ hỏng tệ nhất (rule 2): bảng con trỏ được phép *thiếu*,
  cấm *sai* — nhưng hôm nay chỉ ① (link gãy) và ③ (dòng dài) đỏ được, **không check nào bắt nội
  dung cũ**.

### 11. Uneven task granularity

- **`P-26`** Biên độ thật của một row `TASKS.md`: từ **sửa 2 dòng spec** (`S-8`) tới **18 migration**
  (`P0-DB-1` cũ, phải chẻ 4) tới **5 skill + 4 hook trong một commit** (`H-6`, ghi thẳng *"GỘP, đừng
  chia 9 commit"*). Cùng đơn vị "1 task" nhưng chênh nhau hàng chục lần.
- **`P-27`** Luật sizing (**1 lane + 1–2 file + 1 AC**) **không có checker**. Ràng buộc duy nhất đang
  hoạt động là ③ (400 byte/dòng) — granularity đang được canh gián tiếp bằng **độ rộng ô Markdown**.
- Hệ quả đã đo: `P0-FE-1` phải tách thành `P0-FE-5`+`P0-FE-6` **sau khi** AC đã viết 5 file.

### 12. Index chỉ để điều hướng ⇒ nhảy nhiều file

- **`P-28`** Một task chạm tối thiểu **8 file điều hướng** trước dòng code đầu: `CLAUDE.md` →
  `SESSION.md` → `OPERATING_PLAN §4` → `status.sh` → `grep TASKS.md` → `lanes/<LANE>.md` →
  `quality/<LANE>.md` (SELF-REVIEW) → `VERIFICATION.md` (VERIFY). ⑥ đo **tổng byte**, không đo **số
  lần nhảy** — chi phí này vô hình với mọi checker.
- **`P-29`** `project_preparation/DOC_MAP.md` (**292 dòng, v1.3, 2026-07-31, tiếng Anh**) vẫn đang
  tracked, trong khi `DECISIONS.md` **D14 `no-doc-map`** chốt *không copy `DOC_MAP.md` sang v3* — và
  `spec/REBUILD.md` (đóng băng) vẫn trỏ tới nó. Quyết định và cây file đang nói ngược nhau.
- **`P-30`** `quality/README.md` · `PAGES.md` · cột `Chặn` đều là index thuần điều hướng; mỗi cái rẻ,
  cộng lại thành `P-28`. Không ai sở hữu **tổng số chặng**.

### 13. Sửa code ngoài ý muốn, không có điểm lùi sạch

- **`P-31`** `checkpoint commit` **trước** IMPLEMENT là điểm lùi duy nhất, và **không checker nào
  kiểm nó tồn tại**. Ngay lúc này cây làm việc có **3 file thay đổi chưa commit** — 0 điểm lùi cho
  phiên đang chạy.
- **`P-32`** Ba ca đã xảy ra: `04ec53a` nuốt `H-9` · `c8e291a` nuốt `S-9` + `globals.css` ·
  `8c8ab1f` nuốt `spec/SCHEMA.md` (**đóng băng**). Cả ba đều là `git add -A` (`F16`·`F55`).
- **`P-33`** ⑩ là **hậu kiểm**: bắt sau khi commit đã vào lịch sử, cửa sổ 10 commit — và khi nó đỏ
  sai (`F55`) thì cách duy nhất để làm tiếp là `--no-verify`, tức tắt luôn cả ⑩ đúng.
- **`P-34`** Lùi thật (`reset --hard`, xoá branch) **thuộc owner** (rule 10) ⇒ agent phát hiện sửa
  nhầm giữa phiên thì không tự lùi được, phải dừng và chờ.

---

## 2. Đang chặn **ngay lúc này** — sửa trước, không chọn việc mới

| # | Vấn đề | Hậu quả đo được | Nhà thật |
|---|---|---|---|
| `N-1` | ⑩ đỏ 2 commit: `8c8ab1f` nhãn FE nuốt `spec/SCHEMA.md` (**đóng băng**) · `c8e291a` nhãn NON_CODE nuốt `globals.css` | CHECKPOINT bị chặn **cả cây** ⇒ commit phải `--no-verify` | `F55` → `H-25` |
| `N-2` | ⑥ đỏ **15131/15000** | mọi session sau trả tiền; tăng theo lượng code (`P-1`) | chưa có row — §4 |
| `N-3` | ③ đỏ: `SESSION.md:5` = **465 byte** > 400 | dòng dài biến `grep` thành `Read` — đúng cái đã giết v2 | sửa tại chỗ (ngả ①) |
| `N-4` | `make verify-P0` exit 2 — `./be/pkg/` chưa tồn tại | **định nghĩa DONE của `P0` chưa ai chạy được** | `P0-BE-1` |

`N-1` là gốc của `N-2`·`N-3`: cửa chung đã đỏ thì mọi vi phạm nhỏ đi qua cùng một lần `--no-verify`.

---

## 3. Nợ theo tầng — 33 dòng đang mở trong `FINDINGS.md`

### 3.1 DB / schema — 7 dòng · `quality/DB.md` chấm **0 ✅ · 2 ⚠️ · 4 ⬜**

| `F#` | Vấn đề | Vì sao cắn | Đóng ở |
|---|---|---|---|
| `F6` 🟡 | Soft delete vô hiệu **3 ràng buộc DDL**: `staff.username` UNIQUE kẹt chỗ · `combo_items→products RESTRICT` không bao giờ bắn · `payments.order_id` UNIQUE đụng sau khi void | DDL trông đúng, chạy sai — không có thời điểm phát hiện | `P0-DB-3` |
| `F47` | Vế BE của `F6` ca 2: chặn thật ở `ProductService.Delete`, DDL chỉ ghi được comment | tách riêng vì `F6` đóng sớm sẽ **nuốt** vế chưa tay nào làm (`F44`) | `P11` |
| `F5` | `total_amount` denormalized, luật bắt tính lại sau **mọi** mutation — không checker | quên một chỗ = **thu tiền sai âm thầm** | `P4` |
| `F45` | `order_number` từ **2 counter không ai đối soát** (Redis `INCR` + `order_sequences`) | Redis chết giữa ngày ⇒ trả số đã in hoá đơn ⇒ đụng UNIQUE ⇒ **mất đường tạo đơn** | `P4` |
| `F57` | Nguồn DDL/menu thật của v2 không lane nào trỏ tới | `P0-DB-1` suy diễn — `P-8` | `S-11` |
| `F54` | Cột `categories`·`product_toppings`·`staff.full_name` không có ở spec nào | lệch thật ⇒ `migration 019+`, không sửa lại `002` | `P2` |
| `F2` 🟡 | Spec có **0 `CREATE TABLE`** ⇒ `schema.sql` viết tay là bịa DDL | đã chốt ngả dump; chờ 18 migration | `P0-DB-4` |

`quality/DB.md` §3 tự khai **T3·T4·T5 ⬜ chưa đo được**. T5 còn nợ **seed**: AC `P0-DB-1…4` test trên
**DB rỗng** ⇒ round-trip xanh không chứng minh `down` giữ được dữ liệu.

### 3.2 BE — 5 dòng · chưa một dòng code Go nào tồn tại

| `F#` | Vấn đề | Vì sao cắn | Đóng ở |
|---|---|---|---|
| `F30` | Spec khai *"Redis chết thì chậm chứ không sai"*, nhưng `is_active` **fail-open** + blacklist `logout:{jti}` **chỉ** ở Redis + access TTL 24h | Redis chết ⇒ **staff bị khoá vẫn vào**, token đã logout sống lại | `P0-BE-1` |
| `F46` | ⑦ in `ok (0 biến, đủ)` khi chưa dòng code nào đọc env — **quét rỗng ≠ không vi phạm** | mọi check mới đều xanh giả tới khi có file để quét | `P0-BE-1` |
| `F15` | Ma trận import 4 tầng không checker **và** không tự khai (trái rule 4) | `handler` import thẳng `internal/db` vẫn `go build` xanh | `P2` |
| `F13` | `products:list` phải bị xoá bởi **cả** topping write; cache ở `P2-BE-4`, handler ở `P11` | nghĩa vụ đi qua khe **9 lát cắt**; menu cũ 5 phút, không lệnh nào đỏ | `P2` |
| `F12` | `API_CONTRACT §7` không ghi mức quyền `GET /orders/:id`; `ENTRY` suy từ chỗ trống | BE làm auth-only ⇒ khách F5: 401 và **không `RECOVERY` nào chạy** | `P4` |

### 3.3 FE — 12 dòng · `quality/FE.md` §D chấm **5 ⛔ ĐỎ · 3 ⚠️**

| `F#` | Vấn đề | Vì sao cắn | Đóng ở |
|---|---|---|---|
| `F10` | `RECOVERY.staffToken.via='qrToken'` nhưng `recover()` chỉ gọi `/auth/refresh` | **nhân viên F5 trên `/kds` bị đá về `/login`** dù cookie refresh còn sống | `P6` |
| `F41` | Spec §9 bắt cache `GET /orders/:id` vào localStorage — trái lane FE luật 3 | **dữ liệu tiền**: bản sao lệch server không có thời điểm phát hiện | `P4` |
| `F50` | `use-entry-contract.ts:114` `setState` đồng bộ trong `useEffect` ⇒ `lint` đỏ | sửa đúng = derive lúc render ⇒ **thiết kế lại hook** `P0-FE-2` | `P0-FE-6` |
| `F0102` | `package.json` **không có script `test`** dù `vitest` + file test đã có | biên nhận lane FE **chạy là lỗi ngay**; `P0-FE-2` phải lách bằng `build` | `P0-FE-5` |
| `F0103` | Token font trỏ `Be Vietnam Pro`, `layout.tsx` nạp Geist | token trỏ font **chưa bao giờ được nạp** ⇒ mọi trang rơi fallback im lặng | `P0-FE-6` |
| `F0101` | Spec §10 cấm hardcode hex — **chưa có checker**; scaffold vi phạm sẵn 3 chỗ | token vừa dựng thành vô dụng nếu component đi đường vòng | `H-23` |
| `F14` | 3 tập trạng thái/màu, **không hàm nào nối** | `P7`–`P10` là 4 cơ hội chế 4 bảng màu lệch | `P0-FE-5` |
| `F40` | `use client`·`revalidate`·`Suspense` = **0 file** | ranh giới server/client do **mặc định** quyết | `P0-FE-6` |
| `F11` | AC `S-1` grep 3 thư mục doc, **không grep `actual_code/`** | `P-9` | `P1-FE-1` |
| `F51` | `<Image>` trỏ host ngoài, `next.config.mjs` rỗng ⇒ `/_next/image` **400** | `build` xanh không chứng minh trang chạy | `P1` |
| `F53` | Spec `14.2` ↔ code `16.2.12` | `S-10` mới **đăng ký** (`P-5`) | `S-10` |
| `F59` | Đổi tên `AGENTS.md` → `agent_fe.md` ⇒ ra khỏi autoload mọi agent ngoài | `next dev` sẽ đẻ lại `AGENTS.md` rỗng luật | `H-27` |

`quality/FE.md` §D còn **5 ô ⛔ ĐỎ chưa ai nhận**: 0 error boundary / offline (máy khách là điện
thoại + wifi quán) · 0 ngân sách bundle, `LCP` = 0 · a11y ≈ 0 trong khi **KDS phân biệt trạng thái
món bằng màu** (bếp thiếu sáng ⇒ đọc nhầm đơn) · FE **không có kênh báo lỗi nào** · type FE vẫn
**chép tay** từ transcript, chưa sinh từ golden.

### 3.4 DevOps — 4 dòng

| `F#` | Vấn đề | Vì sao cắn | Đóng ở |
|---|---|---|---|
| `F44` | `F19` khai **5** cổng v2, lúc đóng ✅ còn **3** ⇒ `3000`·`8080` rơi khỏi ledger | probe `localhost:3000` trả 200 **của v2**, không phải build của bạn | `P0-OPS-5` |
| `F56` | Gate DB **ghi hàng thật** ⇒ phải sau `db-guard`, mà target `Makefile` thuộc DEVOPS | DSN trỏ nhầm = **seed rác vào DB v2** | `P0-OPS-6` |
| `F18` | ⑦ đòi khai `NODE_ENV` trong `.env.example` dù runtime cấp | file mẫu mang dòng inert ⇒ luật tự dạy khai bừa | `H-23` |
| `F20` | **Không có `quality/DEVOPS.md`** | không trục nào hỏi *"deploy này quan sát được không"* | `P13` |

### 3.5 Harness — 5 dòng (chi tiết ở §1 mục 4·5)

`F16` 🟡 (`P-14`) · `F55` (`N-1`) · `F58` (`P-16`) · `F0104` (`P-18`) · `F21` — **không lệnh nào giữ
`quality/`**: bản sao `FE` mồ côi 5 ngày, ô DEVOPS trống, `DB.md §3` từng chấm ✅ bằng văn xuôi.

---

## 4. Vấn đề **chưa có row** — và vì sao ledger đang khoá

`P-1` · `P-4` · `P-20` · `P-23` (và các `P-2x`·`P-3x` khác ở §1) **chưa** có dòng `F#`. Lý do phải
khai thẳng, vì rule 6 cấm bỏ im lặng:

> ④ còn chỗ (30/40) **nhưng ⑥ đang đỏ**, mà `FINDINGS.md` chiếm 38 % ngân sách ⇒ mở thêm row là đẩy
> một check đỏ đỏ thêm. Rule 6 nói *drain trước rồi mở* — và **không dòng nào đủ điều kiện drain**:
> 0 row ✅, 0 row quá 30 ngày (repo mới 7 ngày tuổi).

Tức trần đã thành **cái rọ bịt miệng**: hệ thống hiện **không ghi nhận thêm rủi ro nào một cách hợp
lệ được**. Đây là hình dạng nặng nhất của `P-1`. Bốn row soạn sẵn, mở ngay khi ⑥ về xanh:

| Slug đề xuất | Nội dung | `Due` đề xuất |
|---|---|---|
| `route-budget-fights-its-own-payload` | ⑥ đếm `FINDINGS.md` (38 %) + `status.sh` (tăng theo code) ⇒ ghi nợ và ship code đều làm nó đỏ | task hạ ⑥ (chưa đăng ký) |
| `check-number-triple-claimed` | ⑫ bị `H-23`·`H-27`·`AGENTS_MD` M3 cùng nhận | `H-27` (land sớm nhất) |
| `noncode-progress-has-no-inventory` | task NON_CODE không sinh code ⇒ không lệnh nào derive tiến độ; ô `Biên nhận` đã lệch | task bù biên nhận (chưa đăng ký) |
| `session-md-holds-derived-state` | §Resume giữ 13 task id + 8 ✅ — đúng thứ luật của chính nó cấm; ⑧ chỉ đếm dòng | `H-27` hoặc task hạ ⑥ |

---

## 5. Vấn đề **cấu trúc** — không đóng được bằng một task, phải sống chung

| # | Căng thẳng | Cái giá đang trả | Phanh hiện có |
|---|---|---|---|
| `V-1` | **Harness tự nuôi nó** (`DECISIONS` D9) | 259 lần chạm meta / 33 lần chạm code · 0 trang ship | rule 8 · check ⑤ |
| `V-2` | Ngân sách ⑥ **co lại khi dự án lớn lên** | đỏ với 2/18 migration, 0 handler | chưa có (`P-1`) |
| `V-3` | **Checker chưa từng đỏ ≠ checker đúng** | nhiều trục `quality/*` là "quét 0 file" | luật ⬜ `CHƯA ĐO ĐƯỢC` |
| `V-4` | Song song ⇒ conflict **ở ledger**, không ở code | `F16` 10 ca | worktree — **chưa có checker** |
| `V-5` | `spec/` đóng băng ↔ rule 3 *code thắng* | mỗi lần lệch phải mở task `S-*` — đã 4 lần | ngả 4 + task `S-*` |
| `V-6` | Cắt theo **trang** ⇒ mối nối là chỗ dễ hỏng nhất (D3) | chưa có `e2e/` ⇒ **0 seam AC từng chạy** | `ENTRY` + `page-contract.test.ts` |
| `V-7` | **Cấm mock BE** ⇒ FE bị chặn thật khi BE chưa xong | `P1` không mở được trước `P1-BE-1` | luật 1 §Giao hàng (cố ý) |
| `V-8` | Nghi thức là **chi phí cố định mỗi task** | task phình cho "bõ công" nếu chấm tier không thật | bảng tier · trần token |

---

## 6. Chuỗi chặn — muốn ship trang đầu tiên, đi đúng thứ tự này

```
N-1 (F55 → H-25) ⇒ mở lại CHECKPOINT cho cả cây
   ├─ N-2 (⑥) · N-3 (③) · 4 row §4          ← trả gate về xanh, rồi mới ghi nợ tiếp
   ├─ F57 → S-11        ← trỏ lane về DDL thật TRƯỚC khi viết migration tiếp
   ├─ P0-DB-2·3·4 (F6) ⇒ P0-DB-5 (sqlc) ⇒ P0-DB-6 (F56 → P0-OPS-6)
   ├─ P0-BE-1 (F30·F46) ⇒ make verify-P0 hết exit 2      ← N-4
   └─ P0-FE-5 (F0102·F14) · P0-FE-6 (F0103·F40·F50) · P0-FE-7 · S-10 (F53)
                                   ⇓
                     P1-BE-1 → P1-FE-1 (F11) → P1-SEAM
                                   ⇓
                       Pages shipped (14d): 0 → 1
```

**Ba việc rẻ nhất mà gỡ được nhiều nhất:** ① `H-25` — mở lại cửa commit · ② `S-11` — chặn `P0-DB-2`
lặp lại lỗi suy diễn của `P0-DB-1` · ③ `P0-FE-5` — thêm script `test`, không có nó thì **không một
task FE nào lấy được biên nhận hợp lệ**.

---

## 7. Đã đóng — đừng mở lại

14 dòng đã đóng và xoá khỏi ledger: `F1`·`F3`·`F4`·`F7`·`F8`·`F9`·`F17`·`F19`·`F22`·`F23`·`F24`·
`F42`·`F43`·`F48`·`F49`. Ba cái còn dư âm:

- `F19` — tách cổng v3 + `make db-guard`. **Nhưng** vế bị bóp còn sống ở `F44`.
- `F23` — hook seam bỏ hết import store ⇒ store `P1`/`P2` **phải tự** `registerChannelSource`.
- `F42` — check ⑩. Nó đang bắt **true positive**, xem `N-1`.

---

## 8. Ràng vào Phần 2 *(owner đang soạn — agent không viết hộ)*

Ba số liệu §1 nên ràng vào bất kỳ đề xuất tầng file nào: **8 chặng điều hướng/task** (`P-28`) ·
**⑥ 15131/15000 và tăng theo code** (`P-1`) · **5 chỗ giữ trạng thái lát cắt** (`P-24`).
Nhà của một đề xuất kiến trúc là `project_preparation/DECISIONS.md` (căng thẳng · chọn · vì sao ·
**cái giá** · hỏng khi); file này chỉ nên giữ **một dòng con trỏ** — nếu không nó thành `P-24` tập 2.

---

## 9. Trần của chính file này

Off read-path ⇒ không tính vào ⑥, **nhưng** ① (link/anchor) và ③ (400 byte/dòng) vẫn quét `quality/`.
Trần: **≤ 400 dòng** (hôm nay 393) · mỗi vấn đề **1 dòng** · không chép nội dung `F#` về đây quá 1 câu.
Vượt trần ⇒ vấn đề đã đóng rời §3 xuống §7 (một dòng) — **không** thêm section.