# Sổ task — lane BA

> Cập nhật **2026-08-18** · Lane sở hữu: **BA** · Sổ **task** của riêng lane này.
> Sổ **finding** của lane: [finding_BA.md](finding_BA.md). Sổ của lane khác: xem
> [CLAUDE.md §2](../../CLAUDE.md) — lane chưa tách vẫn dùng [/task.md](../../task.md).
> **File này đo *xong / chưa*, không đo *đúng / sai*** — cái đang sai đi sổ finding ([§7](../../CLAUDE.md)).
> **Không chép lý do vào đây.** Mỗi dòng chỉ giữ: việc · thứ tự · biên nhận · trạng thái.
> *Vì sao* của từng bước nằm ở [ke-hoach.md](ke-hoach.md) mục 3 — dòng dưới đây chỉ đặt link tới đó ([§2.1](../../CLAUDE.md)).

## Làm gì tiếp

```bash
grep -n '^| \*\*T-BA-' design/BA/task_BA.md | grep -v '~~' | head -1   # dòng chưa xong đầu tiên
```

Lấy dòng đó **nếu cột *Cần xong trước* đã xong**; chưa xong thì lùi về dòng nó chờ.
Task xong mở đầu bằng `| ~~**T-BA-` nên tự bị bỏ qua.

## Bảng task

