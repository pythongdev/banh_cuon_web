# AGENTS.md — lane DevOps

> Cập nhật **2026-08-19**. Luật chung ở [/CLAUDE.md](../CLAUDE.md) — không chép về đây.
> Thước: [design/devops/02-luat.md](../design/devops/02-luat.md) · Ảnh chụp: [status/04-devops.md](../status/04-devops.md)
>
> Lane này **sở hữu cả file gốc repo**: [Makefile](../Makefile) · `.env` / `.env.example` ·
> [README.md](../README.md) §Chạy thử. Lane khác cần lệnh mới ⇒ mở task cho lane này, đừng tự thêm target.

## Biên nhận của lane này

```bash
make up && make ps && curl -s localhost:8080/healthz
make down
```

## Luật riêng lane DevOps

1. **Chạy compose qua `make`**, không gõ `docker compose` trần: `make` đã gắn đúng
   `--env-file .env -f deploy/docker-compose.yml`. Quên cờ ⇒ rơi vào cổng fallback lệch
   ([F-14](../finding.md#f-14)) và bạn đang nhìn container của project khác.
2. **Một lệnh định nghĩa một chỗ.** CI gọi `make check`; cấm chép lệnh `go test ...` vào workflow.
3. **`down -v` xoá sạch DB** — thuộc owner, agent không tự chạy (xem `/CLAUDE.md` §11).
4. **Prod không expose `3306`/`8080`**, chỉ 80/443 qua Caddy. Route SSE cần `flush_interval -1`.
5. **BE chỉ chạy 1 instance** vì SSE giữ trong bộ nhớ ([F-08](../finding.md#f-08)) — ghi comment
   cảnh báo ngay cạnh `replicas` trong compose prod, nếu không người sau sẽ nhân bản nó.
6. **Backup chưa restore thử thì không phải backup** ([F-27](../finding.md#f-27) 🔴):
   `gzip -t` + kiểm size + đẩy **rời khỏi VPS** + diễn tập restore thật mỗi tháng.
7. **Tag image theo git SHA**, không `latest` — rollback 30 giây phải bấm được (`T-34`).
8. **Không deploy trong giờ bán 06:00–11:00.** Migration và deploy chạy sau 11h.
9. Thêm biến môi trường ⇒ thêm vào `.env.example` **cùng commit**, kèm một dòng nói nó dùng ở đâu.
