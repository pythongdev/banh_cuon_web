# Makefile — cổng chất lượng duy nhất của repo (xem design/devops/02-luat.md §1).
#
# Chỉ cần nhớ một lệnh:  make check
#
# `check` hiện gồm: build → vet → lint → test (backend).
# Sẽ được bổ sung dần, đúng thứ tự trong task.md (mã F-xx theo finding.md —
# sổ finding duy nhất của repo):
#   T-05  thêm `db-test`  (up → down → up → seed)  — đóng F-26
#   T-23  thêm `test-fe`  (typecheck + npm test)   — đóng F-30
# Thêm vào đây, KHÔNG viết lại lệnh trong CI: một chỗ định nghĩa, hai nơi dùng.

.PHONY: help check status build vet test test-int cover fmt tidy lint up down logs ps

# Compose nằm ở deploy/, còn .env nằm ở gốc repo.
COMPOSE := docker compose --env-file .env -f deploy/docker-compose.yml

# DSN cho test tích hợp (code/be/internal/store). Không đặt thì các test đó tự bỏ qua.
TEST_DB_DSN ?=

# `go install` bỏ binary vào $(go env GOPATH)/bin, chỗ đó thường KHÔNG có trong
# PATH — nên chỉ dựa vào PATH là `make check` đỏ trên máy vừa cài xong.
GOLANGCI := $(shell command -v golangci-lint 2>/dev/null || echo "$(shell go env GOPATH)/bin/golangci-lint")

## help: liệt kê các lệnh có sẵn
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  make /'

## check: cổng chính — chạy trước mỗi lần commit/merge
check: build vet lint test

## status: ảnh chụp hệ thống, derive từ git + code — thay các bảng % viết tay
status:
	@./scripts/status.sh

## build: biên dịch toàn bộ backend
build:
	cd code/be && go build ./...

## vet: kiểm tra tĩnh có sẵn của Go
vet:
	cd code/be && go vet ./...

## test: unit test backend, có -race (nhiều trạm bấm song song)
test:
	cd code/be && go test ./... -race

## test-int: chạy cả test tích hợp — cần MySQL đang chạy (make up)
test-int:
	cd code/be && TEST_DB_DSN='$(TEST_DB_DSN)' go test ./... -race -count=1

## cover: test kèm báo cáo độ phủ
cover:
	cd code/be && go test ./... -race -coverprofile=cover.out && go tool cover -func=cover.out | tail -1

## fmt: định dạng lại code Go
fmt:
	cd code/be && go fmt ./...

## tidy: dọn go.mod/go.sum
tidy:
	cd code/be && go mod tidy

## lint: golangci-lint theo code/be/.golangci.yml — đã nằm trong `check`
lint:
	@[ -x "$(GOLANGCI)" ] || { \
		echo "Chưa cài golangci-lint. Cài đúng một lệnh:"; \
		echo "  GOTOOLCHAIN=go1.26.5 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2"; \
		echo "  (GOTOOLCHAIN là bắt buộc: linter build bằng Go cũ hơn 'go' directive"; \
		echo "   trong code/be/go.mod thì từ chối chạy, và bước lint này đỏ.)"; \
		exit 1; }
	cd code/be && "$(GOLANGCI)" run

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
