# Bảng task — form nào, cột gì, vì sao có cột đó

> Cập nhật **2026-08-19** · Lane sở hữu: **NON-CODE**. Nhà của **cách dựng bảng task cho một dự án mới**.
> Bảng task thật của dự án này **không còn là một bảng**: [task.md](../task.md) (lane chưa tách) +
> [design/BA/task_BA.md](../design/BA/task_BA.md) + [design/frontend/task_FE.md](../design/frontend/task_FE.md) — cách tách ở **§8**.
> Luật làm việc ở [CLAUDE.md](../CLAUDE.md).
> File này **không giữ trạng thái task nào** — nó giữ *vì sao khuôn có dạng đó* và **cái giá đã trả để biết**.
> Lệch ⇒ task.md / CLAUDE.md thắng. Số liệu dựng lại bằng lệnh ở §5, thống kê gốc ở [06-lich-su-du-an.md](06-lich-su-du-an.md).

**Luận điểm.** Bảng task **không phải danh sách việc**. Nó là **hợp đồng mở session**: một dòng phải đủ để
một session *chưa từng đọc repo* bắt đầu và kết thúc mà không hỏi lại câu nào. Mỗi dòng trả lời đúng ba câu —
**lấy gì để bắt đầu · làm cái gì · lệnh nào chứng minh đã xong**. Cột không phục vụ ba câu đó là cột phải cắt.

---

## 1. Khuôn 8 cột lõi — và 3 cột chỉ dành cho *người*

