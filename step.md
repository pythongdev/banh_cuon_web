# Hướng dẫn xây dựng hệ thống bán bánh cuốn (DB → BE → FE → Deploy)

> **Stack:** MySQL 8.4 LTS + Go 1.26 (Gin + sqlc) + Next.js 16 (App Router, TypeScript, Tailwind 4)
> + Docker Compose + Caddy 2.11.
> Con số ở trên chỉ để đọc cho nhanh — **version chốt nằm ở [code/be/go.mod](code/be/go.mod) và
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
├── code/be/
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

**Đã dời sang [design/data_base/01-thiet-ke.md](design/data_base/01-thiet-ke.md)** (2026-08-12).
Mục 2.1–2.6 giữ nguyên đánh số ở đó: sơ đồ quan hệ · 3 migration · seed · 4 quy tắc phải nhớ.
Ba sự thật DB còn lại cũng ở cùng thư mục — [luật](design/data_base/02-luat.md) ·
[hiện trạng](design/data_base/03-hien-trang.md) · [yêu cầu khi làm việc](design/data_base/04-yeu-cau.md).

---

## Bước 3 — Backend (Go + Gin)

**Đã dời sang [design/backend/01-thiet-ke.md](design/backend/01-thiet-ke.md)** (2026-08-12).
Mục 3.1–3.8 giữ nguyên đánh số ở đó: khởi tạo · danh sách API · tính giá · luồng đặt món ·
nổ combo · sinh QR bàn · SSE trạm · middleware. Luật BE cũng đã về cùng thư mục —
[design/backend/02-luat.md](design/backend/02-luat.md); hiện trạng vẫn ở [status/02-backend.md](status/02-backend.md).

---

## Bước 4 — Frontend (Next.js)

**Đã dời sang [design/frontend/01-thiet-ke.md](design/frontend/01-thiet-ke.md)** (2026-08-12).
Mục 4.1–4.5 giữ nguyên đánh số ở đó: khởi tạo · cấu trúc route · nguyên tắc giao diện theo từng
loại người dùng · giỏ hàng Zustand · SEO. Luật FE cũng đã về cùng thư mục —
[design/frontend/02-luat.md](design/frontend/02-luat.md); hiện trạng ở [design/frontend/03-hien-trang.md](design/frontend/03-hien-trang.md).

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
    build: ../code/be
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
