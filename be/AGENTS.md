# AGENTS.md — lane BE (Go)

> Cập nhật **2026-08-10**. Luật chung ở [/CLAUDE.md](../CLAUDE.md) — không chép về đây.
> Thước: [quality/02-backend.md](../quality/02-backend.md) · Ảnh chụp: [status/02-backend.md](../status/02-backend.md)
> Lane DB có file riêng: [migrations/AGENTS.md](migrations/AGENTS.md).

## Biên nhận của lane này

```bash
make check                  # build → vet → test -race, chạy từ gốc repo
make test-int TEST_DB_DSN='...'   # thêm test tích hợp, cần make up trước
```

`lint` chưa nằm trong `check` — đó là `T-03`, đóng [F-24](../finding.md#f-24). Đừng tự gắn vào
`Makefile` khi đang làm task khác: `Makefile` thuộc lane DevOps.

## Luật riêng lane BE

1. **Giá luôn tính ở BE** qua `menu.CalcItemPrice`. Client gửi `product_id`, `option_ids`,
   `quantity` — **không bao giờ** gửi giá. Nhận giá từ client = lỗi mất tiền.
2. **Snapshot tên + giá** vào `order_items` / `order_item_options` khi tạo đơn, trong cùng transaction.
3. **Tầng chỉ đi một chiều:** `handler → service → store`. Handler không viết SQL, store không biết HTTP.
   Tầng `internal/service/` chưa tồn tại ([F-16](../finding.md#f-16)) — task đầu tiên dựng nó là `T-08`.
4. **Mọi mutation nhiều bảng nằm trong một transaction**, và ghi `order_status_history`.
5. **Tổng tiền phiên tính lại từ dòng món**, không cộng dồn tay — một hàm duy nhất (`RecalcSession`, `T-37`).
6. **Lỗi trả cho người dùng bằng tiếng Việt**, kèm mã lỗi ổn định cho FE.
7. **Test đồng thời chạy `-race`** cho mọi thứ hai người có thể bấm cùng lúc: mở phiên bàn,
   xong task ở trạm, bấm đúp đặt đơn, checkout hai lần.
8. Thêm/đổi endpoint ⇒ cập nhật `be/api/openapi.yaml` cùng commit (file sinh ở `T-13`) — FE sinh type từ đó.

## Bẫy đã trả giá

- `is_active` và blacklist token: Redis chết **không được** thành fail-open.
- Env đã đọc vào config nhưng chưa code nào dùng (`JWT_SECRET`, `QR_SECRET`, `TELEGRAM_*`,
  [F-19](../finding.md#f-19)) — đừng coi "có trong config" là "đã có tính năng".