| ID | Việc | Chạm | Cần xong trước | Đầu ra kiểm chứng được | Hỏng thì mất gì |
|---|---|---|---|---|---|
| ~~**T-BA-01**~~ ✅ | Dựng lane BA: đăng ký [§1](../../CLAUDE.md) + viết [04-yeu-cau.md](04-yeu-cau.md) ([B0](ke-hoach.md)) | `CLAUDE.md`, `design/BA/04-yeu-cau.md` | — | `grep -c 'design/BA' CLAUDE.md` ≥ 1 **và** `wc -l CLAUDE.md` ≤ 175 → **xong 2026-08-18** (171 dòng / 393 byte) | Mỗi session viết BA vào một chỗ khác nhau, ba tháng sau ba bản không bản nào thắng |
| **T-BA-02** 🔺 | Trả lời 3 câu thành phần một suất + tính lại ví dụ nổ việc ([B1.1](ke-hoach.md)) | `project_preparation/00-scope.md` §4.4, `project_preparation/prompt-fullstack.md` §9.4 | — | `grep -c 'Ba câu chưa có câu trả lời' project_preparation/00-scope.md` → **0** **và** `grep -c 'tính theo cách hiểu cũ' project_preparation/prompt-fullstack.md` → **0** | Bếp nhận phiếu thiếu 4 bánh **mỗi suất trứng/giò**, hoá đơn vẫn đúng nên rất lâu mới lộ ([F-68](../../finding.md#f-68)) |
| **T-BA-03** | Khoá 5 dòng *Còn thiếu* bằng người + hạn ([B1.2](ke-hoach.md)) | `project_preparation/00-scope.md` | — | Mọi dòng bảng *Còn thiếu* có đủ cột *ai lấy* + *hạn* | Tới tuần deploy mới phát hiện không có số tài khoản, không có ảnh món, không có domain |
| **T-BA-04** | Ghi lại quán đang chạy thế nào — một ca sáng ([B2.1](ke-hoach.md)) | `design/BA/03-hien-trang.md` | T-BA-01 ✅ | 5 trạm ở [00-scope §5](../../project_preparation/00-scope.md) đều xuất hiện ≥ 1 lần trong file | Màn hình trạm bắt bếp làm ngược thói quen; 7h30 họ bỏ tablet, phần mềm không lỗi mà không ai dùng |
| **T-BA-05** ⏰ | Đo 4 số nền **trước khi phần mềm lên** ([B2.2](ke-hoach.md)) | `design/BA/03-hien-trang.md` | T-BA-01 ✅ | Mục *Số nền* có mặt, **có ngày đo**, đủ 4 con số | Sau go-live không ai trả lời được *"cái này có đáng không"* — và không bao giờ trả lời được nữa |
| **T-BA-06** | 2 sơ đồ luồng + 4 kênh bán + nhánh hỏng, phủ 3 lát cắt A/B/C ([B3.1](ke-hoach.md)) | `design/BA/01-thiet-ke.md` | T-BA-04 | 4 mã kênh đều có mặt, mỗi mã ≥ 1 nhánh hỏng, **và** lệnh (b) ở [04 §4](04-yeu-cau.md) ra rỗng | FE dựng màn hình theo luồng chưa ai kiểm; nhánh hỏng không ai thiết kế thì quán tự ứng biến giữa giờ đông |
| **T-BA-07** | Máy trạng thái đơn + phiên bàn, bằng ngôn ngữ quán ([B3.2](ke-hoach.md)) | `design/BA/01-thiet-ke.md` | T-BA-06 | Mọi trạng thái có ≥ 1 dòng *tới* và ≥ 1 dòng *từ*, trừ đầu/cuối khai rõ | Ba lane mỗi bên giữ một mảnh trạng thái; chuyển bị cấm không ai viết ra nên không ai test được |
| **T-BA-08** | Ma trận vai × hành động ([B3.3](ke-hoach.md)) | `design/BA/01-thiet-ke.md` | T-BA-07 | Không ô nào rỗng (lệnh `awk` ở [ke-hoach B3.3](ke-hoach.md)) | Mỗi endpoint tự đoán một kiểu phân quyền; sai chỉ lộ khi nhân viên bấm nhầm giữa giờ đông |
| **T-BA-09** | Quy trình dự phòng sổ giấy khi hệ thống chết trong giờ bán ([B3.4](ke-hoach.md)) | `design/BA/01-thiet-ke.md` | T-BA-04 | 5 câu đều có câu trả lời **có tên người**; `grep -c 'sổ giấy' design/BA/01-thiet-ke.md` ≥ 1 | Mất mạng 7h30, quán đầy người, không ai biết chuyển sổ giấy theo bước nào — và mất luôn cách nghiệm thu 2 tuần đầu |
| **T-BA-10** | User story + tiêu chí chấp nhận cho các luồng ([B4.1](ke-hoach.md)) | `design/BA/02-luat.md` | T-BA-06 | `grep -c 'Then'` = `grep -c 'giữ bởi'` trên cùng file | Luồng mô tả được mà không test được; "xong" thành chuyện cảm tính |
| **T-BA-11** | Bảng truy vết quy tắc → lệnh giữ (RTM) ([B4.2](ke-hoach.md)) | `design/BA/02-luat.md`, [finding_BA.md](finding_BA.md), [/task.md](../../task.md) | T-BA-10 | 6 luật README + 11 ràng buộc §4 + 8 bất biến I1–I8 đều có 1 dòng; mỗi ô *lệnh giữ* rỗng kèm đúng 1 mã task/finding | Không ai biết quy tắc nào là luật, quy tắc nào là lời hứa — bỏ mất bước duyệt đơn cũng không gì đỏ |
| **T-BA-12** | 5 chỉ số *chạy tốt nghĩa là gì* + cách lấy số ([B5.1](ke-hoach.md)) | `design/BA/02-luat.md` | T-BA-05 | 5 chỉ số × 3 vế (cách lấy · ngưỡng · so số nền) đều có mặt | Tiền két lệch mà không ai chứng minh được do hệ thống hay do người |
| **T-BA-13** | Chốt lịch soi lại chỉ số sau go-live ([B5.2](ke-hoach.md)) | `design/BA/02-luat.md` | T-BA-12 | `grep -c 'soi lại' design/BA/02-luat.md` ≥ 1, có mốc thời gian cụ thể | Chỉ số có mà không ai đọc = không có |

**Ký hiệu:** 🔺 chặn lane khác · ⏰ có hạn chót cứng · `~~T-BA-xx~~ ✅` đã xong.

## Đối chiếu finding → task

| Finding | Task nào đóng nó |
|---|---|
| [F-BA-01](finding_BA.md#f-ba-01) — bàn trống ⟺ không còn phiên mở, chưa chọn nguồn sự thật | `T-BA-07` (chốt trạng thái) + `T-BA-11` (ghi vào RTM) |
| [F-68](../../finding.md#f-68) — thành phần suất trứng/giò (sổ chung, lane owner+DB) | `T-BA-02` gỡ vế *owner chưa trả lời*; vế migration + test thuộc lane DB |

Finding của lane BA mà **không task nào nhận** ⇒ lỗi của file này, sửa ngay tại mục trên ([§7](../../CLAUDE.md)).

## Quy tắc dùng file này

1. **Một task tại một thời điểm** ([§3](../../CLAUDE.md)). Xong thì gạch `~~`, đánh ✅, ghi ngày + biên nhận **ngay trong dòng đó**.
2. **Không mở sổ finding trong file này.** Thấy cái đang sai ⇒ [finding_BA.md](finding_BA.md) nếu lane BA phải sửa, còn lại về sổ của lane sở hữu.
3. **Dòng nào chạm file ngoài `design/BA/`** (T-BA-02, T-BA-03, T-BA-11) thì session đó khai lane **NON-CODE**, không phải BA — xem [04 §3](04-yeu-cau.md).
4. Vượt kích cỡ task ([§9](../../CLAUDE.md): 1 lane · ≤ 3 file · 1 biên nhận · vừa một session) ⇒ **chẻ trước khi làm**, đánh số mới ở đây.
