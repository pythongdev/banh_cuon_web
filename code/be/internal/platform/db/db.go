// Package db mở kết nối MySQL. Hạ tầng thuần — không biết gì về nghiệp vụ,
// và không module nghiệp vụ nào được import ngược lại vào đây.
package db

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql" // driver mysql, chỉ đăng ký ở tầng hạ tầng
)

// Open thử lại vài lần vì trong docker-compose, backend hay khởi động
// trước khi MySQL sẵn sàng nhận kết nối.
func Open(dsn string) (*sql.DB, error) {
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(time.Hour)

	var lastErr error
	for i := 1; i <= 15; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = conn.PingContext(ctx)
		cancel()
		if lastErr == nil {
			log.Println("đã kết nối MySQL")
			return conn, nil
		}
		log.Printf("chờ MySQL (lần %d/15): %v", i, lastErr)
		time.Sleep(2 * time.Second)
	}
	conn.Close() //nolint:errcheck,gosec // đang trả lastErr của ping; lỗi đóng không thêm thông tin
	return nil, lastErr
}
