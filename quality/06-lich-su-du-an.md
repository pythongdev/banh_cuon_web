# Lịch sử dự án & giải phẫu sổ finding

> Cập nhật **2026-08-14**. File này giữ **một sự thật chưa có nhà nào khác**: *vì sao* sổ finding phình tới cỡ này,
> phân loại theo nguyên nhân chứ không theo lane. Trạng thái từng finding vẫn ở [finding.md](../finding.md) —
> ở đây chỉ đếm và giải thích, **không chép lại dòng nào** (§2.1).
>
> Nguồn dữ liệu: 47 file transcript `.jsonl` (lệnh đọc ở [transcript.md](transcript.md)) + `git log` + [finding.md](../finding.md).

## Lệnh sinh lại mọi con số trong file này

Con số trong tài liệu hỏng sớm nhất (`F-13`), nên §10 bắt ghi lệnh thay vì ghi số. Chạy từ gốc repo:

```sh
d=~/.claude/projects/-Users-monghoaivu-Desktop-code-banh-cuon-web
ls "$d"/*.jsonl | wc -l                                    # số session
grep -c '^### F-' finding.md                               # tổng finding
grep -E '^\| \[F-[0-9]+\]' finding.md | grep -c 'ĐÓNG'     # đã đóng
grep -E '^\| \[F-[0-9]+\]' finding.md | awk -F'|' '{print $5}' | tr -d ' ⚠️' | sort | uniq -c | sort -rn
grep -E '^\| \[F-[0-9]+\]' finding.md | awk -F'|' '{print $3}' | tr -d ' ' | sort | uniq -c | sort -rn
git log --format='%s' | sed 's/[\/:].*//' | sort | uniq -c | sort -rn   # commit theo lane
```

Số dưới đây chụp ngày **2026-08-14**: 47 session · 108 prompt · 62 commit · 65 finding (21 đóng / 44 mở) · 88 mã task.

---

## 1. Dòng thời gian — 6 giai đoạn

| # | Ngày | Session | Bạn làm gì | Kết quả còn lại trong repo |
|---|------|---------|------------|----------------------------|
| 1 | 10/08 sáng | 1 | Mô tả quán, chốt phạm vi MVP: 4 kênh bán, COD + VietQR, 6–11h, 11 bàn, ship free; chốt luật combo/topping | [00-scope.md](../project_preparation/00-scope.md) |
| 2 | 10/08 chiều | ~7 | Dựng sổ sách **trước khi** viết code: định nghĩa "đúng", ảnh chụp hiện trạng, sổ finding, hàng đợi task có cột finding chặn | `quality/`, `status/`, [finding.md](../finding.md), [task.md](../task.md) |
| 3 | 10/08 tối | ~5 | Từ [project_issue.md](../project_preparation/project_issue.md) viết luật làm việc; **bỏ "read path 4 chặng", thay bằng định tuyến lane** | [CLAUDE.md](../CLAUDE.md) §1 |
| 4 | 11/08 | ~4 | Thêm cột *context* cho cả task lẫn finding: session sau cần nạp gì, đóng thế nào mới đúng | task.md, finding.md |
| 5 | 11–12/08 | ~12 | Tách `design/` theo lane (4 file/lane) bằng `git mv`; `git init` + remote GitHub; viết chuẩn prompt; **chạy bài kiểm tra hệ thống** bằng một session tự do (`"thêm cột ghi chú cho bảng orders"`) để đo agent có tự khai lane không | `design/{data_base,backend,frontend}/`, [prompt_guiline.md](prompt_guiline.md) |
| 6 | 13/08 | ~10 | Dọn con trỏ gãy sau các đợt dời; bắt task.md nói được thứ tự ưu tiên + mang sẵn prompt; luật *một cây một session*; hạ lệnh gác §11 xuống cảnh báo; chốt vai trò owner↔agent | CLAUDE.md §11, phần *Vai trò* |

**Đặc điểm xuyên suốt:** 45/62 commit mang tiền tố `NON-CODE`. Bốn ngày qua chủ yếu xây *cách làm việc*, không phải sản phẩm.

## 2. Sản phẩm đang ở đâu

