// Package testdb mở kết nối tới database thật cho test tích hợp của mọi module.
//
// Không có TEST_DB_DSN thì test tự bỏ qua, để `go test ./...` vẫn chạy được offline:
//
//	cd deploy && docker compose --env-file ../.env up -d
//	docker compose --env-file ../.env --profile tools run --rm seed
//	make test-int TEST_DB_DSN='banhcuon:changeme_app@tcp(127.0.0.1:3306)/banhcuon?parseTime=true&charset=utf8mb4'
package testdb

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// Open trả về kết nối đã ping được, tự đóng khi test kết thúc.
func Open(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("bỏ qua: chưa đặt TEST_DB_DSN")
	}
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("mở database: %v", err)
	}
	if err := conn.Ping(); err != nil {
		t.Fatalf("ping database: %v", err)
	}
	t.Cleanup(func() { conn.Close() }) //nolint:errcheck,gosec // dọn dẹp cuối test, lỗi đóng không đổi kết quả
	return conn
}
