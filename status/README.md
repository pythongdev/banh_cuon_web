# Trạng thái hiện tại — Bánh cuốn Bà Thanh Cao Bằng

> Cập nhật: **2026-08-13**. File này **không giữ con số nào**.
> Số đo sống ở một chỗ duy nhất — chạy nó:
>
> ```bash
> make status
> ```
>
> Kế hoạch ở [step.md](../step.md) · thước ở [quality/](../quality/README.md) ·
> việc tiếp theo ở [task.md](../task.md) · vấn đề đã biết ở [finding.md](../finding.md).

## Vì sao ở đây không còn bảng %

Bảng *"Database ~90% · Backend ~20% · DevOps ~45%"* từng nằm đúng chỗ này, cạnh dòng
tự nhận *"đã kiểm chứng bằng cách chạy `make check`"*. Không con số nào trong đó derive
được, nên chúng cũ đi **trong im lặng** — chế độ hỏng tệ nhất, vì không có lúc nào ai phát
hiện ra ([F-13](../finding.md#f-13)). Cùng file này còn từng khuyên *"việc số 1: `git init`,
repo hiện không phải git repo"* khi repo đã có hàng chục commit.

Luật thay thế, áp cho mọi tài liệu: **suy ra được bằng lệnh thì cấm chép thành chữ**
([CLAUDE.md §10](../CLAUDE.md)). `make status` derive từ `git` + `go.mod` + code, và nó
còn tự bắt hai lỗi mà trước đây không lệnh nào bắt:

- **lời khai sai** — link trong `.md` trỏ vào file không tồn tại, hoặc có trên đĩa mà
  chưa vào git (đúng hình dạng [F-01](../finding.md#f-01)/[F-35](../finding.md#f-35):
  finding ghi ✅ ĐÓNG trong khi bản vá còn untracked, clone sạch là mất);
- **lệch phiên bản** — `Go 1.xx` trong tài liệu so với `code/be/go.mod`.

## Bốn file trạng thái giữ cái gì

`make status` trả lời *"đang có bao nhiêu"*. Bốn file dưới đây trả lời **cái mà không lệnh
nào đếm được**: vì sao chỗ này làm thế, cái gì đang chặn cái gì, và cái đã có thì tốt/xấu ở đâu.
Các file ở đây, riêng **DB và FE đã dời** sang `design/data_base/` và `design/frontend/`
(2026-08-12) để bốn sự thật của mỗi lane — thiết kế, luật, hiện trạng, yêu cầu — ở chung một nhà.

| File | Lane sở hữu | Giữ phần không derive được |
|------|-------------|----------------------------|
| **↗ [design/data_base/03-hien-trang.md](../design/data_base/03-hien-trang.md)** | DB | Mỗi ràng buộc ở tầng DB **chặn được sai lầm nào** — `open_key`, `chk_order_dinein`, `chk_pay_target` |
| [02-backend.md](02-backend.md) | BE | Ranh giới tầng `handler → store → menu`, các ca khó `CalcItemPrice` đã xử đúng, và **thứ tự mở khoá** của phần chưa có |
| **↗ [design/frontend/03-hien-trang.md](../design/frontend/03-hien-trang.md)** | FE | 4 nhóm route và **nhóm nào đang bị backend chặn** — chỉ `(shop)/` bắt đầu được ngay |
| [04-devops.md](04-devops.md) | DEVOPS | Ràng buộc vận hành: 1 instance vì SSE in-memory, cấm deploy giờ bán 06:00–11:00 |

Theo [CLAUDE.md §8](../CLAUDE.md), **lane nào sửa file của lane đó** — không ghi hộ nhau,
vì ghi hộ là đoán.

## Kiểm chứng lại

```bash
make status         # ảnh chụp derive được — không ô nào viết tay
make check          # build → vet → lint → test, phải EXIT=0
make up && curl -s localhost:8080/healthz && make down
```