| Phần | Đo bằng | Hiện trạng |
|------|---------|-----------|
| DB | `ls code/be/migrations/*.up.sql` | 5 migration + seed |
| BE | `find code/be -type f \| wc -l` | pricing + test, store + 2 integration test, handler menu, config, Dockerfile |
| FE | `find fe -type f \| wc -l` | **rỗng** — `F-30`, `F-59` |
| Deploy | `make up` | compose + Caddy có, chưa CI (`F-25`), chưa backup (`F-27`) |

## 3. Vì sao có tới 65 finding

Sáu nguyên nhân, xếp theo số dòng nó sinh ra. Đây là phần chính của file này.

### 3.1 Sổ trộn **"lỗi"** với **"việc chưa làm"** — nguyên nhân lớn nhất

```sh
grep -E '^\| \[F-[0-9]+\]' finding.md | grep -v '\[F-65\]' | grep -ciE 'chưa (có|từng|ai|tạo|code|test)'
```

**23 dòng** có dạng *"chưa có X"*: chưa backup, chưa CI, chưa `openapi.yaml`, chưa tầng `service/`,
chưa test đồng thời, chưa `fe/`, chưa dùng `JWT_SECRET`… Đó không phải phát hiện — đó là **lộ trình xây dựng**,
nhà của nó là [task.md](../task.md) và [step.md](../step.md).

Hệ quả đo được: những dòng ấy **không thể đóng** cho tới khi sản phẩm xây xong, nên chúng đọng vĩnh viễn
ở cột MỞ và kéo tỉ lệ đóng xuống 21/65. Nhìn con số 44 MỞ dễ tưởng hệ thống đang hỏng 44 chỗ, thực tế phần lớn là **món nợ
chưa tới lượt**. Sổ mất khả năng báo động vì mọi thứ đều kêu.

### 3.2 Chính việc dời tài liệu tự đẻ finding — 8 dòng, cùng một khuôn, lặp 5 lần

```sh
grep -E '^\| \[F-[0-9]+\]' finding.md | grep -ciE 'con trỏ|trỏ nhà cũ|link \*\*gãy\*\*'
```

`F-43 · F-44 · F-50 · F-51 · F-52 · F-57 · F-60 · F-62` — tất cả sinh ra từ 5 đợt `git mv` gom thiết kế về `design/`
(`T-61` DB → `T-67`/`T-68` BE → `T-74`/`T-76` FE). Khuôn giống hệt nhau mỗi lần: **dời xong, con trỏ ở lane khác gãy**.

Điều đáng nói: đây **không phải sơ suất**, mà là hệ quả trực tiếp của §2.4 — *mỗi file có đúng một lane sở hữu, cấm
tiện tay sửa file lane khác*. Lane dời file **bị cấm** sửa con trỏ nằm trong file của lane khác, nên cách hợp lệ duy
nhất là mở finding + task cho lane kia. Nghĩa là: **luật làm số finding tăng theo thiết kế**, đổi lấy việc không lane
nào âm thầm sửa file lane khác. Cái giá đó có thật và nên biết mình đang trả.

Bài học đã rút nhưng lặp tới lần thứ 5 ⇒ theo §7 nó phải lên thành luật: *đợt dời file phải grep con trỏ **trước** khi
`git mv`, và mở sẵn task dọn cho từng lane bị ảnh hưởng trong cùng commit dời.*

### 3.3 Hệ thống tự quan sát chính nó — ~11 dòng về CLAUDE.md / task.md / finding.md

`F-33` (`AGENTS.md` không tự nạp) · `F-36` (§3 đòi cây sạch toàn repo, §11 cấm dọn hộ ⇒ bước ĐIỂM LÙI không thi hành được) ·
`F-39` (§4 bắt chép một sự thật vào 4–7 nơi, mâu thuẫn §2.1) · `F-41` (biên nhận kiểu *"grep ra 0 hit"* chỉ là allowlist) ·
`F-42`/`F-64` (nhiều session một cây; hai phép đo lọt ca chưa commit) · `F-49` (dòng khai lane bị bỏ im lặng) ·
`F-53` · `F-61` · `F-63` (cột *Finding phải đóng* mang hai nghĩa ngược nhau ⇒ 8 task không bao giờ được mở).

