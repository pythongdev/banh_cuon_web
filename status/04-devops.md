# Trạng thái — DevOps

> Cập nhật 2026-08-19 · Nguồn: [deploy/](../deploy/), [code/be/Dockerfile](../code/be/Dockerfile), [Makefile](../Makefile), [code/be/.golangci.yml](../code/be/.golangci.yml)

**Tóm tắt: ~45%.** Môi trường dev bằng Docker chạy được ngay, và **cổng chất lượng đã tồn tại
thật** — `make check` chạy build → vet → lint → test. Phần *production* (CI, Caddy, backup,
rollback) vẫn chưa có gì.

Đổi so với ảnh chụp 2026-08-10: đóng [F-22](../finding.md#f-22) (git), [F-23](../finding.md#f-23)
(Makefile), [F-24](../finding.md#f-24) (lint).

## Đã có

### Lịch sử git — [F-22](../finding.md#f-22) ✅

7 commit trên `master`, message có tiền tố lane + mã task + finding đã đóng
(`BE/T-03: code/be/.golangci.yml + sửa hết cảnh báo, gắn lint vào make check`).
Commit gốc `b5a7e21` có message `sdfg` — **không rewrite**, đó là gốc lịch sử.

> ⚠️ **Chưa có remote.** Cả 7 commit nằm trên đúng một ổ cứng ⇒ về mặt chống mất dữ liệu
> vẫn bằng không. Đây là phần còn nợ của F-22, gắn ở `T-06`.

### `make check` — cổng chất lượng duy nhất, [F-23](../finding.md#f-23) ✅

[Makefile](../Makefile) ở gốc repo, 14 target (`make help` liệt kê). Kiểm chứng hôm nay:

```
$ make check
cd code/be && go build ./...
cd code/be && go vet ./...
cd code/be && golangci-lint run      → 0 issues.
cd code/be && go test ./... -race    → ok banhcuon/internal/menu, ok banhcuon/internal/store
```

`check = build → vet → lint → test`. Hai bước còn thiếu sẽ gắn thêm vào đúng target này,
mỗi bước một task: `db-test` (`T-05`, [F-26](../finding.md#f-26)) · `test-fe` (`T-23`, [F-30](../finding.md#f-30)).
**Không viết lại lệnh ở chỗ khác** — CI sau này gọi `make check`, một chỗ định nghĩa.

Target `up`/`down`/`logs`/`ps` đã nhúng sẵn `--env-file .env`, nên ai dùng `make up`
không dính lỗi cổng ở mục [Lỗi lệch cần sửa](#lỗi-lệch-cần-sửa).

### Lint — [F-24](../finding.md#f-24) ✅

[code/be/.golangci.yml](../code/be/.golangci.yml) schema v2 (golangci-lint ≥ 2.0), **10 linter**:
5 bộ `standard` (`errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused`) + `gosec`,
`sqlclosecheck`, `rowserrcheck`, `bodyclose`, `contextcheck`. Toàn bộ code hiện sạch: `0 issues.`

Hai lựa chọn cấu hình đáng giữ:

- `max-same-issues: 0` + `max-issues-per-linter: 0` — bỏ mức cắt mặc định (3/loại, 50/linter).
  Cắt thì *"lint xanh"* thành lời nói dối: lần chạy đầu đã có đúng một chỗ `defer rows.Close()`
  bị giấu vì trùng loại.
- `errcheck` bật `check-type-assertions` + `check-blank` — BE là nơi giữ tiền, một `err`
  bỏ quên trong transaction nghĩa là commit một transaction đã hỏng.

### `docker-compose.yml` dev — [deploy/docker-compose.yml](../deploy/docker-compose.yml)

4 service, có thứ tự khởi động đúng:

| Service | Vai trò | Điểm đáng chú ý |
|---|---|---|
| `mysql` | MySQL 8.4 LTS | `utf8mb4_unicode_ci`, `--default-time-zone=+07:00`, healthcheck `mysqladmin ping` 5s×20 |
| `migrate` | migrate/migrate v4.19.1 | chạy rồi thoát, `restart: on-failure` phòng MySQL chưa sẵn sàng |
| `seed` | nạp thực đơn | để trong `profiles: ["tools"]` → **không tự chạy**, phải gọi tay. Đúng: seed không nên chạy lại mỗi lần up |
| `be` | build từ `../code/be` | `depends_on` cả `service_healthy` (mysql) lẫn `service_completed_successfully` (migrate) |

Volume `mysql_data` và `uploads_data` tách riêng — `down` không mất dữ liệu, `down -v` mới xoá.

### Dockerfile backend — [code/be/Dockerfile](../code/be/Dockerfile)

Multi-stage, và làm đúng gần hết các điểm quan trọng:
- build `golang:1.26-alpine` → runtime `alpine:3.24`, chỉ copy binary. Cả hai đều là alpine 3.24,
  và `golang:1.26-alpine` khớp `toolchain go1.26.5` khai trong [code/be/go.mod](../code/be/go.mod).
- `CGO_ENABLED=0 -trimpath -ldflags="-s -w"` → binary tĩnh, nhỏ.
- **Chạy bằng user không phải root** (`adduser -D -u 10001 app`).
- `tzdata` cài ở cả hai stage + `ENV TZ=Asia/Ho_Chi_Minh`.
- `go mod download` tách lớp trước `COPY . .` → cache dependency đúng cách.

### Cấu hình & bí mật

- [.env.example](../.env.example) đầy đủ, có comment tiếng Việt, `.env` đã nằm trong `.gitignore`.
- Cổng host tách khỏi cổng container (`MYSQL_HOST_PORT`/`BE_HOST_PORT`/`FE_HOST_PORT`)
  → chạy song song với project khác được.
- [config.go](../code/be/internal/config/config.go) **fail fast ở production**: thiếu `DB_DSN`,
  `JWT_SECRET` < 32 ký tự, hoặc `CORS_ORIGINS = "*"` → server không khởi động.

### Healthcheck
`/healthz` ping DB thật (không chỉ trả 200 vô điều kiện), trả `503 db_down` khi MySQL chết.
Docker healthcheck gọi nó mỗi 10s.

## Chưa có

| Việc | Yêu cầu ở | Hệ quả khi thiếu |
|---|---|---|
| **Remote git** | — | 7 commit nằm cùng một ổ cứng ⇒ ổ hỏng là mất sạch. Phần còn nợ của [F-22](../finding.md#f-22) |
| **CI GitHub Actions** | [design/devops/02-luat.md §3](../design/devops/02-luat.md) | Không có gì chặn code hỏng vào nhánh chính. `make check` đã sẵn sàng để CI gọi — chỉ thiếu chỗ chạy nó tự động |
| **Pre-commit hook** | [design/devops/02-luat.md §2](../design/devops/02-luat.md) | — |
| **Test migration `up → down → up → seed`** | [design/devops/02-luat.md](../design/devops/02-luat.md) | File `.down.sql` đã viết nhưng **chưa từng chạy thử** — rollback migration là thao tác lúc 7h sáng đang cháy |
| **Log có cấu trúc + `request_id`** | [design/devops/02-luat.md §4](../design/devops/02-luat.md) | Logger hiện là plaintext ([main.go:120](../code/be/cmd/server/main.go#L120)); không truy được một request qua nhiều dòng log |
| **Xoay vòng log** | [design/devops/02-luat.md §4b](../design/devops/02-luat.md) | Log ăn hết ổ VPS |
| **Caddyfile** | [step.md §6.4](../step.md) | Chưa có HTTPS, chưa có reverse proxy |
| **`docker-compose.prod.yml`** | [step.md §6.5](../step.md) | Chưa deploy được |
| **Service `fe` trong compose** | — | `FE_HOST_PORT` khai báo rồi nhưng không có service dùng |
| **Script backup + diễn tập restore** | [step.md §6.7](../step.md), [design/data_base/02-luat.md](../design/data_base/02-luat.md) | Backup chưa restore thử = chưa có backup |
| **Tag image theo git SHA + rollback 30s** | [design/devops/02-luat.md §6](../design/devops/02-luat.md) | Đang build tại chỗ, không rollback được |
| **Báo động ra điện thoại** | [design/devops/02-luat.md §5c](../design/devops/02-luat.md) | `TELEGRAM_*` đã có trong env, chưa có code |

## Lỗi lệch cần sửa

Không còn. Cổng fallback lệch đã đóng ([F-14](../finding.md#f-14), 2026-08-11): compose không còn
giá trị mặc định im lặng — thiếu `MYSQL_HOST_PORT`/`BE_HOST_PORT` thì lệnh **dừng ngay** kèm câu
tiếng Việt. Kiểm lại bằng một lệnh:

```bash
docker compose -f deploy/docker-compose.yml config   # cố tình thiếu --env-file ⇒ phải ĐỎ
```

## Thứ tự nên làm

1. **Remote git riêng tư** (`T-06`). Việc còn nợ của [F-22](../finding.md#f-22) — commit dày tay
   trên một ổ cứng vẫn không phải là chống mất dữ liệu.
2. **CI GitHub Actions** gọi đúng `make check` — một chỗ định nghĩa, hai nơi dùng.
   Đi liền sau remote vì không có remote thì không có chỗ chạy CI.
3. **`make db-test`** (`T-05`): vòng `up → down -all → up → seed → assert`, gắn vào `check`.
   Bắt được `.down.sql` viết sai — thứ chỉ lộ ra lúc 7h sáng đang cháy.
4. ~~Sửa cổng fallback trong compose ([F-14](../finding.md#f-14))~~ — **xong 2026-08-11**.
5. **Log có cấu trúc + `request_id`** (`T-12`), trước khi có nhiều endpoint để debug.
6. Phần production (Caddy, compose prod, backup, rollback) — **để sau**, khi đã có frontend
   để deploy. Làm sớm chỉ tạo cấu hình chờ mốc meo.
