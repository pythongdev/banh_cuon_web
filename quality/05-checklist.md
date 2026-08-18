# 05 — Checklist tổng hợp

> In ra dán lên tường. Đây là bản rút gọn của [02-luat DB](../design/data_base/02-luat.md), [02-luat BE](../design/backend/02-luat.md), [02-luat FE](../design/frontend/02-luat.md), [04](04-devops.md).

---

## A. Định nghĩa "XONG" — cho mỗi tính năng

Một tính năng chỉ được coi là xong khi **tất cả** đúng:

- [ ] `make check` xanh
- [ ] Nếu động vào DB: có `.up.sql` **và** `.down.sql`, `make db-test` xanh
- [ ] Có ít nhất 1 test happy path + 1 test case lỗi
- [ ] Nếu thêm/sửa endpoint: đã cập nhật `code/be/api/openapi.yaml`, FE đã `npm run gen:api`
- [ ] Nếu có UI: đã thử ở 360px (điện thoại khách) và 768px (tablet quán)
- [ ] Mọi lỗi hiện ra bằng tiếng Việt, kèm hành động cụ thể — không hiện mã lỗi thô
- [ ] Log đủ để debug khi lỗi ở quán: có `request_id`, có `order_id` hoặc `session_id`
- [ ] Nếu có nút gửi request: đã disable khi đang chờ

---

## B. Trước mỗi lần merge

```bash
make check      # lint + test BE + typecheck/lint/test FE
make db-test    # nếu có migration mới
```

- [ ] Không có `any` trong TypeScript
- [ ] Không có `err` bị bỏ quên trong Go (`errcheck` đã bắt)
- [ ] Không commit `.env`, không hardcode mật khẩu/secret
- [ ] Thao tác ghi nhiều bảng đã bọc transaction
- [ ] Endpoint mới có kiểm tra quyền (role) và có test trả 403

---

## C. Trước mỗi lần deploy production

Thứ tự này quan trọng — làm sai thứ tự là mất dữ liệu:

1. [ ] `make check` xanh, CI xanh
2. [ ] **Backup:** `./deploy/backup.sh` — kiểm tra file mới tồn tại và size hợp lý
3. [ ] Migration đã chạy thử trên staging (DB restore từ backup production)
4. [ ] Ghi lại git SHA đang chạy (để biết rollback về đâu)
5. [ ] **Deploy sau 11h sáng** — không bao giờ trong giờ bán 6h–10h
6. [ ] `curl https://.../healthz` → 200
7. [ ] Đặt thử 1 đơn thật từ điện thoại
8. [ ] Thử 1 luồng POS: mở phiên → gọi món → trạm bấm xong → thu tiền
9. [ ] Xem log 5 phút đầu, không có `level: ERROR` bất thường

---

## D. Hàng ngày (sau khi đóng quán)

- [ ] Backup tự động đã chạy? (`ls -lh /home/deploy/backups | tail -3`)
- [ ] Doanh thu trong hệ thống khớp sổ giấy / tiền mặt trong két?
- [ ] Có `level: ERROR` nào trong log hôm nay không?

Đối chiếu với sổ giấy là biện pháp kiểm tra chất lượng mạnh nhất trong 2 tuần đầu chạy thật. Lệch 1 đồng cũng phải tìm ra lý do.

---

## E. Hàng tháng

- [ ] **Diễn tập restore backup** — restore vào DB tạm trên máy cá nhân, đối chiếu số đơn và doanh thu ([design/data_base/02-luat.md](../design/data_base/02-luat.md) mục 6)
- [ ] Tải một bản backup về máy cá nhân (backup nằm cùng VPS không phải backup)
- [ ] Kiểm tra dung lượng ổ VPS: `df -h`
- [ ] Chạy `EXPLAIN` lại cho query phiên bàn và việc theo trạm (dữ liệu lớn dần)
- [ ] Cập nhật dependency có lỗ hổng: `go list -m -u all`, `npm audit`

---

## F. Khi có sự cố ở quán — làm theo thứ tự

```
1. Quán vẫn bán được không?
   ├─ KHÔNG → nhân viên chuyển sang SỔ GIẤY ngay, rồi mới debug
   └─ CÓ    → tiếp tục bước 2

2. Xác định tầng nào hỏng
   curl /healthz          → 503 nghĩa là DB
   docker compose ps      → container nào không "healthy"
   docker compose logs be --tail=200 | grep ERROR

3. Sửa nhanh nhất có thể
   ├─ Vừa deploy xong → ROLLBACK về SHA cũ (30 giây)
   └─ Không phải do deploy → restart container, xem lại log

4. Sau khi quán đóng cửa: viết lại sự cố
```

**Sổ giấy là kế hoạch dự phòng bắt buộc.** Hệ thống nào cũng có lúc sập; quán không được ngừng bán vì điều đó.

### Ghi lại sự cố (viết vào `quality/incidents.md`)

Mỗi sự cố ghi 5 dòng, không cần dài:

```
Ngày:        2026-08-15, 7h20
Triệu chứng: Màn hình trạm gấp trống, nhưng quầy vẫn nhận đơn
Nguyên nhân: SSE mất kết nối, FE không tự reconnect
Ảnh hưởng:   ~15 phút, 8 đơn phải đọc mồm
Đã sửa:      Thêm auto-reconnect + chấm đỏ báo mất kết nối (commit abc123)
Test thêm:   e2e/2-tram-bep.spec.ts — test mất mạng rồi có lại
```

Dòng cuối là quan trọng nhất: **mỗi sự cố phải sinh ra một test.** Không có test thì lỗi đó sẽ quay lại.

---

## G. Ba thứ không bao giờ được thoả hiệp

| # | Quy tắc | Vi phạm = |
|---|---------|-----------|
| 1 | **BE luôn tính lại giá từ DB**, không tin FE | Khách đặt món 0đ |
| 2 | **Backup trước mọi migration**, và backup phải restore được | Mất toàn bộ đơn hàng |
| 3 | **Không deploy trong giờ bán** | Sự cố đúng lúc đông khách nhất |

Ba việc này quan trọng hơn mọi thứ khác trong thư mục [quality/](README.md) cộng lại.