| Cột | Câu hỏi nó trả lời | Bỏ đi thì hỏng thế nào |
|-----|--------------------|------------------------|
| **`#`** — mã `T-xx` + dấu xong | Dòng này tên gì, xong chưa | Finding/commit không có gì để trỏ tới; không lệnh nào lọc được "chưa xong" |
| **Lane** | Ai làm, nạp gói nào, biên nhận là lệnh nào | Mỗi session tự chọn file để đọc, tự chọn cách chứng minh |
| **Task** | Làm **một** việc gì — động từ + tên file | Dòng nở thành đề tài, không session nào đóng nổi |
| **Context** | **Đầu vào**: nạp gì · đã chốt gì · bẫy ở đâu | Session điều tra lại từ đầu, và **quyết lại** thứ đã quyết |
| **Cần xong trước** | Mở được chưa, theo thứ tự nào | Làm đúng việc sai lúc: FE mock BE, đo trong lúc nguồn nhiễu vẫn chạy |
| **Finding phải đóng** | Có gì đang **sai** chặn task này không | Xây tiếp lên trên một chỗ đã biết là hỏng |
| **Đầu ra kiểm chứng được** | **Lệnh nào** chứng minh xong + đóng finding nào | "Đã viết code" thay cho "đã chạy" |
| **Prompt mở session** | Dòng owner dán vào session mới | Session tự chế cách mở, dòng khai lane biến mất ([F-49](../finding.md#f-49)) |

Tám cột trên là khuôn của **một** sổ nói với **agent**. Sổ nào còn có người thứ hai đọc — owner
nghiệm thu — thì mọc thêm ba cột nữa (sổ BA, sổ FE):

| Cột thêm | Câu nó trả lời | Ai đọc | Bỏ đi thì hỏng thế nào |
|---|---|---|---|
| **Hỏng thì mất gì** | Không làm dòng này thì **quán** chịu gì, bằng ngôn ngữ quán | owner xếp thứ tự | Owner phải tin lời agent về mức quan trọng, không tự chấm được |
| **Giải thích chi tiết** | Task này *thực ra* làm gì — đề bài đủ, không phải nhan đề | agent nhận việc lạ | Nhan đề 15 chữ nở thành 3 cách hiểu; mỗi session làm một kiểu |
| **Owner kiểm tra: mở gì, thấy gì thì xong** | Người **không chạy lệnh** nghiệm thu bằng cách nào | owner gật / trả lại | Lane giấy tờ đóng task bằng cách sửa chữ cho `grep` xanh |

**Ba lớp không thay nhau** — luật đắt nhất của khối này: `grep` xanh chỉ chứng minh **chữ đã đổi**,
không chứng minh **chữ đúng với quán**; và cả hai đều không nói **giao lúc này đã đúng lúc chưa**.
Sổ chỉ có lớp lệnh thì lane giấy tờ luôn có đường đóng task mà không ai được lợi.

Chỗ đặt lớp *giải thích* đã thử **hai** dạng: sổ FE để thành **mục riêng** dưới bảng và chỉ giữ những dòng
**không đóng finding nào** (dòng có finding thì lý do đã có nhà ở mục `### F-xx`); sổ BA gộp thẳng **vào cột**.
Đánh đổi: mục riêng giữ bảng đọc được nhưng bắt owner nhảy hai chỗ; gộp cột thì một dòng phình tới hàng
nghìn byte — chịu được với sổ ngắn, không chịu được với sổ dài (đếm: `grep -c '^| \*\*T-' <sổ>`).

Ba cột dễ làm sai nhất, nói kỹ:

**Cột `#` — cú pháp phải `grep` được.** Dùng `| **T-07** |` cho đang mở và `| ~~**T-07**~~ ✅ |` cho đã xong,
để `grep '^| \*\*T-'` tự bỏ qua dòng xong mà không cần cột *Trạng thái*. Mã task **không bao giờ tái sử dụng**,
kể cả khi dòng bị huỷ — mọi commit và finding cũ đang trỏ vào nó.

**Cột Context — đúng ba mẩu, không hơn.** `Nạp:` file + **đúng mục** phải đọc · `Đã chốt:` quyết định **đã có nhà**
(đặt link, chép lại là đẻ nhà thứ hai) · `Bẫy:` chỗ đã cắn hoặc chắc chắn sẽ cắn. Cột này **không** được nói
"thế nào là xong" — vế đó là của cột đầu ra. Đầu vào và đầu ra là hai sự thật, mỗi cái một ô.

*Mẩu thứ tư mọc ra sau, ở cả hai hướng:* sổ BA/FE cho **`Chạm`** hẳn một cột, `task.md` thì mọc mẩu
`**Chạm:**` bên trong ô Context. Danh sách file là thứ **lệnh đối chiếu được** (`git diff --stat` phải khớp,
§3 TỰ RÀ), khác hẳn ba mẩu kia vốn là văn xuôi ⇒ dự án sau cho nó **cột riêng ngay từ đầu**.

**Cột Finding — một nghĩa, không hai.** Đây là chỗ dự án này trả giá đắt nhất trong bảng
([F-63](../finding.md#f-63)): cột được định nghĩa là *"finding phải ✅ ĐÓNG **trước khi** bắt đầu"*, nhưng
8 dòng lại điền vào đó **chính finding mà task ấy sẽ đóng** — đọc đúng luật thì cả 8 vĩnh viễn không mở được.
Bẫy nằm ở **khuôn chứ không ở người viết**: khi một dòng vừa bị finding chặn vừa đóng finding, ô trống duy nhất
trông hợp lý là ô này. Dự án sau đặt tên cột là **Chặn bởi** và ghi ngay dưới bảng: *finding task này đóng
thì ghi ở cột **Đầu ra**, không ghi ở đây.*

Hai sổ tách sau này (BA, FE) chọn **lối thứ hai: bỏ hẳn cột**, đưa ánh xạ xuống một bảng
*Đối chiếu finding → task* ở cuối sổ. Được — với đúng **một** điều kiện: bảng ấy phải có lệnh dò giữ nó
(§5 phép 4). Không có lệnh thì nó chính là bảng chép tay 32 dòng mà `T-49` đã bỏ, mọc lại dưới tên khác.

## 2. Bốn cột **không** nên có

| Cột hay bị thêm | Vì sao bỏ | Dùng gì thay |
|---|---|---|
| **Ưu tiên** (cao/vừa/thấp) | Chữ không sắp xếp được; 3 tháng sau mọi dòng đều "cao" | Ba tầng ở §4: cờ chặn · đường găng · số thứ tự owner tự chọn |
| **Ước lượng giờ** | Không ai đo lại nên không ai sửa; đã có ràng buộc mạnh hơn là *vừa một session* (§9) | Vượt kích cỡ ⇒ **chẻ dòng**, không ⇒ ước lượng to hơn |
| **Người làm** | Cột **Lane** đã trả lời rồi — và lane mới là thứ quyết định gói nạp + biên nhận | Lane |
| **Trạng thái / % xong** | Suy ra được từ cột `#` và cột đầu ra ⇒ chép là đẻ nhà thứ hai; đúng thứ [F-39](../finding.md#f-39) bắt được | Dấu `~~ ✅` + `make status` |

**Vì sao *Hỏng thì mất gì* (§1) được, mà *Ưu tiên* thì không** — hai cột trông giống nhau: cột kia ghi
**hậu quả**, một sự thật về quán, 3 tháng sau vẫn đúng và so sánh được giữa các dòng; *Ưu tiên* ghi
**thứ hạng**, mà thứ hạng đổi mỗi tuần và không ai đi sửa lại từng ô. Ghi cái không đổi, đừng ghi cái đổi.

Luật chung đứng sau bảng này: **suy ra được bằng lệnh thì cấm chép thành cột.** Mỗi cột thêm vào là một cột
phải sửa tay ở **mọi** dòng mỗi lần đổi luật.

## 3. Tám luật viết một dòng task

1. **Kích cỡ:** 1 lane · ≤ 3 file · 1 đầu ra kiểm chứng được · vừa một session. Vượt ⇒ **chẻ trước khi làm**.
   Task chạm 2 lane là hai task, vì biên nhận của hai lane là hai lệnh khác nhau.
2. **Phép thử task hay finding** (hỏi *trước* khi viết dòng nào): chạy hết kế hoạch **y như nó viết** — dòng này còn không?
   Còn ⇒ **finding** (đang sai bây giờ). Mất ⇒ **task** (chưa tới lượt xây). Câu mở đầu bằng *"chưa có X"* gần như luôn là task.
3. **Đầu ra là lệnh, không phải tính từ.** "Hoạt động tốt", "đã rà" không đóng được task. Sửa lỗi thì đầu ra
   phải **đỏ trên code cũ, xanh trên code mới**, dán cả hai output.
4. **Đếm được bằng lệnh thì ghi lệnh, đừng ghi số.** Con số trong dòng task hỏng sớm nhất — version, số test, số bảng.
5. **Đóng một phần ⇒ ghi rõ phần còn lại và mã task sẽ đóng nốt.** Bóp nhỏ phạm vi cho vừa cái đã làm là cấm.
6. **Dòng dời/đổi tên file phải mở sẵn task dọn con trỏ cho từng lane bị ảnh hưởng, trong cùng commit dời** —
   khuôn này đã lặp 5 lần và đẻ 8 finding ([06 §3.2](06-lich-su-du-an.md)).
7. **Trạng thái chỉ ghi một nơi.** Dấu ✅ + biên nhận ⇒ dòng task. Trạng thái finding ⇒ sổ finding. Ảnh chụp hệ thống ⇒ `status/`.
8. **Sổ tách theo lane ⇒ mã mang tiền tố lane** (`T-BA-14`, `T-FE-07`), và dòng **dời nhà giữ nguyên mã cũ
   trong ngoặc** kèm ngày: *(dời từ `T-07`, 2026-08-18)*. Mã cũ đang bị commit và finding trỏ vào (§8).

## 4. Dòng đầu file phải trả lời "làm gì tiếp" **bằng lệnh**

Khối mở đầu từng dài 39 dòng kể lại session trước; cắt còn 5 dòng lệnh (`T-50`, [F-39](../finding.md#f-39)).
Chuyện session trước đã nằm ở sổ finding + `git log`, chép lại là nhà thứ hai. Ba tầng ưu tiên, đúng thứ tự:

| Tầng | Nghĩa | Lấy ra bằng |
|---|---|---|
| **🔺 cờ chặn** | Hỏng thứ này thì mọi session sau đều sai | `grep -n '^| \*\*T-' task.md \| grep '🔺' \| head -1` |
| **Đường găng** | Trượt là trượt ngày lên sóng | dòng `**Đường găng` + dò task đầu tiên chưa gạch |
| **⚑n** | Thứ tự owner tự chọn cho việc ngoài đường găng | `grep -o '^| \*\*T-[0-9]*\*\* ⚑[0-9]' task.md \| sort -k3` |

Hết cả ba mới đọc theo thứ tự file — và phải ghi rõ ngay đó: **thứ tự file ≠ thứ tự ưu tiên**.
Giai đoạn 0 xếp trước vì nó là nền, không phải vì nó gấp hơn.

**Sổ đã tách thì ba lệnh trên phải nhận cả danh sách sổ** (`task.md design/*/task_*.md`), kể cả lệnh dò
đường găng — đường găng đi xuyên các sổ nên một dòng `T-BA-14` chưa xong vẫn phải chặn được sổ chung.
Lệnh chỉ dò `task.md` là cách lane vừa tách trở nên vô hình với chính khối *"làm gì tiếp"* (§8).

## 5. Năm phép đo sức khoẻ của bảng task

Lane NON-CODE không có compiler, nên bảng task phải tự kiểm bằng lệnh. Mọi lệnh nhận **danh sách sổ**
(`task.md design/*/task_*.md`), không nhận một tên file — sổ nào không có tên trong glob là sổ không ai đo.
Chạy từ gốc repo:

```sh
grep -c '^| \*\*T-\|^| ~~\*\*T-' task.md design/*/task_*.md          # 1. số dòng task, từng sổ một
grep -h '^| \*\*T-\|^| ~~\*\*T-' task.md design/*/task_*.md \
  | grep -c '⚠️+'                                                    # 2. task 2 lane — phải là 0 (§9)
awk -F'|' '/^\| (~~)?\*\*T-/ && NF < 9 { print FILENAME":"FNR }' task.md   # 3. dòng thiếu cột bắt buộc
awk 'p2 ~ /^\|/ && p1=="" && /^\|/ { h=FILENAME":"FNR; getline n
       if (n !~ /^\|[-: |]+\|$/) print h; p2=p1; p1=n; next }
     { p2=p1; p1=$0 }' task.md design/*/task_*.md                    # 5. dòng trống cắt bảng làm hai
for f in $(grep '^| \[F-' finding.md | grep -v '✅ ĐÓNG' | grep -o 'F-[0-9]*' | sort -u); do
  grep -q "finding.md#$(echo $f | tr 'A-Z' 'a-z'))" task.md design/*/task_*.md || echo "BỎ RƠI: $f"
done                                                                 # 4. finding không task nào đóng
```

Ngưỡng của phép đo 3 = **số cột bắt buộc + 2**, và **tính riêng cho từng sổ**: sổ 8 cột có cột *Prompt mở session*
cố ý điền muộn (§6) ⇒ 7 bắt buộc ⇒ `NF < 9`; sổ 9 cột ⇒ `NF < 10`; sổ 6 cột ⇒ `NF < 8`. Chạy một ngưỡng chung
cho mọi sổ là ra hàng chục dương tính giả rồi không ai nhìn phép đo này nữa.

Phép đo 4 quan trọng nhất và hay bị hiểu ngược: ra tên finding là **lỗi của sổ task**, không phải của sổ finding.
Phép đo 5 là thứ rẻ nhất mà không dự án nào nghĩ tới cho tới lần đầu bị cắn: **một dòng trống giữa bảng markdown
cắt bảng làm hai**, mọi hàng sau nó rơi ra ngoài khi render, và **không lệnh nào đỏ** — owner đọc thấy nửa bảng
mà tưởng đó là cả bảng ([F-BA-02](../design/BA/finding_BA.md#f-ba-02)). Nó phải **bỏ qua** ca hợp lệ duy nhất —
hai bảng khác nhau nằm liền nhau, cách đúng một dòng trống — nhận ra bằng dòng ngăn `|---|` của bảng mới;
thiếu vế đó thì phép đo kêu oan ở mọi file có 2 bảng cạnh nhau, và một phép đo kêu oan là một phép đo bị tắt.
Cả năm lệnh thay cho một bảng đối chiếu 32 dòng chép tay đã bỏ (`T-49`).

## 6. Mười bài học đã trả tiền để biết

| Triệu chứng | Nguyên nhân thật | Luật rút ra |
|---|---|---|
| 23/65 dòng sổ finding là *"chưa có X"*, không bao giờ đóng được | Sổ lỗi bị dùng làm backlog ⇒ mọi thứ đều kêu, mất khả năng báo động | Nợ xây dựng vào **task.md** ngay từ dòng đầu tiên (§3.2) |
| 8 task vĩnh viễn không mở được | Một cột mang hai nghĩa ngược nhau ([F-63](../finding.md#f-63)) | Mỗi cột **một** nghĩa, viết định nghĩa ngay dưới bảng |
| Sửa luật một lần ⇒ phải sửa tay 78 ô *Prompt* | Điền trước cả bảng thứ suy ra được | Điền cột prompt **khi task sắp được giao**; rẻ hơn nữa: đặt **khuôn chung một lần ở đầu sổ**, cột chỉ giữ phần khác nhau (sổ BA); xong thì sinh bằng `make prompt T=T-xx` |
| Khối mở đầu 39 dòng kể chuyện session trước | Tường thuật thay cho lệnh chọn | Dòng đầu file là **lệnh**, không phải nhật ký (§4) |
| Bảng đối chiếu finding→task 32 dòng luôn lệch | Chép thứ suy ra được | Thay bảng bằng lệnh dò (§5) |
| 8 finding con trỏ gãy, cùng một khuôn, lặp 5 lần | Lane dời file **bị cấm** sửa file lane khác — đây là **giá phải trả**, không phải sơ suất | §3.6: mở sẵn task dọn cùng commit dời |
| Số/version trong dòng task lệch code sau vài giờ | Ghi số thay vì ghi lệnh sinh ra số | §3.4 |
| Bảng đối chiếu mất nửa số dòng khi render, đúng nửa bị mất là nửa chặn lane khác | **Một dòng trống** giữa bảng markdown cắt bảng làm hai, không lệnh nào đỏ ([F-BA-02](../design/BA/finding_BA.md#f-ba-02)) | Phép đo 5 (§5) — gác dòng trống trong **mọi** bảng của sổ |
| Một sổ cho mọi lane: thứ tự của lane này là nhiễu của lane kia, lệnh *"làm gì tiếp"* phải cuộn | Một sổ đang phục vụ hai loại người đọc và hai loại biên nhận | Tách sổ theo lane khi đủ **cả ba** dấu hiệu ở §8 — và sửa 4 thứ gãy ngay trong commit tách |
| `sed` đổi hàng loạt đường dẫn đè luôn **output lệnh đã dán** trong ô biên nhận | Ô đầu ra chứa bằng chứng nguyên văn; `sed` không phân biệt bằng chứng với văn xuôi ([F-71](../finding.md#f-71)) | Đổi tên hàng loạt phải **chừa khối trích dẫn output**; ô có output thì sửa tay hoặc không sửa |

## 7. Bản mẫu cho dự án mới

Ngày 1 **không** dựng đủ 8 cột — thêm cột vào đúng lúc nó bắt đầu đau, và ghi lại lý do thêm:

| Lúc nào | Cột tối thiểu |
|---|---|
| Dòng task đầu tiên | `#` · Task · **Đầu ra kiểm chứng được** |
| Khi có > 1 lane (DB/BE/FE/DevOps/giấy tờ) | + Lane |
| Khi một session phải hỏi lại "lấy gì để bắt đầu" | + Context |
| Khi có task làm sai thứ tự, hoặc xây lên chỗ đã biết hỏng | + Cần xong trước · Chặn bởi |
| Khi owner phải gõ lại cùng một đoạn mở session | + Prompt mở session (khuôn chung đặt ở đầu sổ, cột giữ phần khác nhau) |
| Khi owner phải nghiệm thu bằng **mắt**, không bằng lệnh (lane nghiệp vụ, lane giấy tờ) | + Hỏng thì mất gì · Giải thích chi tiết · Owner kiểm tra (§1) |
| Khi lệnh *"làm gì tiếp"* của một lane phải lọc qua dòng của lane khác | tách sổ riêng cho lane đó (§8), **không** thêm cột |

```markdown
| # | Lane | Task | Context | Cần xong trước | Chặn bởi | Đầu ra kiểm chứng được | Prompt mở session |
|---|------|------|---------|----------------|----------|------------------------|-------------------|
| **T-01** | BE | <động từ> `<file>` | **Nạp:** … · **Đã chốt:** … · **Bẫy:** … | — | [F-xx](finding.md#f-xx) | `<lệnh>` → `<kết quả mong đợi>` → đóng **[F-yy]** | Lane: BE · task T-01 · … · dừng khi … |
```

**Cái giá, nói thẳng.** Bảng này không miễn phí: ở dự án này phần lớn commit mang tiền tố `NON-CODE`
(48/67 ngày 2026-08-14 — đếm lại bằng `git log --format='%s' | sed 's/[\/:].*//' | sort | uniq -c | sort -rn`
và `git log --oneline | wc -l`). Đổi lại là mỗi thay đổi đều có
điểm lùi, có biên nhận, và không lane nào âm thầm sửa file lane khác. Dự án một người, một tuần, một lane
thì 3 cột đầu là đủ — dựng cả 8 cột lúc đó chỉ tạo ra sổ sách để bảo trì.

## 8. Khi tách sổ task riêng — chọn **một** trục rồi giữ nguyên

Trước hết chọn **trục tách**, và chỉ một: theo **pha** (`BA → System design → DB → BE → FE → Deploy`)
hay theo **lane** (ai sở hữu file nào). Hai trục gần trùng nhau nên rất dễ dùng lẫn — và lúc đó một
dòng có hai nhà hợp lệ, tức không có nhà nào. Dự án này bắt đầu bằng **một** bảng, tách lẻ theo lane
(BA, FE), rồi **2026-08-19 owner chốt cứng: mỗi pha một sổ task + một sổ finding** — trục là **pha**,
áp dụng cho dòng mới; dòng cũ ở lại sổ chung tới khi có task dời ([CLAUDE.md §2](../CLAUDE.md)).

Dự án sau chọn trục nào cũng được. Ba dấu hiệu dưới đây là lúc trục ấy **bắt đầu trả tiền** — chưa có
dấu hiệu nào mà đã tách thì hai sổ chỉ là hai chỗ để quên:

- Lệnh *"làm gì tiếp"* của một nhóm phải lọc qua dòng của nhóm khác mới ra dòng của mình.
- Nhóm có **biên nhận khác hẳn** (nhóm giấy tờ nghiệm thu bằng lệnh đọc lại, không bằng CI).
- Nhóm có **người đọc riêng**: owner nghiệm thu bằng mắt, cần 3 cột ở §1 mà nhóm code không cần.

Tách thì bốn thứ gãy **cùng lúc**, và phải sửa hết ngay trong commit tách — sửa sau là quãng thời gian
sổ mới vô hình với mọi lệnh:

| Gãy ở đâu | Sửa thế nào |
|---|---|
| Mã task hai sổ đụng nhau (hai session cấp trùng số) | Sổ tách mang **tiền tố của trục** (`T-BA-`, `T-FE-`, `T-DB-`…) + một lệnh in *số kế tiếp* ngay đầu sổ. Dòng dời sang giữ **mã cũ trong ngoặc** (§3.8) |
| Lệnh *"làm gì tiếp"* và mọi phép đo chỉ dò sổ cũ | Nhận **danh sách sổ** `task.md design/*/task_*.md` (§4, §5) — và mở rộng glob ngay khi có sổ nằm ngoài `design/` (ví dụ `deploy/`), nếu không sổ mới vô hình |
| Đường găng đi xuyên hai sổ | Đường găng vẫn là **một dòng ở một nơi** (sổ chung), viết thẳng mã của sổ nào cũng được; lệnh dò dòng chưa xong phải `grep` cả hai sổ |
| Nửa số dòng của lane ở lại sổ cũ | Mục ***Ranh giới với /task.md*** ngay đầu sổ mới: **dòng nào không dời, vì sao, ai được dời** — dời dòng đang nằm ở sổ khác là sửa file lane khác (§2.4 của [CLAUDE.md](../CLAUDE.md)); nửa vời thì hai sổ cùng giữ một sự thật |

Ba luật đi kèm, cái nào cũng đã trả tiền ở dự án này:

1. **Sổ của pha ≠ file của lane.** Dòng nằm ở sổ BA mà sửa `design/backend/` thì session làm nó khai lane
   **BE** và chạy biên nhận BE. *Việc* thuộc lane nghiệp vụ, *file* thuộc lane sở hữu — hai vế khác nhau,
   và dòng chạm 2 lane vẫn phải chẻ (§3.1). Sổ nào cũng phải liệt kê thẳng những dòng rơi vào ca này.
2. **Biên nhận vay phải khai là vay.** Lane chưa có lệnh thật (FE chưa có `package.json` ⇒ chưa có
   `npm run build`) thì mượn lệnh đọc lại của NON-CODE và **đánh dấu** — sổ FE dùng `📄` cho biên nhận vay,
   `🟢` cho lệnh thật. Đánh ✅ bằng biên nhận vay mà không khai là khai sai biên nhận, và không lệnh nào bắt được.
3. **Mỗi sổ task đi kèm đúng một sổ finding cùng lane** + một bảng *Đối chiếu finding → task* ở cuối sổ,
   và bảng ấy chỉ được phép tồn tại vì có phép đo 4 (§5) giữ nó. Nhớ sửa luôn **lệnh đếm của `make status`**:
   sổ tách mà lệnh đếm không tách theo thì sổ mới vô hình với báo cáo ([F-69](../finding.md#f-69)).

**Cái giá của việc tách, nói thẳng:** một sổ thì đọc một chỗ; sáu sổ thì mọi lệnh phải học glob, mọi dòng
chạm lane khác phải khai lại lane, và bảng *Ranh giới* phải được nuôi ở từng sổ. Đổi lại: pha giấy tờ được
cột riêng cho owner, pha code không phải cuộn qua chúng, và mỗi pha đóng/mở sổ theo nhịp của mình.
Dự án một người, một pha thì **đừng tách** — 3 cột ở §7 là đủ.
