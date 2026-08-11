# Trạng thái hiện tại — Bánh cuốn Bà Thanh Cao Bằng

> Cập nhật: **2026-08-11**. Đây là ảnh chụp *thực tế đang có trong repo*, đã kiểm chứng
> bằng cách đọc code và chạy `make check` (build → vet → lint → test), không phải kế hoạch.
> Kế hoạch nằm ở [step.md](../step.md), tiêu chuẩn chất lượng nằm ở [quality/](../quality/),
> việc tiếp theo ở [task.md](../task.md), vấn đề đã biết ở [finding.md](../finding.md).

## Các file trong thư mục này

| File | Phần | Nội dung |
|------|------|----------|
| [01-database.md](01-database.md) | DB | 16 bảng, 4 migration, seed thực đơn — đã xong gần hết |
| [02-backend.md](02-backend.md) | BE (Go) | 5/30+ API. Tính giá xong, đặt đơn chưa có |
| [03-frontend.md](03-frontend.md) | FE (Next.js) | `fe/` mới có file luật, **chưa dòng code nào** |
| [04-devops.md](04-devops.md) | DevOps | Compose dev + `make check` (có lint) chạy được; CI/prod chưa có |

## Tổng quan một bảng

| Tầng | Đã xong | Còn lại | % ước tính |
|------|---------|---------|-----------|
| Database | 16 bảng + seed + ràng buộc ở DB | Chưa có migration cho index báo cáo, chưa có `staff` seed | **~90%** |
| Backend | Menu, tính giá, cài đặt quán | Đặt đơn, QR bàn, auth, POS, SSE, admin, báo cáo | **~20%** |
| Frontend | — | Toàn bộ (4 nhóm route: shop, QR bàn, staff, admin) | **0%** |
| DevOps | Compose dev, Dockerfile, healthcheck, git, `make check` + lint | Remote, CI, Caddy, compose prod, backup | **~45%** |

Tổng thể: **khoảng 25–30% khối lượng**, nhưng phần đã làm là phần *khó nhất về nghiệp vụ*
(mô hình dữ liệu và công thức giá) — nên phần còn lại chủ yếu là code lặp lại theo khuôn có sẵn.

## Kiểm chứng lại trạng thái này

```bash
make check          # build → vet → lint → test, phải EXIT=0
make up             # MySQL + migrate + backend
curl -s localhost:8080/api/v1/settings | jq
make down
```

Đếm bằng lệnh, đừng tin số chép trong tài liệu ([F-13](../finding.md#f-13)):

```bash
git rev-list --count HEAD                              # số commit
grep -c '^| \[F-' finding.md                           # số finding
cd be && go test ./... -v 2>&1 | grep -c '^=== RUN'    # số test
```

## 3 việc nên làm tiếp, theo thứ tự

1. **Tầng `service/order.go` + `POST /api/v1/orders`** (`T-08`). Là mảnh khoá: xong nó thì
   QR bàn, POS và màn hình bếp đều mở đường. Xem [02-backend.md](02-backend.md#việc-tiếp-theo).
   Phải chốt [F-06](../finding.md#f-06) (`waiting` vs `todo`) và [F-07](../finding.md#f-07)
   (bảng chuyển trạng thái) **trước khi** viết dòng đầu tiên.
2. **Seed `staff` + `tables`** ([F-12](../finding.md#f-12), `T-15`/`T-17`). Không có nó thì
   auth và toàn bộ luồng QR không test được đầu-cuối.
3. **Remote git + CI** (`T-06`). 7 commit trên một ổ cứng vẫn chưa phải chống mất dữ liệu,
   và `make check` đã sẵn sàng để CI gọi.

## Hai điểm lệch còn lại giữa tài liệu và thực tế

Cả hai cùng đóng ở `T-04`, gộp một commit dọn tài liệu:

1. **[README.md:15](../README.md#L15) ghi *"26 unit test"*** — thực tế 32 case
   ([F-13](../finding.md#f-13), vẫn 🔓 MỞ). Sửa thì thay bằng **lệnh đếm**, đừng thay bằng số 32 —
   số mới cũng sẽ cũ đi đúng như số cũ.
2. **[README.md](../README.md) ghi cổng 3306/8080; fallback trong
   [docker-compose.yml](../deploy/docker-compose.yml) lại là `3308`/`8081`**
   ([F-14](../finding.md#f-14)). Chạy `make up` thì miễn nhiễm — Makefile đã nhúng
   `--env-file .env` — nhưng README đang bảo người ta gõ `docker compose` thẳng.
