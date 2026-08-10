# Trạng thái — DevOps

> Cập nhật 2026-08-10 · Nguồn: [deploy/](../deploy/), [be/Dockerfile](../be/Dockerfile), [.env.example](../.env.example)

**Tóm tắt: ~30%.** Môi trường dev bằng Docker chạy được ngay. Mọi thứ liên quan tới
*chất lượng tự động* và *production* đều chưa có.

## Đã có

### `docker-compose.yml` dev — [deploy/docker-compose.yml](../deploy/docker-compose.yml)

4 service, có thứ tự khởi động đúng:

| Service | Vai trò | Điểm đáng chú ý |
|---|---|---|
| `mysql` | MySQL 8.0 | `utf8mb4_unicode_ci`, `--default-time-zone=+07:00`, healthcheck `mysqladmin ping` 5s×20 |
| `migrate` | migrate/migrate v4.17.1 | chạy rồi thoát, `restart: on-failure` phòng MySQL chưa sẵn sàng |
| `seed` | nạp thực đơn | để trong `profiles: ["tools"]` → **không tự chạy**, phải gọi tay. Đúng: seed không nên chạy lại mỗi lần up |
| `be` | build từ `../be` | `depends_on` cả `service_healthy` (mysql) lẫn `service_completed_successfully` (migrate) |

Volume `mysql_data` và `uploads_data` tách riêng — `down` không mất dữ liệu, `down -v` mới xoá.

### Dockerfile backend — [be/Dockerfile](../be/Dockerfile)

Multi-stage, và làm đúng gần hết các điểm quan trọng:
- build `golang:1.25-alpine` → runtime `alpine:3.20`, chỉ copy binary.
- `CGO_ENABLED=0 -trimpath -ldflags="-s -w"` → binary tĩnh, nhỏ.
- **Chạy bằng user không phải root** (`adduser -D -u 10001 app`).
- `tzdata` cài ở cả hai stage + `ENV TZ=Asia/Ho_Chi_Minh`.
- `go mod download` tách lớp trước `COPY . .` → cache dependency đúng cách.

### Cấu hình & bí mật

- [.env.example](../.env.example) đầy đủ, có comment tiếng Việt, `.env` đã nằm trong `.gitignore`.
- Cổng host tách khỏi cổng container (`MYSQL_HOST_PORT`/`BE_HOST_PORT`/`FE_HOST_PORT`)
  → chạy song song với project khác được.
- [config.go](../be/internal/config/config.go) **fail fast ở production**: thiếu `DB_DSN`,
  `JWT_SECRET` < 32 ký tự, hoặc `CORS_ORIGINS = "*"` → server không khởi động.

### Healthcheck
`/healthz` ping DB thật (không chỉ trả 200 vô điều kiện), trả `503 db_down` khi MySQL chết.
Docker healthcheck gọi nó mỗi 10s.

## Chưa có

| Việc | Yêu cầu ở | Hệ quả khi thiếu |
|---|---|---|
| **`git init`** — repo **chưa phải git repo** | — | ⚠️ **Rủi ro cao nhất hiện tại.** Không có lịch sử, không revert được, không CI được, `.gitignore` đang vô tác dụng |
| **`Makefile`** | [quality/04-devops.md §1](../quality/04-devops.md) | `make check` là *cổng chất lượng duy nhất* theo tài liệu — mà nó không tồn tại |
| **`.golangci.yml`** | [quality/02-backend.md](../quality/02-backend.md) | Chưa lint lần nào (code hiện đã có `//nolint:errcheck` viết sẵn, chờ linter) |
| **CI GitHub Actions** | [quality/04-devops.md §3](../quality/04-devops.md) | Không có gì chặn code hỏng vào nhánh chính |
| **Pre-commit hook** | [quality/04-devops.md §2](../quality/04-devops.md) | — |
| **Test migration `up → down → up → seed`** | [quality/04-devops.md](../quality/04-devops.md) | File `.down.sql` đã viết nhưng **chưa từng chạy thử** — rollback migration là thao tác lúc 7h sáng đang cháy |
| **Log có cấu trúc + `request_id`** | [quality/04-devops.md §4](../quality/04-devops.md) | Logger hiện là plaintext ([main.go:120](../be/cmd/server/main.go#L120)); không truy được một request qua nhiều dòng log |
| **Xoay vòng log** | [quality/04-devops.md §4b](../quality/04-devops.md) | Log ăn hết ổ VPS |
| **Caddyfile** | [step.md §6.4](../step.md) | Chưa có HTTPS, chưa có reverse proxy |
| **`docker-compose.prod.yml`** | [step.md §6.5](../step.md) | Chưa deploy được |
| **Service `fe` trong compose** | — | `FE_HOST_PORT` khai báo rồi nhưng không có service dùng |
| **Script backup + diễn tập restore** | [step.md §6.7](../step.md), [quality/01-database.md](../quality/01-database.md) | Backup chưa restore thử = chưa có backup |
| **Tag image theo git SHA + rollback 30s** | [quality/04-devops.md §6](../quality/04-devops.md) | Đang build tại chỗ, không rollback được |
| **Báo động ra điện thoại** | [quality/04-devops.md §5c](../quality/04-devops.md) | `TELEGRAM_*` đã có trong env, chưa có code |

## Lỗi lệch cần sửa

**Cổng fallback không khớp tài liệu.**
[docker-compose.yml:16](../deploy/docker-compose.yml#L16) dùng `${MYSQL_HOST_PORT:-3308}` và
[dòng 63](../deploy/docker-compose.yml#L63) dùng `${BE_HOST_PORT:-8081}`, trong khi
[.env](../.env)/[.env.example](../.env.example) đặt `3306`/`8080` và [README](../README.md)
hướng dẫn theo `3306`/`8080`.
→ Chạy đúng `--env-file ../.env` thì không sao. Quên cờ đó thì service lên ở cổng khác và
mọi lệnh `curl` trong README đều fail — mất thời gian debug vô ích.
**Cách sửa:** đổi fallback thành `3306`/`8080` cho khớp, hoặc bỏ hẳn fallback để thiếu env là báo lỗi ngay.

## Thứ tự nên làm

1. **`git init` + commit đầu tiên.** 30 giây, gỡ rủi ro lớn nhất.
2. **`Makefile`** với `make check` = `go build ./... && go vet ./... && go test ./...`.
   Có ngay hôm nay, thêm lint/E2E vào sau.
3. **`.golangci.yml`** + chạy lần đầu, sửa hết cảnh báo lúc code còn ít (1.146 dòng).
4. **CI GitHub Actions** gọi đúng `make check` — một chỗ định nghĩa, hai nơi dùng.
5. Sửa cổng fallback trong compose.
6. Phần production (Caddy, compose prod, backup, rollback) — **để sau**, khi đã có frontend
   để deploy. Làm sớm chỉ tạo cấu hình chờ mốc meo.
