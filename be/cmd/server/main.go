package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"

	"banhcuon/internal/config"
	"banhcuon/internal/handler"
	"banhcuon/internal/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server dừng: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	time.Local = cfg.Location

	db, err := openDB(cfg.DSN)
	if err != nil {
		return err
	}
	defer func() {
		// Đóng lỗi lúc tắt máy vẫn phải thấy trong log: nó thường là dấu hiệu
		// còn transaction chưa kết thúc, không phải chuyện vô hại.
		if err := db.Close(); err != nil {
			log.Printf("đóng kết nối MySQL: %v", err)
		}
	}()

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery(), requestLogger())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigin,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
	})

	v1 := r.Group("/api/v1")
	handler.New(store.New(db), cfg).Register(v1)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("nghe trên :%s (env=%s, tz=%s)", cfg.Port, cfg.Env, cfg.Location)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("lỗi ListenAndServe: %v", err)
		}
	}()

	// Tắt êm: đơn đang xử lý phải chạy xong trước khi thoát.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("đang tắt server...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

// openDB thử lại vài lần vì trong docker-compose, backend hay khởi động
// trước khi MySQL sẵn sàng nhận kết nối.
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	var lastErr error
	for i := 1; i <= 15; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = db.PingContext(ctx)
		cancel()
		if lastErr == nil {
			log.Println("đã kết nối MySQL")
			return db, nil
		}
		log.Printf("chờ MySQL (lần %d/15): %v", i, lastErr)
		time.Sleep(2 * time.Second)
	}
	db.Close() //nolint:errcheck,gosec // đang trả lastErr của ping; lỗi đóng không thêm thông tin
	return nil, lastErr
}

func requestLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		return p.TimeStamp.Format(time.RFC3339) + " " +
			p.Method + " " + p.Path + " " +
			http.StatusText(p.StatusCode) + " " +
			p.Latency.String() + " " + p.ErrorMessage + "\n"
	})
}
