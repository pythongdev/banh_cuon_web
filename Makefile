# Makefile — cổng chất lượng duy nhất của repo (xem quality/04-devops.md §1).
#
# Chỉ cần nhớ một lệnh:  make check
#
# `check` hiện gồm: build → vet → test (backend).
# Sẽ được bổ sung dần, đúng thứ tự trong task.md (mã F-xx theo finding.md —
# sổ finding duy nhất của repo):
#   T-03  thêm `lint`     (golangci-lint)          — đóng F-24
#   T-05  thêm `db-test`  (up → down → up → seed)  — đóng F-26
#   T-23  thêm `test-fe`  (typecheck + npm test)   — đóng F-30
# Thêm vào đây, KHÔNG viết lại lệnh trong CI: một chỗ định nghĩa, hai nơi dùng.

.PHONY: help check build vet test test-int cover fmt tidy lint up down logs ps

# Compose nằm ở deploy/, còn .env nằm ở gốc repo.
COMPOSE := docker compose --env-file .env -f deploy/docker-compose.yml

# DSN cho test tích hợp (be/internal/store). Không đặt thì các test đó tự bỏ qua.
TEST_DB_DSN ?=

## help: liệt kê các lệnh có sẵn
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  make /'

## check: cổng chính — chạy trước mỗi lần commit/merge
check: build vet test

## build: biên dịch toàn bộ backend
build:
	cd be && go build ./...

## vet: kiểm tra tĩnh có sẵn của Go
vet:
	cd be && go vet ./...

## test: unit test backend, có -race (nhiều trạm bấm song song)
test:
	cd be && go test ./... -race

## test-int: chạy cả test tích hợp — cần MySQL đang chạy (make up)
test-int:
	cd be && TEST_DB_DSN='$(TEST_DB_DSN)' go test ./... -race -count=1

## cover: test kèm báo cáo độ phủ
cover:
	cd be && go test ./... -race -coverprofile=cover.out && go tool cover -func=cover.out | tail -1

## fmt: định dạng lại code Go
fmt:
	cd be && go fmt ./...

## tidy: dọn go.mod/go.sum
tidy:
	cd be && go mod tidy

## lint: golangci-lint (chưa vào `check` — sẽ gắn ở T-03)
lint:
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo "Chưa cài golangci-lint. Xem task T-03 trong task.md."; exit 1; }
	cd be && golangci-lint run

## up: bật MySQL + migrate + backend
up:
	$(COMPOSE) up -d

## down: tắt toàn bộ (giữ nguyên dữ liệu trong volume)
down:
	$(COMPOSE) down

## logs: xem log đang chạy
logs:
	$(COMPOSE) logs -f --tail=100

## ps: trạng thái các container
ps:
	$(COMPOSE) ps
