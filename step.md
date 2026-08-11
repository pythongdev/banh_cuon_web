# Hướng dẫn xây dựng hệ thống bán bánh cuốn (DB → BE → FE → Deploy)

> **Stack:** MySQL 8.4 LTS + Go 1.26 (Gin + sqlc) + Next.js 16 (App Router, TypeScript, Tailwind 4)
> + Docker Compose + Caddy 2.11.
> Con số ở trên chỉ để đọc cho nhanh — **version chốt nằm ở [be/go.mod](be/go.mod) và
> [deploy/docker-compose.yml](deploy/docker-compose.yml)**; lệch thì hai file đó thắng.
> **Phạm vi đã chốt:** xem [project_preparation/00-scope.md](project_preparation/00-scope.md).

Đây **không chỉ là website bán hàng** — nó là một hệ thống 3 phần:

| Phần | Người dùng | Thiết bị |
|------|-----------|----------|
| **Web đặt hàng** | Khách ship / pickup | Điện thoại khách |
| **QR tại bàn** | Khách ăn tại quán | Điện thoại khách |
| **POS + màn hình trạm** | Nhân viên (quầy, tráng, gấp, canh, dọn) | Tablet/điện thoại quán |

---

## Mục lục

- [Bước 0 — Hiểu luồng nghiệp vụ](#bước-0--hiểu-luồng-nghiệp-vụ)
- [Bước 1 — Chuẩn bị môi trường](#bước-1--chuẩn-bị-môi-trường)
- [Bước 2 — Thiết kế Database](#bước-2--thiết-kế-database)
- [Bước 3 — Backend (Go + Gin)](#bước-3--backend-go--gin)
- [Bước 4 — Frontend (Next.js)](#bước-4--frontend-nextjs)
- [Bước 5 — Ghép BE + FE](#bước-5--ghép-be--fe)
- [Bước 6 — Deploy](#bước-6--deploy)
- [Bước 7 — Vận hành & mở rộng](#bước-7--vận-hành--mở-rộng)
- [Lộ trình 8 tuần](#lộ-trình-8-tuần)

---

## Bước 0 — Hiểu luồng nghiệp vụ

Phải vẽ được luồng này trước khi viết dòng code nào.

### 0.1 Luồng ăn tại bàn (quan trọng nhất — chiếm phần lớn doanh thu)

```
Khách ngồi bàn 5
   │
   ├─── (A) Khách quét QR trên bàn ──────┐
   │                                     │
   └─── (B) Không quét được              │
             │                           │
             └─ Nhân viên đứng quầy      │
                hỏi khách ăn gì ─────────┤
                                         ▼
                            ┌──────────────────────────┐
                            │  PHIÊN BÀN 5 (mở)        │
                            │  gom mọi lượt gọi món    │
                            └────────────┬─────────────┘
                                         │
                        Quầy xác nhận đơn (chống đơn ảo)
                                         │
                    ┌────────────────────┼────────────────────┐
                    ▼                    ▼                    ▼
              TRÁNG BÁNH            GẤP BÁNH              LẤY CANH
           (tráng bánh, trứng)  (gấp, xếp đĩa, giò)   (nước chấm, canh)
                    │                    │                    │
                    └────────────────────┴────────────────────┘
                                         │
                                   Mang ra bàn 5
                                         │
                            Khách gọi thêm → quay lại đầu
                                         │
                                  Quầy thu tiền
                              (tiền mặt / VietQR)
                                         │
                              Đóng phiên bàn 5
                                         │
                                     DỌN BÀN
                                         │
                              Bàn 5 → trống, sẵn sàng
```

**Hai quyết định thiết kế quan trọng ở đây:**

1. **Phiên bàn (`table_session`), không phải đơn hàng, mới là đơn vị tính tiền.**
   Khách gọi 3 lần trong một bữa → 3 `orders`, nhưng chỉ **1 hoá đơn**. Nếu tính tiền theo từng `order`, nhân viên sẽ phải cộng tay và sẽ sai.

2. **Đơn từ QR phải qua bước "quầy xác nhận" trước khi vào bếp.**
   Không có bước này, một người đi ngang quét QR bàn trống có thể đặt 50 suất và bếp sẽ làm thật.

### 0.2 Luồng ship / đặt trước tới lấy

```
Khách vào web → chọn món → giỏ hàng → checkout (tên, SĐT, địa chỉ/giờ lấy)
   → đơn `pending` → Telegram báo chủ quán → quầy xác nhận
   → tráng bánh → gấp bánh → đóng gói → giao / khách tới lấy → hoàn thành
```

Khác luồng tại bàn ở 3 điểm: cần SĐT, không có `table_session`, và có bước đóng gói thay vì mang ra bàn.

### 0.3 Ràng buộc giờ mở cửa

Quán chỉ bán **06:00 – 11:00**. Điều này ảnh hưởng tới cả 3 kênh:

- Ngoài giờ: web hiện "Quán mở cửa 6h–11h sáng", nút đặt hàng bị khoá.
- Đơn `pickup` chỉ cho chọn giờ hẹn trong khung 06:00–11:00.
- Có nút **"Tạm dừng nhận đơn"** ở admin để tắt thủ công khi hết nguyên liệu hoặc nghỉ đột xuất — nút này **ưu tiên cao hơn** giờ mở cửa.

---

## Bước 1 — Chuẩn bị môi trường

### Cài đặt

```bash
brew install go node mysql-client
brew install --cask docker
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Khởi tạo

```bash
cd /Users/monghoaivu/Desktop/code/banh_cuon_web
git init
mkdir -p be fe deploy docs
```

### Cấu trúc thư mục

```
banh_cuon_web/
├── be/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/         # đọc ENV
│   │   ├── db/             # sqlc sinh ra — KHÔNG sửa tay
│   │   ├── handler/        # HTTP handler
│   │   ├── service/
│   │   │   ├── pricing.go  # tính giá — trái tim hệ thống
│   │   │   ├── order.go    # đặt món
│   │   │   ├── session.go  # phiên bàn
│   │   │   ├── kitchen.go  # điều phối trạm
│   │   │   └── payment.go
│   │   ├── middleware/     # auth, cors, logger, ratelimit
│   │   ├── realtime/       # WebSocket/SSE đẩy việc xuống trạm
│   │   └── notify/         # Telegram
│   ├── migrations/
│   ├── query/              # .sql cho sqlc
│   ├── sqlc.yaml
│   └── Dockerfile
├── fe/
│   ├── src/app/
│   │   ├── (shop)/         # web khách: trang chủ, menu, giỏ, checkout
│   │   ├── t/[token]/      # QR tại bàn
│   │   ├── staff/          # POS + màn hình trạm
│   │   └── admin/          # quản trị
│   ├── src/components/
│   ├── src/lib/
│   ├── src/store/
│   └── Dockerfile
├── deploy/
│   ├── docker-compose.yml
│   ├── docker-compose.prod.yml
│   ├── Caddyfile
│   └── backup.sh
├── docs/
└── project_preparation/
```

### `.env.example`

```bash
# --- Database ---
MYSQL_ROOT_PASSWORD=changeme_root
MYSQL_DATABASE=banhcuon
MYSQL_USER=banhcuon
MYSQL_PASSWORD=changeme_app
DB_DSN=banhcuon:changeme_app@tcp(mysql:3306)/banhcuon?parseTime=true&charset=utf8mb4&loc=Asia%2FHo_Chi_Minh

# --- Backend ---
APP_ENV=development
HTTP_PORT=8080
TZ=Asia/Ho_Chi_Minh
JWT_SECRET=doi_thanh_chuoi_random_32_ky_tu_tro_len
QR_SECRET=chuoi_random_khac_dung_cho_token_ban
UPLOAD_DIR=/app/uploads

# --- Frontend ---
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_SITE_NAME=Bánh cuốn Bà Thanh Cao Bằng

# --- Thông báo ---
TELEGRAM_BOT_TOKEN=
TELEGRAM_CHAT_ID=
```

> `.env` vào `.gitignore` ngay từ commit đầu tiên. Chỉ commit `.env.example`.
> Múi giờ phải là `Asia/Ho_Chi_Minh` ở **cả** MySQL, Go và Docker — nếu không, logic "quán mở 6h–11h" sẽ lệch 7 tiếng.

---

## Bước 2 — Thiết kế Database

### 2.1 Sơ đồ quan hệ

```
categories ──n products ──n product_option_groups ──n product_options
                  │
                  └──n product_components      (thành phần combo)
                  └──n product_stations        (món này đi qua trạm nào)

tables ──n table_sessions ──n orders ──n order_items ──n order_item_options
                    │            │
                    │            ├──n order_tasks   (việc cho từng trạm)
                    │            └──n order_status_history
                    │
                    └──n payments n──┘   ← payments gắn vào MỘT trong hai:
                                            table_session_id  (ăn tại bàn)
                                            order_id          (ship / pickup)

staff        store_settings
```

> **Lưu ý về `payments`:** đơn `delivery` và `pickup` **không có** `table_session`, nên `payments` phải gắn được trực tiếp vào `orders`. Bảng có cả hai cột, đều `NULL` được, và một `CHECK` bắt buộc đúng một cột khác `NULL` — xem mục [2.4](#24-migration-3--đơn-hàng-việc-theo-trạm-thanh-toán). Báo cáo doanh thu vì thế phải cộng từ cả hai nguồn.

### 2.2 Migration 1 — Menu

`be/migrations/000001_menu.up.sql`:

```sql
CREATE TABLE categories (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(120) NOT NULL,
  slug        VARCHAR(140) NOT NULL UNIQUE,
  sort_order  INT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE products (
  id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  category_id   BIGINT UNSIGNED NOT NULL,
  name          VARCHAR(200) NOT NULL,
  slug          VARCHAR(220) NOT NULL UNIQUE,
  description   TEXT,
  image_url     VARCHAR(500),
  base_price    INT UNSIGNED NOT NULL,          -- VND. Với món có nhân: đây là GIÁ CHAY
  unit          VARCHAR(30) NOT NULL DEFAULT 'suất',  -- 'suất', 'chiếc'
  is_combo      BOOLEAN NOT NULL DEFAULT FALSE,
  is_available  BOOLEAN NOT NULL DEFAULT TRUE,
  is_featured   BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order    INT NOT NULL DEFAULT 0,
  created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_products_category FOREIGN KEY (category_id) REFERENCES categories(id),
  INDEX idx_products_category (category_id, is_available, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Nhóm tuỳ chọn: "Nhân", "Lượng nhân"
CREATE TABLE product_option_groups (
  id           BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  product_id   BIGINT UNSIGNED NOT NULL,
  name         VARCHAR(120) NOT NULL,
  code         VARCHAR(40)  NOT NULL,          -- 'nhan', 'luong_nhan'
  min_select   TINYINT UNSIGNED NOT NULL DEFAULT 1,
  max_select   TINYINT UNSIGNED NOT NULL DEFAULT 1,
  -- Nhóm này chỉ hiện khi option dưới đây được chọn (NULL = luôn hiện).
  -- Dùng cho luật: "Lượng nhân" chỉ hiện khi Nhân != Chay.
  depends_on_option_id BIGINT UNSIGNED NULL,
  sort_order   INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_optgroup_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
  UNIQUE KEY uq_optgroup_product_code (product_id, code),
  INDEX idx_optgroup_product (product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE product_options (
  id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  group_id      BIGINT UNSIGNED NOT NULL,
  name          VARCHAR(120) NOT NULL,          -- 'Chay', 'Thịt', 'Thịt + mộc nhĩ'
  code          VARCHAR(40)  NOT NULL,          -- 'chay', 'thit', 'thit_mocnhi'
  price_delta   INT NOT NULL DEFAULT 0,
  is_default    BOOLEAN NOT NULL DEFAULT FALSE,
  is_available  BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order    INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_option_group FOREIGN KEY (group_id) REFERENCES product_option_groups(id) ON DELETE CASCADE,
  UNIQUE KEY uq_option_group_code (group_id, code),
  INDEX idx_option_group (group_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE product_option_groups
  ADD CONSTRAINT fk_optgroup_depends
  FOREIGN KEY (depends_on_option_id) REFERENCES product_options(id) ON DELETE SET NULL;

-- Thành phần combo: "Đầy đủ chín" = 3 bánh cuốn + 1 trứng chín + 1 giò
CREATE TABLE product_components (
  id                    BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  combo_product_id      BIGINT UNSIGNED NOT NULL,
  component_product_id  BIGINT UNSIGNED NOT NULL,
  quantity              SMALLINT UNSIGNED NOT NULL DEFAULT 1,
  -- Thành phần này có nhận tuỳ chọn nhân của combo không?
  -- 3 bánh cuốn + 1 trứng = TRUE. Giò = FALSE.
  inherits_options      BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order            INT NOT NULL DEFAULT 0,
  CONSTRAINT fk_comp_combo     FOREIGN KEY (combo_product_id)     REFERENCES products(id) ON DELETE CASCADE,
  CONSTRAINT fk_comp_component FOREIGN KEY (component_product_id) REFERENCES products(id),
  INDEX idx_comp_combo (combo_product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Món này đi qua những trạm nào, theo thứ tự nào
CREATE TABLE product_stations (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  product_id  BIGINT UNSIGNED NOT NULL,
  station     ENUM('quay','trang_banh','gap_banh','canh','don_ban') NOT NULL,
  step_order  TINYINT UNSIGNED NOT NULL DEFAULT 1,
  CONSTRAINT fk_prodstation_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE,
  UNIQUE KEY uq_prodstation (product_id, station)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 2.3 Migration 2 — Bàn, phiên bàn, nhân viên

`be/migrations/000002_tables_staff.up.sql`:

```sql
CREATE TABLE tables (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  name        VARCHAR(40) NOT NULL UNIQUE,     -- 'Bàn 1', 'Bàn 2', 'Vỉa hè 1'
  qr_token    CHAR(32) NOT NULL UNIQUE,        -- random, KHÔNG phải số bàn
  seats       TINYINT UNSIGNED NOT NULL DEFAULT 4,
  status      ENUM('free','occupied','needs_cleaning') NOT NULL DEFAULT 'free',
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  sort_order  INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE staff (
  id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  username       VARCHAR(80) NOT NULL UNIQUE,
  password_hash  VARCHAR(255) NOT NULL,        -- bcrypt
  full_name      VARCHAR(150) NOT NULL,
  role           ENUM('owner','quay','trang_banh','gap_banh','canh','don_ban') NOT NULL,
  pin_code       CHAR(60),                     -- bcrypt của mã PIN 4 số, đăng nhập nhanh trên tablet
  is_active      BOOLEAN NOT NULL DEFAULT TRUE,
  created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Phiên bàn = 1 lượt khách ngồi = 1 hoá đơn, gom nhiều lượt gọi món
CREATE TABLE table_sessions (
  id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  table_id        BIGINT UNSIGNED NOT NULL,
  code            VARCHAR(24) NOT NULL UNIQUE,   -- 'B05-260810-01'
  status          ENUM('open','billing','closed','cancelled') NOT NULL DEFAULT 'open',
  guest_count     TINYINT UNSIGNED NOT NULL DEFAULT 1,
  subtotal        INT UNSIGNED NOT NULL DEFAULT 0,   -- cache, tính lại mỗi lần thêm đơn
  discount        INT UNSIGNED NOT NULL DEFAULT 0,
  total           INT UNSIGNED NOT NULL DEFAULT 0,
  opened_by       BIGINT UNSIGNED,               -- NULL nếu khách tự quét QR mở phiên
  closed_by       BIGINT UNSIGNED,
  opened_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  closed_at       TIMESTAMP NULL,
  CONSTRAINT fk_session_table  FOREIGN KEY (table_id)  REFERENCES tables(id),
  CONSTRAINT fk_session_opener FOREIGN KEY (opened_by) REFERENCES staff(id),
  CONSTRAINT fk_session_closer FOREIGN KEY (closed_by) REFERENCES staff(id),
  INDEX idx_session_table_status (table_id, status),
  INDEX idx_session_opened (opened_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Mỗi bàn chỉ được có TỐI ĐA 1 phiên CHƯA THANH TOÁN XONG.
-- MySQL không có partial unique index, nên dùng cột sinh (generated column).
-- Phải tính cả 'billing', KHÔNG chỉ 'open' — xem cảnh báo bên dưới.
ALTER TABLE table_sessions
  ADD COLUMN open_key BIGINT UNSIGNED
    GENERATED ALWAYS AS (IF(status IN ('open','billing'), table_id, NULL)) STORED,
  ADD UNIQUE KEY uq_session_one_open (open_key);
```

> Cột `open_key` là mẹo quan trọng: nó khiến **database tự chặn** việc mở 2 phiên trên cùng một bàn. Nếu chỉ kiểm tra bằng code Go, hai nhân viên bấm cùng lúc sẽ tạo ra 2 phiên và hoá đơn sẽ bị tách đôi.

> ⚠️ **Vì sao phải là `IN ('open','billing')` chứ không phải `= 'open'`:**
> `status` có 4 giá trị. Nếu cột sinh chỉ nhìn `'open'`, thì ngay khi quầy bấm thu tiền (`open → billing`), `open_key` thành `NULL` và **ràng buộc UNIQUE nhả ra** — mở được phiên thứ hai trên đúng bàn đó.
>
> Kịch bản thật: 7h30, quầy đang tính tiền bàn 5. Khách bàn 5 quét QR gọi thêm một suất → hệ thống mở phiên mới → suất đó rơi vào hoá đơn thứ hai mà không ai để ý → **thu thiếu tiền**, đúng lỗi mà `open_key` sinh ra để chống.

**Quy tắc nghiệp vụ đi kèm:** bàn đang `billing` thì **khoá gọi thêm món**. FE bàn hiện *"Quầy đang tính tiền — muốn gọi thêm xin báo nhân viên"*. Nếu khách vẫn muốn gọi tiếp, quầy đưa phiên `billing → open` trở lại rồi mới gọi. Không có đường nào khác để thêm món vào phiên đang thanh toán.

Test bắt buộc: mở phiên bàn 5 → chuyển `billing` → thử mở phiên thứ hai trên bàn 5 → phải lỗi duplicate key.
Đã viết: `TestOpenKeyChanPhienThuHaiKhiBanDangBilling` trong
[be/internal/store/session_openkey_integration_test.go](be/internal/store/session_openkey_integration_test.go)
— chạy bằng `make test-int TEST_DB_DSN=…`.

> **Trong repo thật**, `open_key` được tạo *inline* ở [000002](be/migrations/000002_tables_staff.up.sql) với
> bản cũ (`= 'open'`, có lỗi), rồi vá bằng [000004_fix_open_key](be/migrations/000004_fix_open_key.up.sql).
> Đoạn `ALTER` ở trên là cách viết gọn cho người đọc lần đầu — muốn biết schema đang chạy thì đọc 000004.

### 2.4 Migration 3 — Đơn hàng, việc theo trạm, thanh toán

`be/migrations/000003_orders.up.sql`:

```sql
CREATE TABLE orders (
  id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  code              VARCHAR(24) NOT NULL UNIQUE,   -- 'BC260810-0007'
  channel           ENUM('web','qr_table','staff_pos') NOT NULL,
  fulfillment       ENUM('delivery','pickup','dine_in') NOT NULL,

  -- Ăn tại bàn
  table_session_id  BIGINT UNSIGNED NULL,
  created_by_staff  BIGINT UNSIGNED NULL,          -- NULL nếu khách tự đặt

  -- Ship / pickup
  customer_name     VARCHAR(150),
  customer_phone    VARCHAR(20),
  address_line      VARCHAR(500),
  pickup_at         DATETIME NULL,                 -- giờ hẹn lấy, phải trong 06:00–11:00

  note              TEXT,
  status            ENUM('pending','confirmed','preparing','ready','served',
                         'delivering','completed','cancelled') NOT NULL DEFAULT 'pending',
  subtotal          INT UNSIGNED NOT NULL,
  shipping_fee      INT UNSIGNED NOT NULL DEFAULT 0,
  discount          INT UNSIGNED NOT NULL DEFAULT 0,
  total             INT UNSIGNED NOT NULL,
  cancel_reason     VARCHAR(300),
  created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  CONSTRAINT fk_order_session FOREIGN KEY (table_session_id) REFERENCES table_sessions(id),
  CONSTRAINT fk_order_staff   FOREIGN KEY (created_by_staff) REFERENCES staff(id),

  -- Đơn tại bàn BẮT BUỘC có phiên bàn; đơn ship BẮT BUỘC có SĐT
  CONSTRAINT chk_order_dinein
    CHECK ( (fulfillment = 'dine_in' AND table_session_id IS NOT NULL)
         OR (fulfillment <> 'dine_in' AND customer_phone IS NOT NULL) ),

  INDEX idx_orders_status_created (status, created_at),
  INDEX idx_orders_session (table_session_id),
  INDEX idx_orders_phone (customer_phone)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_items (
  id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id        BIGINT UNSIGNED NOT NULL,
  product_id      BIGINT UNSIGNED,
  product_name    VARCHAR(200)  NOT NULL,        -- SNAPSHOT
  is_combo        BOOLEAN NOT NULL DEFAULT FALSE,
  base_price      INT UNSIGNED  NOT NULL,        -- SNAPSHOT
  options_price   INT UNSIGNED  NOT NULL DEFAULT 0,
  unit_price      INT UNSIGNED  NOT NULL,        -- base_price + options_price
  quantity        SMALLINT UNSIGNED NOT NULL,
  line_total      INT UNSIGNED  NOT NULL,        -- unit_price * quantity
  note            VARCHAR(300),                  -- 'ít hành', 'không rau'
  CONSTRAINT fk_items_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
  INDEX idx_items_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_item_options (
  id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_item_id  BIGINT UNSIGNED NOT NULL,
  group_name     VARCHAR(120) NOT NULL,          -- SNAPSHOT 'Nhân'
  option_name    VARCHAR(120) NOT NULL,          -- SNAPSHOT 'Thịt + mộc nhĩ'
  price_delta    INT NOT NULL DEFAULT 0,         -- SNAPSHOT
  CONSTRAINT fk_itemopt_item FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE CASCADE,
  INDEX idx_itemopt_item (order_item_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Việc của từng trạm. Combo được "nổ" thành nhiều task theo product_components.
CREATE TABLE order_tasks (
  id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id       BIGINT UNSIGNED NOT NULL,
  order_item_id  BIGINT UNSIGNED NULL,           -- NULL với task cấp đơn (vd: lấy canh)
  station        ENUM('quay','trang_banh','gap_banh','canh','don_ban') NOT NULL,
  step_order     TINYINT UNSIGNED NOT NULL DEFAULT 1,
  label          VARCHAR(300) NOT NULL,          -- 'Bánh cuốn × 3 — thịt+mộc nhĩ, nhiều nhân'
  quantity       SMALLINT UNSIGNED NOT NULL DEFAULT 1,
  status         ENUM('todo','doing','done','cancelled') NOT NULL DEFAULT 'todo',
  assigned_to    BIGINT UNSIGNED NULL,
  started_at     TIMESTAMP NULL,
  done_at        TIMESTAMP NULL,
  created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_task_order    FOREIGN KEY (order_id)      REFERENCES orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_task_item     FOREIGN KEY (order_item_id) REFERENCES order_items(id) ON DELETE CASCADE,
  CONSTRAINT fk_task_assignee FOREIGN KEY (assigned_to)   REFERENCES staff(id),
  INDEX idx_task_station_status (station, status, created_at),
  INDEX idx_task_order (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payments (
  id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id          BIGINT UNSIGNED NULL,        -- thanh toán cho đơn ship/pickup
  table_session_id  BIGINT UNSIGNED NULL,        -- thanh toán cho phiên bàn
  method            ENUM('cash','bank_transfer') NOT NULL,
  amount            INT UNSIGNED NOT NULL,
  status            ENUM('pending','paid','failed','refunded') NOT NULL DEFAULT 'pending',
  reference         VARCHAR(120),                -- nội dung chuyển khoản
  received_by       BIGINT UNSIGNED NULL,
  paid_at           TIMESTAMP NULL,
  created_at        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_pay_order    FOREIGN KEY (order_id)         REFERENCES orders(id),
  CONSTRAINT fk_pay_session  FOREIGN KEY (table_session_id) REFERENCES table_sessions(id),
  CONSTRAINT fk_pay_staff    FOREIGN KEY (received_by)      REFERENCES staff(id),
  -- đúng MỘT trong hai phải khác NULL
  CONSTRAINT chk_pay_target CHECK (
    (order_id IS NOT NULL) + (table_session_id IS NOT NULL) = 1
  ),
  INDEX idx_pay_session (table_session_id),
  INDEX idx_pay_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_status_history (
  id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  order_id    BIGINT UNSIGNED NOT NULL,
  from_status VARCHAR(20),
  to_status   VARCHAR(20) NOT NULL,
  changed_by  BIGINT UNSIGNED NULL,
  created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_history_order FOREIGN KEY (order_id)   REFERENCES orders(id) ON DELETE CASCADE,
  CONSTRAINT fk_history_staff FOREIGN KEY (changed_by) REFERENCES staff(id),
  INDEX idx_history_order (order_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE store_settings (
  id                  TINYINT UNSIGNED PRIMARY KEY DEFAULT 1,
  store_name          VARCHAR(200) NOT NULL DEFAULT 'Bánh cuốn Bà Thanh Cao Bằng',
  hotline             VARCHAR(20),
  address             VARCHAR(500),
  logo_url            VARCHAR(500),
  is_accepting_orders BOOLEAN NOT NULL DEFAULT TRUE,   -- nút tạm dừng thủ công
  open_time           TIME NOT NULL DEFAULT '06:00:00',
  close_time          TIME NOT NULL DEFAULT '11:00:00',
  min_order_amount    INT UNSIGNED NOT NULL DEFAULT 0,
  default_ship_fee    INT UNSIGNED NOT NULL DEFAULT 0, -- quán đang MIỄN PHÍ SHIP
  free_ship_threshold INT UNSIGNED NOT NULL DEFAULT 0, -- 0 = không dùng ngưỡng
  bank_name           VARCHAR(120),
  bank_account_no     VARCHAR(40),
  bank_account_name   VARCHAR(150),
  updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT chk_settings_singleton CHECK (id = 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

### 2.5 Dữ liệu seed — menu thật của quán

`be/migrations/seed.sql`:

```sql
INSERT INTO categories (id, name, slug, sort_order) VALUES
  (1, 'Bánh cuốn', 'banh-cuon', 1),
  (2, 'Ăn kèm',    'an-kem',    2),
  (3, 'Combo',     'combo',     3);

-- base_price = GIÁ CHAY. Nhân và lượng nhân cộng thêm bằng option.
INSERT INTO products (id, category_id, name, slug, base_price, unit, is_combo, sort_order) VALUES
  (1, 1, 'Bánh cuốn',  'banh-cuon',   3000, 'suất',  FALSE, 1),
  (2, 1, 'Trứng chín', 'trung-chin',  8000, 'suất',  FALSE, 2),
  (3, 1, 'Trứng tái',  'trung-tai',   8000, 'suất',  FALSE, 3),
  (4, 1, 'Trứng vàng', 'trung-vang',  8000, 'suất',  FALSE, 4),
  (5, 2, 'Giò',        'gio',         9000, 'chiếc', FALSE, 1),
  -- Combo: 3 bánh cuốn + 1 trứng + 1 giò.
  -- base_price = giá CHAY = 3×3.000 + 8.000 + 9.000 = 26.000
  -- + nhân (4 phần × 1.000)      = 30.000  ← khớp giá lẻ
  -- + nhiều nhân (4 phần × 1.000) = 34.000
  (6, 3, 'Đầy đủ trứng chín', 'day-du-trung-chin', 26000, 'suất', TRUE, 1),
  (7, 3, 'Đầy đủ trứng tái',  'day-du-trung-tai',  26000, 'suất', TRUE, 2),
  (8, 3, 'Đầy đủ trứng vàng', 'day-du-trung-vang', 26000, 'suất', TRUE, 3);

-- Thành phần combo
INSERT INTO product_components (combo_product_id, component_product_id, quantity, inherits_options, sort_order) VALUES
  (6, 1, 3, TRUE,  1), (6, 2, 1, TRUE,  2), (6, 5, 1, FALSE, 3),
  (7, 1, 3, TRUE,  1), (7, 3, 1, TRUE,  2), (7, 5, 1, FALSE, 3),
  (8, 1, 3, TRUE,  1), (8, 4, 1, TRUE,  2), (8, 5, 1, FALSE, 3);

-- Nhóm "Nhân" cho món lẻ (bánh cuốn + 3 loại trứng): phụ thu 1.000
INSERT INTO product_option_groups (id, product_id, name, code, min_select, max_select, sort_order) VALUES
  (1, 1, 'Nhân', 'nhan', 1, 1, 1),
  (2, 2, 'Nhân', 'nhan', 1, 1, 1),
  (3, 3, 'Nhân', 'nhan', 1, 1, 1),
  (4, 4, 'Nhân', 'nhan', 1, 1, 1),
  -- Combo: phụ thu ×4 vì có 4 phần nhận nhân
  (5, 6, 'Nhân', 'nhan', 1, 1, 1),
  (6, 7, 'Nhân', 'nhan', 1, 1, 1),
  (7, 8, 'Nhân', 'nhan', 1, 1, 1);

INSERT INTO product_options (id, group_id, name, code, price_delta, is_default, sort_order) VALUES
  -- món lẻ: +1.000
  (1,  1, 'Chay',            'chay',        0,    TRUE,  1),
  (2,  1, 'Thịt',            'thit',        1000, FALSE, 2),
  (3,  1, 'Thịt + mộc nhĩ',  'thit_mocnhi', 1000, FALSE, 3),
  (4,  2, 'Chay',            'chay',        0,    TRUE,  1),
  (5,  2, 'Thịt',            'thit',        1000, FALSE, 2),
  (6,  2, 'Thịt + mộc nhĩ',  'thit_mocnhi', 1000, FALSE, 3),
  (7,  3, 'Chay',            'chay',        0,    TRUE,  1),
  (8,  3, 'Thịt',            'thit',        1000, FALSE, 2),
  (9,  3, 'Thịt + mộc nhĩ',  'thit_mocnhi', 1000, FALSE, 3),
  (10, 4, 'Chay',            'chay',        0,    TRUE,  1),
  (11, 4, 'Thịt',            'thit',        1000, FALSE, 2),
  (12, 4, 'Thịt + mộc nhĩ',  'thit_mocnhi', 1000, FALSE, 3),
  -- combo: +4.000 (4 phần)
  (13, 5, 'Chay',            'chay',        0,    FALSE, 1),
  (14, 5, 'Thịt',            'thit',        4000, TRUE,  2),
  (15, 5, 'Thịt + mộc nhĩ',  'thit_mocnhi', 4000, FALSE, 3),
  (16, 6, 'Chay',            'chay',        0,    FALSE, 1),
  (17, 6, 'Thịt',            'thit',        4000, TRUE,  2),
  (18, 6, 'Thịt + mộc nhĩ',  'thit_mocnhi', 4000, FALSE, 3),
  (19, 7, 'Chay',            'chay',        0,    FALSE, 1),
  (20, 7, 'Thịt',            'thit',        4000, TRUE,  2),
  (21, 7, 'Thịt + mộc nhĩ',  'thit_mocnhi', 4000, FALSE, 3);

-- Nhóm "Lượng nhân" — CHỈ hiện khi đã chọn Thịt (không hiện khi Chay).
-- depends_on_option_id trỏ tới option 'Thịt' của cùng món.
-- (Với 'Thịt + mộc nhĩ' cần thêm luật ở tầng service — xem mục 3.3.)
INSERT INTO product_option_groups (id, product_id, name, code, min_select, max_select, depends_on_option_id, sort_order) VALUES
  (8,  1, 'Lượng nhân', 'luong_nhan', 1, 1, 2,  2),
  (9,  2, 'Lượng nhân', 'luong_nhan', 1, 1, 5,  2),
  (10, 3, 'Lượng nhân', 'luong_nhan', 1, 1, 8,  2),
  (11, 4, 'Lượng nhân', 'luong_nhan', 1, 1, 11, 2),
  (12, 6, 'Lượng nhân', 'luong_nhan', 1, 1, 14, 2),
  (13, 7, 'Lượng nhân', 'luong_nhan', 1, 1, 17, 2),
  (14, 8, 'Lượng nhân', 'luong_nhan', 1, 1, 20, 2);

INSERT INTO product_options (group_id, name, code, price_delta, is_default, sort_order) VALUES
  (8,  'Thường',     'thuong', 0,    TRUE,  1), (8,  'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (9,  'Thường',     'thuong', 0,    TRUE,  1), (9,  'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (10, 'Thường',     'thuong', 0,    TRUE,  1), (10, 'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (11, 'Thường',     'thuong', 0,    TRUE,  1), (11, 'Nhiều nhân', 'nhieu', 1000, FALSE, 2),
  (12, 'Thường',     'thuong', 0,    TRUE,  1), (12, 'Nhiều nhân', 'nhieu', 4000, FALSE, 2),
  (13, 'Thường',     'thuong', 0,    TRUE,  1), (13, 'Nhiều nhân', 'nhieu', 4000, FALSE, 2),
  (14, 'Thường',     'thuong', 0,    TRUE,  1), (14, 'Nhiều nhân', 'nhieu', 4000, FALSE, 2);

-- Định tuyến trạm
INSERT INTO product_stations (product_id, station, step_order) VALUES
  (1, 'trang_banh', 1), (1, 'gap_banh', 2),
  (2, 'trang_banh', 1), (2, 'gap_banh', 2),
  (3, 'trang_banh', 1), (3, 'gap_banh', 2),
  (4, 'trang_banh', 1), (4, 'gap_banh', 2),
  (5, 'gap_banh',   1);                       -- giò: chỉ cắt & xếp đĩa

-- Thông tin quán. Số tài khoản ngân hàng điền sau ở Admin › Cài đặt.
INSERT INTO store_settings
  (id, store_name, hotline, address, open_time, close_time,
   default_ship_fee, free_ship_threshold, min_order_amount)
VALUES
  (1, 'Bánh cuốn Bà Thanh Cao Bằng', '0382688666', '14B6 ngõ 332',
   '06:00:00', '11:00:00', 0, 0, 0);   -- ship miễn phí

-- 11 bàn. qr_token phải RANDOM — dùng lệnh create-tables ở mục 3.6 để sinh.
INSERT INTO tables (name, qr_token, seats, sort_order) VALUES
  ('Bàn 1',  REPLACE(UUID(), '-', ''), 4, 1),
  ('Bàn 2',  REPLACE(UUID(), '-', ''), 4, 2),
  ('Bàn 3',  REPLACE(UUID(), '-', ''), 4, 3),
  ('Bàn 4',  REPLACE(UUID(), '-', ''), 4, 4),
  ('Bàn 5',  REPLACE(UUID(), '-', ''), 4, 5),
  ('Bàn 6',  REPLACE(UUID(), '-', ''), 4, 6),
  ('Bàn 7',  REPLACE(UUID(), '-', ''), 4, 7),
  ('Bàn 8',  REPLACE(UUID(), '-', ''), 4, 8),
  ('Bàn 9',  REPLACE(UUID(), '-', ''), 4, 9),
  ('Bàn 10', REPLACE(UUID(), '-', ''), 4, 10),
  ('Bàn 11', REPLACE(UUID(), '-', ''), 4, 11);
```

### 2.6 Bốn quy tắc phải nhớ

1. **Tiền lưu bằng `INT` (VND), tuyệt đối không `FLOAT`.** Với giá 3.000đ–34.000đ thì `INT` thừa sức.
2. **`utf8mb4_unicode_ci`** cho mọi bảng — `utf8` (3 byte) sẽ lỗi tiếng Việt và emoji.
3. **Snapshot tên + giá vào `order_items` / `order_item_options`.** Tăng giá bánh cuốn từ 3k lên 4k mà không snapshot → toàn bộ đơn cũ hiện sai giá, báo cáo doanh thu sai theo.
4. **Migration chỉ thêm mới.** Muốn đổi cột → tạo file `000004_...` mới, không sửa file đã chạy.

---

## Bước 3 — Backend (Go + Gin)

### 3.1 Khởi tạo

```bash
cd be
go mod init banhcuon
go get github.com/gin-gonic/gin github.com/go-sql-driver/mysql \
       github.com/golang-jwt/jwt/v5 golang.org/x/crypto/bcrypt \
       github.com/gin-contrib/cors github.com/joho/godotenv \
       github.com/gorilla/websocket github.com/skip2/go-qrcode
```

### 3.2 Danh sách API

**Public — khách hàng (không cần đăng nhập):**

| Method | Path | Mô tả |
|--------|------|-------|
| GET | `/api/v1/settings` | Tên quán, giờ mở, đang nhận đơn hay không |
| GET | `/api/v1/categories` | Danh mục |
| GET | `/api/v1/products` | Menu đầy đủ kèm option group + option |
| GET | `/api/v1/products/:slug` | Chi tiết 1 món |
| POST | `/api/v1/orders/quote` | **Tính thử giá** trước khi đặt (FE gọi mỗi lần đổi option) |
| POST | `/api/v1/orders` | Đặt đơn ship/pickup |
| GET | `/api/v1/orders/:code?phone=` | Tra cứu đơn |

**QR tại bàn (xác thực bằng `qr_token` trong URL):**

| Method | Path | Mô tả |
|--------|------|-------|
| GET | `/api/v1/t/:token` | Thông tin bàn + phiên đang mở + món đã gọi |
| POST | `/api/v1/t/:token/orders` | Khách gọi món tại bàn → đơn `pending`, chờ quầy duyệt |
| GET | `/api/v1/t/:token/bill` | Xem tạm tính của bàn |

**Nhân viên (JWT, phân quyền theo `role`):**

| Method | Path | Quyền |
|--------|------|-------|
| POST | `/api/v1/staff/login` | tất cả (username+password hoặc PIN) |
| GET | `/api/v1/staff/me` | tất cả |
| GET | `/api/v1/staff/tasks?station=` | trạm tương ứng |
| PATCH | `/api/v1/staff/tasks/:id` | trạm tương ứng — `todo → doing → done` |
| GET | `/api/v1/staff/tables` | quầy, dọn bàn |
| POST | `/api/v1/staff/sessions` | quầy — mở phiên bàn |
| POST | `/api/v1/staff/sessions/:id/orders` | quầy — **đặt hộ khách** |
| PATCH | `/api/v1/staff/orders/:id/confirm` | quầy — duyệt đơn QR, đẩy xuống bếp |
| PATCH | `/api/v1/staff/orders/:id/cancel` | quầy |
| POST | `/api/v1/staff/sessions/:id/checkout` | quầy — thu tiền, đóng phiên |
| PATCH | `/api/v1/staff/tables/:id/cleaned` | dọn bàn — đặt lại bàn về `free` |
| GET | `/api/v1/staff/stream` | tất cả — SSE/WebSocket đẩy việc mới |

**Chủ quán (`role = owner`):**

| Method | Path |
|--------|------|
| CRUD | `/api/v1/admin/products`, `/categories`, `/options` |
| PATCH | `/api/v1/admin/products/:id/availability` — tắt món hết hàng |
| CRUD | `/api/v1/admin/staff`, `/tables` |
| GET | `/api/v1/admin/tables/:id/qr.png` — tải QR để in |
| PUT | `/api/v1/admin/settings` — **trang điền thông tin quán** |
| GET | `/api/v1/admin/reports/daily?date=` — doanh thu, món bán chạy |

### 3.3 Tính giá — trái tim hệ thống

Toàn bộ logic giá nằm ở **một hàm duy nhất** trong `service/pricing.go`, dùng chung cho cả `quote` và `create order`. Nếu tách làm hai chỗ, giá hiển thị và giá thu tiền sẽ lệch nhau.

```
CalcItemPrice(productID, optionIDs[], quantity) → (unitPrice, breakdown, error)

  1. Nạp product từ DB   → nếu is_available = FALSE, trả lỗi "món đã hết"
  2. Nạp toàn bộ option group của product
  3. Với mỗi group, lọc ra các option được chọn thuộc group đó:
       - Số lượng chọn phải nằm trong [min_select, max_select]
       - Option phải is_available = TRUE
       - Nếu group có depends_on_option_id mà option đó KHÔNG được chọn
         → group này không áp dụng, và nếu khách vẫn gửi option của nó → LỖI
  4. unitPrice = product.base_price + Σ option.price_delta
  5. lineTotal = unitPrice × quantity
```

**Luật riêng của quán — "Lượng nhân" chỉ áp dụng khi có nhân:**

Cột `depends_on_option_id` chỉ trỏ được tới **một** option, nhưng "Lượng nhân" phải hiện với **cả** `Thịt` lẫn `Thịt + mộc nhĩ`. Xử lý bằng luật ở tầng service:

```go
// Nhóm 'luong_nhan' chỉ áp dụng khi option nhóm 'nhan' KHÁC 'chay'.
func isGroupApplicable(g OptionGroup, selected map[string]string) bool {
    if g.Code == "luong_nhan" {
        return selected["nhan"] != "chay"
    }
    return g.DependsOnOptionID == nil || selectedIDs.Has(*g.DependsOnOptionID)
}
```

Chọn `Chay` + `Nhiều nhân` phải bị **từ chối**, không phải âm thầm bỏ qua — nếu bỏ qua thì bếp sẽ nhận phiếu mâu thuẫn.

**Bảng test bắt buộc viết** cho `pricing_test.go`:

| Món | Nhân | Lượng | Giá kỳ vọng |
|-----|------|-------|-------------|
| Bánh cuốn | Chay | — | 3.000 |
| Bánh cuốn | Thịt | Thường | 4.000 |
| Bánh cuốn | Thịt | Nhiều | 5.000 |
| Bánh cuốn | Thịt+mộc nhĩ | Nhiều | 5.000 |
| Trứng chín | Chay | — | 8.000 |
| Trứng tái | Thịt+mộc nhĩ | Thường | 9.000 |
| Trứng vàng | Thịt | Nhiều | 10.000 |
| Giò | — | — | 9.000 |
| Đầy đủ chín | Thịt | Thường | 30.000 |
| Đầy đủ tái | Thịt+mộc nhĩ | Nhiều | 34.000 |
| Bánh cuốn | Chay | Nhiều | **LỖI** |

### 3.4 Luồng đặt món — `service/order.go`

```
1. Kiểm tra quán có nhận đơn không:
     store_settings.is_accepting_orders == TRUE
     AND NOW() nằm trong [open_time, close_time]  (giờ Asia/Ho_Chi_Minh)
   → sai thì trả 503 kèm giờ mở cửa
2. Xác định kênh:
     - qr_table : tra bàn theo qr_token → lấy/mở table_session
     - staff_pos: kiểm tra JWT có role 'quay' hoặc 'owner' → session_id từ body
     - web      : validate tên + SĐT (^0[35789]\d{8}$) + địa chỉ (nếu delivery)
                  hoặc pickup_at nằm trong 06:00–11:00
3. MỞ TRANSACTION
4. Với mỗi item → gọi CalcItemPrice() (KHÔNG tin giá do FE gửi)
5. subtotal = Σ line_total
6. shipping_fee = 0 nếu dine_in hoặc pickup;
                  ngược lại default_ship_fee (hiện = 0, quán đang miễn phí ship)
   → vẫn giữ cột này để sau này chủ quán bật phí ship ở Admin mà không phải sửa code
7. total = subtotal + shipping_fee - discount
8. Sinh code đơn: 'BC' + YYMMDD + số thứ tự trong ngày
9. INSERT orders → order_items → order_item_options (kèm SNAPSHOT)
10. Nếu dine_in: cập nhật lại table_sessions.subtotal/total (SELECT ... FOR UPDATE)
11. Sinh order_tasks:
      - Với item thường : theo product_stations của product
      - Với item combo  : NỔ theo product_components rồi mới theo product_stations
                          (khách gọi 1 "Đầy đủ chín" → bếp thấy 3 bánh cuốn,
                           1 trứng chín, 1 giò — chứ không phải 1 dòng mơ hồ)
      - Task 'canh' : 1 task cấp đơn cho mọi đơn dine_in
    Đơn kênh 'qr_table' → tasks tạo ở trạng thái CHỜ, chỉ hiện ở bếp
    sau khi quầy bấm confirm.
12. COMMIT
13. Ngoài transaction: đẩy sự kiện realtime xuống màn hình trạm
    + gửi Telegram (chỉ với đơn web). Lỗi ở đây chỉ log, KHÔNG làm hỏng đơn.
```

### 3.5 Nổ combo thành việc cho bếp

Đây là điểm dễ làm sai nhất. Khách gọi **2 suất "Đầy đủ trứng tái", thịt + mộc nhĩ, nhiều nhân**:

```
order_items:  [Đầy đủ trứng tái ×2 — Thịt+mộc nhĩ, Nhiều nhân — 34.000 × 2 = 68.000]

order_tasks sinh ra:
  trang_banh  │ Bánh cuốn ×6  — thịt+mộc nhĩ, nhiều nhân
  trang_banh  │ Trứng tái ×2  — thịt+mộc nhĩ, nhiều nhân
  gap_banh    │ Bánh cuốn ×6  — thịt+mộc nhĩ, nhiều nhân
  gap_banh    │ Trứng tái ×2
  gap_banh    │ Giò ×2
  canh        │ Nước chấm — bàn 5, 2 suất
```

Số lượng = `combo_quantity × component_quantity`. Thành phần có `inherits_options = FALSE` (giò) **không** kèm mô tả nhân.

### 3.6 Sinh QR cho bàn

```go
// GET /api/v1/admin/tables/:id/qr.png
url := fmt.Sprintf("%s/t/%s", cfg.PublicSiteURL, table.QRToken)
png, _ := qrcode.Encode(url, qrcode.Medium, 512)
c.Data(200, "image/png", png)
```

Quy tắc:
- `qr_token` phải **random 32 ký tự**, không phải số bàn. Nếu dùng `/t/5` thì ai cũng đoán được URL của mọi bàn.
- In QR ra giấy, ép plastic, dán/để trên bàn.
- Có lệnh CLI đổi token khi QR bị chụp lại phát tán: `./server rotate-qr --table 5`.

### 3.7 Realtime cho màn hình trạm

Dùng **SSE** (`text/event-stream`), không cần WebSocket — luồng dữ liệu chỉ đi một chiều từ server xuống trạm.

```
GET /api/v1/staff/stream?station=trang_banh
  → event: task.created  { id, label, quantity, order_code, table_name }
  → event: task.updated  { id, status }
  → event: task.cancelled{ id }
```

Frontend dùng `@microsoft/fetch-event-source` (đã có sẵn trong project trước của bạn) để gửi kèm header `Authorization`.

**Dự phòng:** màn hình trạm vẫn phải `refetch` mỗi 20 giây. Wifi quán ăn hay rớt, và một cái tablet đứng hình nghĩa là khách ngồi chờ món không bao giờ tới.

### 3.8 Middleware bắt buộc

- **CORS** — chỉ cho đúng domain FE, không dùng `*` ở production.
- **Auth JWT** — cho `/staff/*` và `/admin/*`, kiểm tra cả `role`.
- **Rate limit** — `POST /t/:token/orders` giới hạn theo token bàn (vd 5 đơn / 5 phút / bàn) để chống spam.
- **Recovery + Logger** JSON kèm `request_id`.

---

## Bước 4 — Frontend (Next.js)

### 4.1 Khởi tạo

Dùng `@latest`, đừng ghim số ở đây — `package.json` do lệnh này đẻ ra mới là nhà của version
(§2 "one fact one home"). Tính tới **2026-08-11**, `@latest` cho ra Next 16.3 · React 19.2 ·
Tailwind 4.3 · TypeScript 7.0 — mốc mà mục 4 này được viết dựa trên. Chạy Node **24 LTS**
(dòng Current 26 chưa LTS tới 10/2026, đừng đưa lên máy thật).

```bash
cd fe
npx create-next-app@latest . --typescript --tailwind --app --src-dir --eslint
npm i zustand @tanstack/react-query axios zod react-hook-form @hookform/resolvers \
      sonner lucide-react @microsoft/fetch-event-source
```

### 4.2 Cấu trúc route

```
src/app/
├── (shop)/                       # Web khách — ship & pickup
│   ├── page.tsx                  # Trang chủ
│   ├── menu/page.tsx
│   ├── menu/[slug]/page.tsx      # Chọn nhân + lượng nhân
│   ├── cart/page.tsx
│   ├── checkout/page.tsx
│   └── orders/[code]/page.tsx
│
├── t/[token]/                    # QR tại bàn — KHÔNG cần đăng nhập
│   ├── page.tsx                  # Menu + món đã gọi của bàn
│   └── bill/page.tsx             # Tạm tính + QR chuyển khoản
│
├── staff/                        # Nhân viên
│   ├── login/page.tsx            # Đăng nhập PIN 4 số
│   ├── pos/page.tsx              # QUẦY: sơ đồ bàn → mở phiên → đặt hộ → thu tiền
│   ├── station/[code]/page.tsx   # TRÁNG / GẤP / CANH: hàng đợi việc
│   └── cleaning/page.tsx         # DỌN BÀN: danh sách bàn cần dọn
│
└── admin/                        # Chủ quán
    ├── orders/page.tsx
    ├── products/page.tsx
    ├── tables/page.tsx           # Quản lý bàn + tải QR để in
    ├── staff/page.tsx
    ├── reports/page.tsx
    └── settings/page.tsx         # ← trang điền thông tin quán (mục 4 của scope)
```

### 4.3 Nguyên tắc giao diện — theo từng loại người dùng

**Web khách & QR tại bàn** — khách chỉ dùng vài phút, phải hiểu ngay:

- Mobile-first, thiết kế ở khung 375px trước.
- Món có nhân: hiện **2 hàng nút bấm to** (Nhân / Lượng nhân), giá cập nhật ngay khi bấm. Không dùng dropdown.
- Khi chọn **Chay**, hàng "Lượng nhân" phải **biến mất**, không phải bị làm mờ.
- Giá luôn hiện ở nút: `Thêm vào giỏ · 5.000đ`.
- Combo: hiện rõ "3 bánh cuốn + 1 trứng tái + 1 giò" ngay dưới tên.
- Định dạng tiền `Intl.NumberFormat('vi-VN')` → `34.000đ`.
- Món hết hàng: làm mờ + badge "Hết", không bấm được.

**Màn hình trạm (tráng / gấp / canh)** — nhân viên tay ướt, quán ồn, đang vội:

- **Chữ rất to.** Tên món ≥ 24px, số lượng ≥ 40px.
- **Một task = một thẻ lớn**, chỉ 1 nút: `Xong`. Không menu, không dropdown.
- Sắp xếp theo thời gian đặt, cũ nhất lên đầu.
- **Màu theo thời gian chờ:** trắng (<3 phút) → vàng (3–7) → đỏ (>7). Đây là thứ giúp không bỏ sót bàn.
- Số bàn hiển thị **to nhất trên thẻ** — nhân viên tìm bằng số bàn, không phải bằng mã đơn.
- Không có xác nhận "Bạn chắc chứ?" — bấm nhầm thì bấm `Hoàn tác` trong 10 giây.

**POS đứng quầy** — dùng nhiều nhất, phải nhanh nhất:

- Màn hình chính là **sơ đồ bàn**: ô xanh = trống, cam = có khách, đỏ = cần dọn, kèm tổng tiền tạm tính.
- Bấm một bàn → mở phiên hoặc xem phiếu.
- Đặt hộ: lưới nút món, bấm món → popup chọn nhân → `+`/`−` số lượng. **Mục tiêu: gọi xong 1 suất trong 3 lần chạm.**
- Đơn QR chờ duyệt hiện **banner đỏ trên cùng** kèm chuông — đây là thứ không được bỏ sót.
- Thu tiền: hiện tổng, chọn `Tiền mặt` / `Chuyển khoản` (hiện QR VietQR), bấm xong → đóng phiên, bàn chuyển sang `cần dọn`.

### 4.4 Giỏ hàng (Zustand + localStorage)

```ts
// src/store/cart.ts
import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export type CartItem = {
  key: string           // hash(productId + optionIds đã sort)
  productId: number
  name: string
  optionIds: number[]
  optionLabels: string[]   // ['Thịt + mộc nhĩ', 'Nhiều nhân']
  unitPrice: number        // CHỈ để hiển thị — server luôn tính lại
  quantity: number
  note?: string
}

type CartState = {
  items: CartItem[]
  add: (item: CartItem) => void
  setQuantity: (key: string, qty: number) => void
  clear: () => void
}

export const makeKey = (productId: number, optionIds: number[]) =>
  `${productId}:${[...optionIds].sort((a, b) => a - b).join(',')}`

export const useCart = create<CartState>()(
  persist(
    (set) => ({
      items: [],
      add: (item) => set((s) => {
        const found = s.items.find((i) => i.key === item.key)
        return found
          ? { items: s.items.map((i) =>
              i.key === item.key ? { ...i, quantity: i.quantity + item.quantity } : i) }
          : { items: [...s.items, item] }
      }),
      setQuantity: (key, qty) => set((s) => ({
        items: qty <= 0 ? s.items.filter((i) => i.key !== key)
                        : s.items.map((i) => (i.key === key ? { ...i, quantity: qty } : i)),
      })),
      clear: () => set({ items: [] }),
    }),
    { name: 'banhcuon-cart' },
  ),
)
```

> **`makeKey` phải sort `optionIds`.** Bánh cuốn "Thịt, Nhiều" và "Nhiều, Thịt" là **cùng một món** — không sort thì giỏ hàng sẽ có 2 dòng trùng nhau.

### 4.5 SEO

Chỉ áp dụng cho nhóm `(shop)`; `t/`, `staff/`, `admin/` phải đặt `robots: { index: false }`.

- Title: `Bánh Cuốn [Tên quán] — Bánh cuốn nóng 6h–11h sáng tại [Quận]`
- JSON-LD `Restaurant` + `openingHours: "Mo-Su 06:00-11:00"` + `Menu`
- `sitemap.ts`, `robots.ts`
- **Google Business Profile** — với quán ăn sáng, thứ này mang lại nhiều khách hơn cả website.

---

## Bước 5 — Ghép BE + FE

### 5.1 API client

```ts
// src/lib/api.ts
import axios from 'axios'

export const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL,
  timeout: 15000,
})

api.interceptors.request.use((cfg) => {
  if (typeof window !== 'undefined') {
    const token = localStorage.getItem('staff_token')
    if (token) cfg.headers.Authorization = `Bearer ${token}`
  }
  return cfg
})
```

### 5.2 docker-compose dev

`deploy/docker-compose.yml`:

```yaml
services:
  mysql:
    image: mysql:8.4
    environment:
      MYSQL_ROOT_PASSWORD: ${MYSQL_ROOT_PASSWORD}
      MYSQL_DATABASE: ${MYSQL_DATABASE}
      MYSQL_USER: ${MYSQL_USER}
      MYSQL_PASSWORD: ${MYSQL_PASSWORD}
      TZ: Asia/Ho_Chi_Minh
    command: >
      --character-set-server=utf8mb4
      --collation-server=utf8mb4_unicode_ci
      --default-time-zone=+07:00
    ports: ["3306:3306"]
    volumes: [mysql_data:/var/lib/mysql]
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 5s
      retries: 10

  be:
    build: ../be
    environment:
      DB_DSN: ${DB_DSN}
      JWT_SECRET: ${JWT_SECRET}
      QR_SECRET: ${QR_SECRET}
      TELEGRAM_BOT_TOKEN: ${TELEGRAM_BOT_TOKEN}
      TELEGRAM_CHAT_ID: ${TELEGRAM_CHAT_ID}
      TZ: Asia/Ho_Chi_Minh
    ports: ["8080:8080"]
    volumes: [uploads_data:/app/uploads]
    depends_on:
      mysql: { condition: service_healthy }

  fe:
    build: ../fe
    environment:
      NEXT_PUBLIC_API_URL: ${NEXT_PUBLIC_API_URL}
    ports: ["3000:3000"]
    depends_on: [be]

volumes:
  mysql_data:
  uploads_data:
```

```bash
cd deploy && docker compose up --build
```

### 5.3 Checklist nghiệm thu

**Giá tiền**
- [ ] 11 dòng trong bảng test ở mục 3.3 đều đúng
- [ ] Chọn Chay + Nhiều nhân → bị từ chối, có thông báo rõ ràng
- [ ] Sửa giá bánh cuốn ở admin → đơn cũ vẫn hiện giá cũ

**Ăn tại bàn**
- [ ] Quét QR bàn 5 → thấy đúng "Bàn 5", đặt được món
- [ ] Đơn QR hiện ở POS chờ duyệt, **chưa** hiện ở màn hình bếp
- [ ] Quầy bấm duyệt → task hiện ngay ở trạm tráng bánh và gấp bánh
- [ ] Gọi 1 combo "Đầy đủ tái" → bếp thấy 3 bánh cuốn + 1 trứng tái + 1 giò
- [ ] Gọi thêm lần 2 → cùng phiên bàn, hoá đơn cộng dồn đúng
- [ ] Hai máy cùng mở phiên cho bàn 5 → chỉ 1 phiên được tạo
- [ ] Thu tiền → phiên đóng, bàn chuyển `cần dọn`
- [ ] Trạm dọn bàn bấm xong → bàn về `trống`, quét QR lại tạo phiên mới

**Ship / pickup**
- [ ] Đặt đơn ship → Telegram báo trong 5 giây
- [ ] Chọn giờ lấy 14:00 → bị từ chối (ngoài 6h–11h)

**Giờ mở cửa**
- [ ] Vào web lúc 12h → hiện "Quán mở 6h–11h sáng", không đặt được
- [ ] Bấm "Tạm dừng nhận đơn" lúc 8h → cả web lẫn QR bàn đều khoá

**Thiết bị thật**
- [ ] Thử toàn bộ trên điện thoại thật, không chỉ DevTools
- [ ] Màn hình trạm đọc được từ cách 1 mét
- [ ] Rút wifi tablet 30 giây rồi cắm lại → task vẫn đồng bộ đúng

---

## Bước 6 — Deploy

### 6.1 Chọn hạ tầng

| Phương án | Chi phí/tháng | Phù hợp khi |
|-----------|---------------|-------------|
| **VPS 2GB RAM** (Vultr, DigitalOcean, Vietnix, VNG Cloud) | ~120–250k | **Khuyến nghị** — 1 máy chạy hết |
| Vercel (FE) + Railway (BE+DB) | 0–500k | Không muốn đụng Linux |
| Shared hosting | rẻ | ❌ Không chạy được Docker/Go |

> **Chọn VPS đặt tại Việt Nam hoặc Singapore.** Nhân viên bấm "Xong" trên tablet mà chờ 800ms mỗi lần thì cả ca sẽ rất khó chịu.

### 6.2 Domain

1. Mua domain (~250k/năm).
2. Bản ghi `A` cho `@` và `www` → IP VPS.
3. Kiểm tra: `dig tendomain.com +short`

### 6.3 Cài VPS

```bash
ssh root@<IP_VPS>
adduser deploy && usermod -aG sudo deploy
curl -fsSL https://get.docker.com | sh
usermod -aG docker deploy
timedatectl set-timezone Asia/Ho_Chi_Minh
ufw allow 22 && ufw allow 80 && ufw allow 443 && ufw enable
```

> **Không mở port 3306 và 8080 ra internet.** Chúng chỉ cần nói chuyện trong mạng nội bộ Docker.

### 6.4 Caddy — reverse proxy + HTTPS tự động

`deploy/Caddyfile`:

```
tendomain.com, www.tendomain.com {
    encode gzip zstd

    # SSE cần tắt buffer, nếu không màn hình trạm sẽ không nhận được sự kiện
    handle /api/v1/staff/stream {
        reverse_proxy be:8080 {
            flush_interval -1
        }
    }

    handle /api/* {
        reverse_proxy be:8080
    }

    handle /uploads/* {
        reverse_proxy be:8080
    }

    handle {
        reverse_proxy fe:3000
    }

    header {
        Strict-Transport-Security "max-age=31536000;"
        X-Content-Type-Options "nosniff"
        Referrer-Policy "strict-origin-when-cross-origin"
    }
}
```

> `flush_interval -1` là bắt buộc. Thiếu dòng này, Caddy sẽ gom đệm dữ liệu SSE và màn hình bếp sẽ **không hiện món mới** cho tới khi có đủ dữ liệu — lỗi rất khó tìm.

Caddy tự xin và gia hạn chứng chỉ Let's Encrypt, không cần cấu hình thêm.

### 6.5 `docker-compose.prod.yml`

```yaml
services:
  mysql:
    ports: []                 # không expose ra host
    restart: unless-stopped

  be:
    ports: []
    restart: unless-stopped
    environment:
      APP_ENV: production

  fe:
    ports: []
    restart: unless-stopped

  caddy:
    image: caddy:2.11-alpine
    ports: ["80:80", "443:443"]
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - caddy_data:/data
      - caddy_config:/config
    restart: unless-stopped
    depends_on: [be, fe]

volumes:
  caddy_data:
  caddy_config:
```

### 6.6 Deploy lần đầu

```bash
git clone <repo-url> banh_cuon_web && cd banh_cuon_web/deploy
cp ../.env.example ../.env
nano ../.env          # ĐỔI HẾT mật khẩu sang chuỗi random mạnh

docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build

docker compose exec be ./migrate up
docker compose exec be ./server seed-menu
docker compose exec be ./server create-staff --username chu --role owner
docker compose exec be ./server create-tables --count 11   # sinh 11 bàn + QR random
```

In QR: vào `https://tendomain.com/admin/tables`, tải PNG từng bàn, in và ép plastic.

### 6.7 Backup

`deploy/backup.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail
DIR=/home/deploy/backups
mkdir -p "$DIR"
STAMP=$(date +%F_%H%M)
docker compose -f /home/deploy/banh_cuon_web/deploy/docker-compose.yml \
  exec -T mysql mysqldump -u root -p"$MYSQL_ROOT_PASSWORD" \
  --single-transaction banhcuon | gzip > "$DIR/db_$STAMP.sql.gz"
find "$DIR" -name 'db_*.sql.gz' -mtime +14 -delete
```

```bash
chmod +x deploy/backup.sh
crontab -e
# 12h trưa, ngay sau khi đóng cửa
0 12 * * * /home/deploy/banh_cuon_web/deploy/backup.sh >> /home/deploy/backup.log 2>&1
```

**Mỗi tháng tải một bản về máy cá nhân.** Backup nằm cùng VPS với dữ liệu gốc thì không phải backup.

### 6.8 Deploy lần sau

```bash
cd ~/banh_cuon_web && git pull
cd deploy && docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

> **Không deploy trong khoảng 6h–11h.** Quán chỉ bán 5 tiếng mỗi ngày; một lần deploy hỏng giữa giờ cao điểm là mất trắng cả buổi. Deploy sau 12h trưa.

---

## Bước 7 — Vận hành & mở rộng

### Ngay sau khi live

1. **Chạy song song 1 tuần** — vẫn ghi sổ giấy như cũ, đối chiếu với hệ thống cuối mỗi buổi. Chỉ bỏ sổ khi 3 ngày liên tiếp khớp số.
2. **Đào tạo trước khi mở cửa** — cho nhân viên bấm thử 30 phút trên dữ liệu giả. Trạm tráng/gấp chỉ cần học đúng một nút `Xong`.
3. **Phương án dự phòng khi mất mạng** — in sẵn phiếu giấy, để trong ngăn quầy. Mất điện/mất mạng vẫn phải bán được.
4. **Telegram bot** cho đơn ship — tạo qua [@BotFather](https://t.me/BotFather).
5. **UptimeRobot** — ping mỗi 5 phút, báo khi web sập.
6. **Google Business Profile** — quan trọng hơn cả website với quán ăn sáng.

### Roadmap v2 (theo thứ tự ưu tiên)

| # | Tính năng | Vì sao |
|---|-----------|--------|
| 1 | Báo cáo cuối buổi: doanh thu, số suất, món bán chạy | Biết nên chuẩn bị bao nhiêu nguyên liệu hôm sau |
| 2 | Đặt lại đơn cũ theo SĐT | Khách quen chiếm phần lớn doanh thu quán ăn sáng |
| 3 | Đếm nguyên liệu tồn (bột, thịt, trứng, giò) | Hết trứng lúc 8h mà web vẫn nhận đơn là mất khách |
| 4 | VietQR động (tự sinh số tiền + nội dung) | Bớt việc đối soát thủ công |
| 5 | Mã giảm giá | Công cụ marketing rẻ nhất |
| 6 | Đặt trước theo khung giờ | Giãn tải giờ cao điểm 7h–8h |
| 7 | Chấm công theo ca cho nhân viên | Đã có bảng `staff` rồi, mở rộng dễ |

---

## Lộ trình 8 tuần

| Tuần | Việc | Kết quả kiểm chứng được |
|------|------|-------------------------|
| 1 | Chốt giá combo, chụp ảnh món, thiết kế DB | Migration + seed chạy, `SELECT` ra đủ 8 món |
| 2 | BE: `pricing.go` + API menu | 11 test giá pass |
| 3 | BE: đặt món, phiên bàn, nổ combo thành task | Đặt đơn bằng `curl`, task sinh đúng |
| 4 | BE: auth nhân viên, POS, thu tiền, SSE | Chạy hết luồng bàn bằng `curl` |
| 5 | FE: web khách (menu, giỏ, checkout) + QR bàn | Đặt đơn thật từ điện thoại |
| 6 | FE: POS quầy + màn hình trạm + dọn bàn | Diễn thử một bữa ăn hoàn chỉnh trong quán |
| 7 | FE: admin (thông tin quán, món, bàn, báo cáo) | Chủ quán tự sửa được giá và thông tin |
| 8 | Docker, VPS, domain, HTTPS, in QR, backup, đào tạo | Chạy thật, có sổ giấy đối chiếu |

> **Mẹo:** cuối mỗi tuần phải có thứ *bấm được*, không phải chỉ có code. Nếu tuần 3 chưa `curl` được thì đừng sang tuần 4.

---

## Phụ lục — Những lỗi hay gặp

| Lỗi | Hậu quả | Cách tránh |
|-----|---------|-----------|
| Tin giá do frontend gửi | Khách sửa giá thành 0đ | Backend luôn tính từ DB qua `CalcItemPrice` |
| Không snapshot giá vào `order_items` | Tăng giá → đơn cũ và báo cáo doanh thu sai | Copy tên + giá vào `order_items` |
| Tính tiền theo `order` thay vì `table_session` | Khách gọi 3 lần → nhân viên cộng tay → sai | Hoá đơn tính trên phiên bàn |
| Không chặn 2 phiên mở trên 1 bàn | Hoá đơn bị tách đôi, thu thiếu tiền | Cột sinh `open_key` + `UNIQUE` |
| `open_key` chỉ tính `status = 'open'` | Bàn đang `billing` mở được phiên thứ 2 → thu thiếu | `IN ('open','billing')` — xem mục 2.3 |
| Đơn QR vào thẳng bếp | Người lạ quét QR đặt 50 suất, bếp làm thật | Bắt buộc quầy duyệt trước |
| `qr_token` là số bàn (`/t/5`) | Đoán được URL mọi bàn | Token random 32 ký tự |
| Combo không nổ thành thành phần | Bếp không biết phải làm gì | Nổ theo `product_components` |
| Thiếu `flush_interval -1` ở Caddy | Màn hình bếp không nhận món mới | Cấu hình riêng route SSE |
| Màn hình trạm chỉ dựa vào SSE | Wifi rớt → tablet đứng hình → khách chờ mãi | Thêm `refetch` mỗi 20 giây |
| Múi giờ không phải `Asia/Ho_Chi_Minh` | Logic 6h–11h lệch 7 tiếng | Set TZ ở MySQL + Go + Docker + VPS |
| Tiền lưu bằng `FLOAT` | Lệch vài đồng, cộng dồn sai | `INT`, đơn vị VND |
| `utf8` thay vì `utf8mb4` | Lỗi hiển thị tiếng Việt | `utf8mb4_unicode_ci` |
| Mở port MySQL ra internet | Bị dò mật khẩu, mất dữ liệu | `ufw` chỉ mở 22/80/443 |
| Không có backup | Mất toàn bộ đơn hàng | Cron `mysqldump` + tải về máy hàng tháng |
| Commit `.env` | Lộ mật khẩu DB, JWT secret | `.gitignore` từ commit đầu |
| Deploy lúc 8h sáng | Hỏng giữa giờ cao điểm, mất cả buổi | Chỉ deploy sau 12h trưa |
| Bỏ sổ giấy ngay ngày đầu | Hệ thống lỗi là không biết đã bán gì | Chạy song song 1 tuần |
