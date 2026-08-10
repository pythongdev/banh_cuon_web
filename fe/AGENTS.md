# AGENTS.md — lane FE (Next.js)

> Cập nhật **2026-08-10**. Luật chung ở [/CLAUDE.md](../CLAUDE.md) — không chép về đây.
> Thước: [quality/03-frontend.md](../quality/03-frontend.md) · Ảnh chụp: [status/03-frontend.md](../status/03-frontend.md)
>
> **Thư mục này hiện chỉ có file luật — chưa một dòng code FE nào** ([F-30](../finding.md#f-30)).
> Task dựng app là `T-23` (`create-next-app` + service `fe` trong compose + `tsconfig` strict).
> Luật viết trước code là cố ý: `create-next-app` sẽ đẻ file, luật thì không tự sinh ra.

## Biên nhận của lane này

`make test-fe` (typecheck + lint + test) **chưa tồn tại** — nó gắn vào `Makefile` ở `T-23`.
Tới lúc đó, biên nhận là `npm run build` + `tsc --noEmit` chạy tay, dán output.

## Luật riêng lane FE

1. **FE không tính giá.** Mọi con số tiền đến từ `/orders/quote` hoặc từ đơn đã tạo.
   Nhân giá ở client = hai công thức giá, và cái ở client sẽ sai.
2. **Type sinh từ `openapi.yaml`** (`npm run gen:api`), **cấm `any`**, cấm gõ tay type response.
3. **Không tin giá trong `localStorage`.** Giỏ hàng lưu `product_id` + `option_ids` + `quantity`;
   trước checkout luôn gọi `/orders/quote` lại. Món `is_available = false` bị loại khỏi giỏ **có thông báo**.
4. **Chống bấm đúp**: disable nút khi đang gửi, và khoá theo khoá đơn — bấm đúp không được tạo 2 đơn.
5. **Ràng buộc UI đã chốt là nghiệp vụ, không phải gu thẩm mỹ** ([F-31](../finding.md#f-31)):
   chọn Chay ⇒ hàng "Lượng nhân" **biến mất hẳn**, không phải làm mờ.
6. **Màn hình trạm đọc từ 1 mét**: tên món ≥ 24px, số lượng ≥ 40px; màu theo thời gian chờ tính
   **từ lúc lên `todo`**. Bếp thiếu sáng ⇒ không được phân biệt trạng thái **chỉ** bằng màu.
7. **Ba luồng E2E, không nhiều hơn** (`T-30`). Selector dùng `getByRole`/`getByText`;
   `data-testid` chỉ cho số tiền. Cấm bám class Tailwind.
8. Máy khách là **điện thoại + wifi quán**: mọi màn hình phải thử ở 360px và ở mạng chậm.