Đây là loại finding **chỉ tồn tại vì có bộ luật để mà sai**. Luật càng chi tiết, càng nhiều cặp điều khoản va nhau, và
mỗi lần va là một dòng mới. Nó lành mạnh — hệ thống đang tự bắt lỗi mình — nhưng nó giải thích vì sao lane NON-CODE
một mình chiếm ~21/65 dòng.

### 3.4 Lane NON-CODE không có compiler

`grep ... awk -F'|' '{print $5}'` cho thấy NON-CODE dẫn đầu số finding. Bốn lane kia có lệnh đỏ khi sai:
`make test-int`, `make check`, `npm run build`, `make up`. NON-CODE chỉ có **người đọc lại** (§8). Lỗi trong tài liệu
vì thế nằm im tới khi có ai đó tình cờ mở đúng dòng — rồi nổi lên hàng loạt trong đúng session đó. Nhiều dòng finding
liền kề nhau về ID (`F-50`→`F-64`) là dấu vết của những lượt rà thủ công như vậy, không phải hệ thống đột nhiên xấu đi.

### 3.5 Tài liệu ghi **con số/phiên bản** thay vì ghi **lệnh sinh ra chúng**

`F-13` (README ghi 26 test, thực 32) · `F-40` (ghi cứng version stack, lệch `go.mod` sau vài giờ) · `F-34` (chép mẫu
`.golangci.yml` schema v1, file thật v2) · `F-11` (index đề xuất lệch index thật) · `F-55` (4 chỗ còn khai "chưa có
remote" khi `origin` đã có) · `F-62` (khai "03/04 chưa tạo" khi đã tạo) · `F-54` (doc nói `lint` chưa vào `make check`,
[Makefile:29](../Makefile#L29) nói ngược lại).

Bảy dòng, **một nguyên nhân duy nhất**, và §10 đã viết ra chính xác để chặn nó. Chúng vẫn xuất hiện vì §10 chỉ chặn
được ở khâu *người viết nhớ ra*, không có lệnh nào bắt. Đây là ứng viên rõ nhất cho một target `make check-docs`.

### 3.6 Định nghĩa "đóng" rất chặt ⇒ tồn kho cao

§7 đòi **bằng chứng chạy được** + một dòng `**Bài học giữ lại:**`, cấm đóng vì "đọc lại thấy ổn", cấm bóp nhỏ finding
cho vừa cái đã làm. Đúng đắn, nhưng hệ quả số học là finding nằm lại lâu. 21/65 đã đóng **không** phải dấu hiệu bỏ bê —
với luật này, một finding chỉ rời sổ khi có commit chứng minh.

## 4. Kết luận — cái nào là bệnh, cái nào là giá phải trả

| Loại | Số dòng ~ | Đánh giá |
|------|-----------|----------|
| Việc chưa làm bị ghi nhầm vào sổ lỗi (3.1) | 23 | **Bệnh.** Sai nhà (§2). Sửa được ngay, xem đề xuất dưới |
| Con trỏ gãy do dời file (3.2) | 8 | **Giá phải trả** cho §2.4 — nhưng lặp 5 lần thì phải lên luật |
| Hệ thống tự bắt lỗi mình (3.3) | 11 | **Lành mạnh.** Đây là thứ đáng có |
| Số/phiên bản ghi cứng (3.5) | 7 | **Bệnh.** §10 đã có luật, thiếu lệnh cưỡng chế |
| Còn lại: ràng buộc ẩn, thiếu dữ liệu thật, sai nghiệp vụ | ~15 | Finding đúng nghĩa |

**Trả lời gọn cho câu "sao nhiều finding thế":** phần lớn không phải vì dự án nhiều lỗi, mà vì **sổ finding đang gánh
hai việc** — vừa là danh sách lỗi, vừa là backlog xây dựng — cộng thêm một bộ luật đủ chặt để tự tố cáo chính nó mỗi
lần hai điều khoản va nhau. Bỏ nhóm 3.1 và 3.5 ra khỏi sổ thì con số thật của "lỗi đang mở" rơi về khoảng 15 dòng.

**Đề xuất (đã mở thành `F-65`):** thêm cột *Loại* vào bảng tổng hợp finding.md với hai giá trị `lỗi` / `nợ`, chuyển
nhóm `nợ` sang task.md và để lại con trỏ. Kiểm chứng: `grep -c '| nợ |' finding.md` = 0 sau khi dọn xong.
