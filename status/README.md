# Trạng thái hiện tại — Bánh cuốn Bà Thanh Cao Bằng

> Cập nhật: **2026-08-10**. Đây là ảnh chụp *thực tế đang có trong repo*, đã kiểm chứng
> bằng cách đọc code và chạy `go build ./...` + `go test ./...`, không phải kế hoạch.
> Kế hoạch nằm ở [step.md](../step.md), tiêu chuẩn chất lượng nằm ở [quality/](../quality/).

## Các file trong thư mục này

| File | Phần | Nội dung |
|------|------|----------|
| [01-database.md](01-database.md) | DB | 16 bảng, 3 migration, seed thực đơn — đã xong gần hết |
| [02-backend.md](02-backend.md) | BE (Go) | 5/30+ API. Tính giá xong, đặt đơn chưa có |
| [03-frontend.md](03-frontend.md) | FE (Next.js) | **Chưa có dòng code nào** |
| [04-devops.md](04-devops.md) | DevOps | Compose dev chạy được; CI/Makefile/prod chưa có |

## Tổng quan một bảng

| Tầng | Đã xong | Còn lại | % ước tính |
|------|---------|---------|-----------|
| Database | 16 bảng + seed + ràng buộc ở DB | Chưa có migration cho index báo cáo, chưa có `staff` seed | **~90%** |
| Backend | Menu, tính giá, cài đặt quán | Đặt đơn, QR bàn, auth, POS, SSE, admin, báo cáo | **~20%** |
| Frontend | — | Toàn bộ (4 nhóm route: shop, QR bàn, staff, admin) | **0%** |
| DevOps | Compose dev, Dockerfile, healthcheck | Makefile, lint, CI, Caddy, compose prod, backup | **~30%** |

Tổng thể: **khoảng 25–30% khối lượng**, nhưng phần đã làm là phần *khó nhất về nghiệp vụ*
(mô hình dữ liệu và công thức giá) — nên phần còn lại chủ yếu là code lặp lại theo khuôn có sẵn.

## Kiểm chứng lại trạng thái này

```bash
cd be
go build ./...      # OK
go test ./...       # ok banhcuon/internal/menu, ok banhcuon/internal/store
```

```bash
cd deploy
docker compose --env-file ../.env up -d --build
docker compose --env-file ../.env --profile tools run --rm seed
curl -s localhost:8080/api/v1/settings | jq
```

## 3 việc nên làm tiếp, theo thứ tự

1. **`git init` + commit mốc này.** Repo hiện **không phải git repo** — mọi thứ đang không
   có lịch sử, một lệnh xoá nhầm là mất sạch. Đây là việc 30 giây, rủi ro cao nhất hiện tại.
2. **Tầng `service/order.go` + `POST /api/v1/orders`.** Là mảnh khoá: xong nó thì QR bàn,
   POS và màn hình bếp đều mở đường. Xem [02-backend.md](02-backend.md#việc-tiếp-theo).
3. **`Makefile` + `.golangci.yml`.** [quality/](../quality/) đặt `make check` làm nguyên tắc
   nền nhưng file đó chưa tồn tại — tiêu chuẩn chưa thực thi được thì chưa tính là có.

## Hai điểm lệch nhỏ giữa tài liệu và thực tế

1. [README.md](../README.md) ghi *"26 unit test"* — thực tế đang **32 case pass**.
2. [README.md](../README.md) ghi cổng 3306/8080; giá trị fallback trong
   [docker-compose.yml](../deploy/docker-compose.yml) lại là `3308`/`8081`.
   Không sao khi chạy đúng `--env-file ../.env`, nhưng ai quên cờ đó sẽ ra cổng khác.
