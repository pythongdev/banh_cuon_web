# AGENTS.md — lane NON-CODE (tài liệu, kế hoạch, quyết định)

> Cập nhật **2026-08-19**. Luật chung ở [/CLAUDE.md](../CLAUDE.md) — không chép về đây.
> Lane này sở hữu: [task.md](../task.md) · [finding.md](../finding.md) · [step.md](../step.md) ·
> [status/](../status/README.md) · [quality/](../quality/README.md) · thư mục này · [README.md](../README.md) · `CLAUDE.md`.
>
> **Vì sao file này ngồi ở `project_preparation/` chứ không ở gốc repo:** `AGENTS.md` ở gốc sẽ tự
> nạp vào **mọi** lane, tức luật giấy tờ chui vào cả session DB/BE/FE — đúng thứ định tuyến §1 muốn tránh.

## Biên nhận của lane này

Lane này **không có compiler**: chữ sai vẫn "build xanh". Nên mỗi thay đổi phải kèm **một lệnh đọc lại**.

| Vừa sửa gì | Lệnh phải dán kèm |
|---|---|
| Một con số trong tài liệu | lệnh đếm ra đúng số đó — vd `ls code/be/migrations/*.up.sql \| wc -l` |
| Đóng một finding giấy tờ | `grep` ra **0 hit** của thứ vừa bỏ, hoặc đúng 1 hit của thứ vừa thêm |
| Chốt một thiết kế | `sed -n '<dòng>,<dòng>p' step.md` in ra đoạn vừa ghi + dòng task trỏ tới nó |
| Cập nhật `status/0X` | biên nhận của **lane đó** (`make check`, `make ps`…), không phải cảm nhận |

## Luật riêng lane NON-CODE

1. **Cấm viết "đã xong / đã sửa" khi chưa có lệnh chứng minh.** Tài liệu đi trước code là cách
   sinh finding ⚠️ MỞ LẠI.
2. **Sửa một sự thật ⇒ truy bản sao ngay**: `grep -rn '<từ khoá>' --include='*.md' .`
   Mọi hit ngoài nhà thật phải thành **link** hoặc bị xoá. Đây là việc chính của lane này.
3. **Commit tài liệu tách khỏi commit code.** Ngoại lệ **duy nhất**: câu tài liệu bị chính thay đổi
   code làm sai — sửa trong cùng commit đó (CLAUDE.md §10), và **chỉ đúng câu đó**, không dọn thêm.
4. **Không thêm file tài liệu mới nếu nó không giữ sự thật mới.** File chỉ liệt kê link thì nội
   dung của nó thuộc về `CLAUDE.md`.
5. **Dài ra không miễn phí.** Mỗi dòng thêm vào `task.md`/`finding.md` là dòng mọi session sau phải
   đọc. Thêm một mục ⇒ tìm một mục để gộp hoặc xoá.
6. **Task giấy tờ vẫn là task**: có mã `T-xx`, có lane, có đầu ra kiểm chứng được, đi qua đủ vòng
   lặp §3 — kể cả bước điểm lùi.
7. Quyết định nghiệp vụ chốt với owner ⇒ ghi vào [step.md](../step.md) hoặc
   [00-scope.md](00-scope.md) **ngay trong session đó**. Quyết định chỉ nằm trong hội thoại là quyết định đã mất.
