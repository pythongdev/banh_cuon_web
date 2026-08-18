# Bánh cuốn Bà Thanh Cao Bằng

Hệ thống bán hàng cho quán bánh cuốn: web đặt ship/pickup, QR đặt món tại bàn,
POS cho nhân viên đứng quầy và màn hình điều phối việc theo trạm.

- **Hướng dẫn xây dựng đầy đủ:** [step.md](step.md)
- **Phạm vi & bảng giá đã chốt:** [project_preparation/00-scope.md](project_preparation/00-scope.md)
- **Trạng thái chi tiết theo từng tầng:** [status/](status/README.md) — DB, BE, FE, DevOps

## Trạng thái

```bash
make status
```

In ra ảnh chụp derive từ `git` + `go.mod` + code: bao nhiêu migration, bao nhiêu bảng,
endpoint nào đang đăng ký, bao nhiêu hàm test, finding còn mở — **không ô nào viết tay**.

Ở đây từng có một bảng ✅/⬜ gõ tay. Nó ghi *"3 migration"* khi đã có 4, và *"26 unit test"*
khi con số đã khác ([F-13](finding.md#f-13)). Con số chép vào tài liệu hỏng sớm nhất và hỏng
im lặng, nên chỗ này không giữ số nữa — đọc [status/](status/README.md) để biết *vì sao* các
phần đang ở trạng thái đó, và [task.md](task.md) để biết làm gì tiếp.

## Chạy thử

```bash
cp .env.example .env          # đổi mật khẩu nếu chạy thật
cd deploy
docker compose --env-file ../.env up -d --build
docker compose --env-file ../.env --profile tools run --rm seed   # nạp thực đơn
```

Cổng: **8080** (backend), **3306** (MySQL), **3000** (frontend). Nếu máy đang chạy
project khác chiếm các cổng này, đổi `MYSQL_HOST_PORT` / `BE_HOST_PORT` / `FE_HOST_PORT`
trong `.env` — bên trong Docker các service vẫn dùng cổng chuẩn.

Kiểm tra:

```bash
curl -s localhost:8080/healthz
curl -s localhost:8080/api/v1/settings | jq
curl -s localhost:8080/api/v1/products | jq '.categories[].products[] | {name, price_min, price_max}'

# Tính thử giá: 2 combo đầy đủ tái, thịt + mộc nhĩ, nhiều nhân → 68.000đ
curl -s -X POST localhost:8080/api/v1/orders/quote \
  -H 'Content-Type: application/json' \
  -d '{"fulfillment":"dine_in","items":[{"product_id":7,"option_ids":[21,34],"quantity":2}]}' | jq
```

Dừng:

```bash
cd deploy && docker compose --env-file ../.env down          # giữ dữ liệu
cd deploy && docker compose --env-file ../.env down -v       # xoá sạch cả DB
```

## Test

```bash
cd code/be
go test ./...        # test tính giá — thuần Go, không cần database
go build ./...
```

Test tích hợp (cần MySQL đang chạy và đã seed) kiểm tra bảng giá đọc thẳng
từ database, nên bắt được cả lỗi ở tầng nạp dữ liệu:

```bash
TEST_DB_DSN='banhcuon:changeme_app@tcp(127.0.0.1:3306)/banhcuon?parseTime=true&charset=utf8mb4' \
  go test ./internal/store/ -v
```

Không đặt `TEST_DB_DSN` thì các test này tự bỏ qua, `go test ./...` vẫn chạy offline được.

## Bảng giá

| Món | Chay | Thịt thường | Thịt nhiều nhân |
|-----|------|-------------|-----------------|
| Bánh cuốn | 3.000 | 4.000 | 5.000 |
| Trứng chín / tái / vàng | 8.000 | 9.000 | 10.000 |
| Giò (1 chiếc) | — | 9.000 | — |
| Combo đầy đủ (3 bánh cuốn + 1 trứng + 1 giò) | 26.000 | 30.000 | 34.000 |

Giá tính theo công thức `giá chay + phụ thu nhân + phụ thu lượng nhân`, cài trong
[code/be/migrations/seed.sql](code/be/migrations/seed.sql). Đổi giá thì sửa `base_price` và
`price_delta` ở đó (hoặc sau này sửa trực tiếp trên trang Admin), rồi cập nhật
bảng test trong [code/be/internal/menu/pricing_test.go](code/be/internal/menu/pricing_test.go).

## Quy tắc không được phá

1. **Giá luôn tính ở backend** qua `menu.CalcItemPrice`. Frontend chỉ gửi
   `product_id`, `option_ids`, `quantity` — không bao giờ gửi giá.
2. **Snapshot tên + giá** vào `order_items` / `order_item_options` khi đặt đơn.
   Không snapshot thì tăng giá sẽ làm sai toàn bộ đơn cũ và báo cáo doanh thu.
3. **Tiền lưu bằng `INT`, đơn vị VND.** Không dùng `FLOAT`.
4. **Hoá đơn tính trên `table_sessions`**, không phải trên từng `order`.
   Khách gọi 3 lần trong một bữa = 3 đơn nhưng 1 hoá đơn.
5. **Đơn từ QR phải được quầy duyệt** trước khi xuống bếp.
6. **Múi giờ `Asia/Ho_Chi_Minh`** ở MySQL, Go, Docker và VPS — quán chỉ bán
   06:00–11:00 nên lệch múi giờ là hỏng toàn bộ logic mở/đóng cửa.
# banh_cuon_web
# banh_cuon_web
