# Quản lý chất lượng — hệ thống bánh cuốn

> Bổ sung cho [step.md](../step.md). `step.md` trả lời **"xây cái gì"**, thư mục này trả lời **"làm sao biết nó đúng"**.

## Nguyên tắc nền

**Chất lượng chỉ tính khi máy kiểm tra được.** Checklist trong đầu = không tồn tại.

Ba hệ quả:

1. Mọi quy tắc trong thư mục này phải quy về **một lệnh chạy được**, cuối cùng gom vào `make check`.
2. Bug bắt càng sớm càng rẻ: **DB constraint → compiler → lint → test → CI → production**. Đẩy mọi thứ về bên trái nhất có thể.
3. Quán ăn sáng chạy 6h–10h. Lỗi lúc 7h30 không có thời gian debug. Nên ưu tiên **chặn trước** hơn là **sửa nhanh**.

## Các file

| File | Phần | Nội dung chính |
|------|------|----------------|
| **↗ [design/system_design/01-thiet-ke.md](../design/system_design/01-thiet-ke.md)** | Thiết kế | Bất biến của hệ thống, ràng buộc kiến trúc, múi giờ, ADR, **4 lỗ hổng thiết kế đã tìm thấy** — **đã dời khỏi thư mục này 2026-08-19**, về nhà của pha 1 (System design) |
| **↗ [design/data_base/02-luat.md](../design/data_base/02-luat.md)** | DB | Kỷ luật migration, ràng buộc ở DB, tiền là số nguyên, backup phải restore được — **đã dời khỏi thư mục này 2026-08-12**, cùng nhà với thiết kế/hiện trạng/yêu cầu DB |
| **↗ [design/backend/02-luat.md](../design/backend/02-luat.md)** | BE (Go) | golangci-lint, 3 tầng test, test đồng thời, hợp đồng API — **đã dời khỏi thư mục này 2026-08-12**, cùng nhà với thiết kế BE |
| **↗ [design/frontend/02-luat.md](../design/frontend/02-luat.md)** | FE (Next.js) | TypeScript strict, types sinh từ OpenAPI, 3 luồng E2E, test trên thiết bị quán — **đã dời khỏi thư mục này 2026-08-12**, cùng nhà với thiết kế FE |
| [04-devops.md](04-devops.md) | DevOps | Makefile, CI, log có cấu trúc, healthcheck, rollback, diễn tập restore |
| [05-checklist.md](05-checklist.md) | Toàn bộ | Định nghĩa "xong", checklist trước deploy, checklist sau sự cố |
| [finding_guiline.md](finding_guiline.md) | Quy trình | Khuôn **sổ finding cho dự án sau**: cửa vào (finding hay task), 7 cột, 5 luật đóng, 4 phép đo sức khoẻ sổ |
| [task_guiline.md](task_guiline.md) | Quy trình | Khuôn **bảng task cho dự án sau**: 8 cột lõi + 3 cột cho owner, cột nào phải bỏ, 5 phép đo sức khoẻ bảng, 10 bài học, **khi nào tách sổ theo pha/lane** |
| [06-lich-su-du-an.md](06-lich-su-du-an.md) | Quy trình | Dòng thời gian 6 giai đoạn (dựng lại từ transcript) + **giải phẫu sổ finding theo nguyên nhân** — cái nào là bệnh, cái nào là giá phải trả cho §2.4 |

## Áp dụng khi nào — khớp lộ trình 8 tuần

Đừng làm hết ngay tuần 1. Mỗi tuần thêm đúng một lớp:

| Tuần | Việc của `step.md` | Lớp chất lượng thêm vào | File |
|------|--------------------|--------------------------|------|
| **0** | Trước khi viết migration đầu tiên | Rà thiết kế: 4 lỗ hổng — **2 đã vá**, còn `session.total` cache (4.2) và 3 việc trong scope chưa thiết kế (4.4) | [design/system_design/01](../design/system_design/01-thiet-ke.md) |
| 1 | Thiết kế DB, migration, seed | `Makefile`, CI chạy migration up→down→up | [02-luat](../design/data_base/02-luat.md), [04](04-devops.md) |
| 2 | `pricing.go` + API menu | golangci-lint, 11 test giá, coverage gate cho `service/` | [02-luat](../design/backend/02-luat.md) |
| 3 | Đặt món, phiên bàn, nổ combo | Integration test với MySQL thật | [02-luat](../design/backend/02-luat.md) |
| 4 | Auth, POS, thu tiền, SSE | Test đồng thời (2 người cùng chốt 1 bàn), `-race` | [02-luat](../design/backend/02-luat.md) |
| 5 | FE web khách + QR bàn | `tsc --noEmit` vào CI, types sinh từ OpenAPI | [02-luat](../design/frontend/02-luat.md) |
| 6 | FE POS + màn hình trạm | 3 test Playwright, test trên tablet thật | [02-luat](../design/frontend/02-luat.md) |
| 7 | FE admin | Log có cấu trúc + `request_id`, healthcheck | [04](04-devops.md) |
| 8 | Docker, VPS, deploy | Backup + **diễn tập restore thật một lần**, uptime monitor | [02-luat](../design/data_base/02-luat.md), [04](04-devops.md) |

Lý do không làm sớm hơn: tuần 1 chưa có gì chạy thì monitor không có gì để nhìn, và test E2E viết trước khi UI ổn định thì tuần nào cũng phải sửa lại.

## Cổng chất lượng duy nhất

Chỉ cần nhớ một lệnh:

```bash
make check
```

Nó chạy: lint Go → test Go (kèm `-race`) → typecheck TS → lint TS → test FE.
Chi tiết `Makefile` xem [04-devops.md](04-devops.md).

## Ba chỗ dễ mất tiền thật

Xếp theo mức thiệt hại, không phải theo độ khó:

| # | Rủi ro | Chặn ở đâu |
|---|--------|-----------|
| 1 | **Tính sai giá** — combo, option, snapshot giá | 11 test bảng ở [design/backend/02-luat.md](../design/backend/02-luat.md) |
| 2 | **Hai phiên mở trên một bàn** — hoá đơn tách đôi, thu thiếu | `UNIQUE(open_key)` ở DB + test đồng thời |
| 3 | **Mất dữ liệu** — không có backup, hoặc backup không restore được | Diễn tập restore hàng tháng, [design/data_base/02-luat.md §6](../design/data_base/02-luat.md) |

Nếu chỉ đủ sức làm ba việc, làm ba việc này.
