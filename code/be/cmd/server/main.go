// Command server là *composition root* của backend: nơi DUY NHẤT được phép
// biết tất cả các module và nối chúng lại với nhau. Không module nghiệp vụ nào
// tự dựng dependency của mình — muốn thêm module thì thêm 3 dòng ở run().
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"banhcuon/internal/menu"
	"banhcuon/internal/order"
	"banhcuon/internal/platform/config"
	"banhcuon/internal/platform/db"
	"banhcuon/internal/shop"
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

	conn, err := db.Open(cfg.DSN)
	if err != nil {
		return err
	}
	defer func() {
		// Đóng lỗi lúc tắt máy vẫn phải thấy trong log: nó thường là dấu hiệu
		// còn transaction chưa kết thúc, không phải chuyện vô hại.
		if err := conn.Close(); err != nil {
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
		if err := conn.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
	})

	// --- wiring: dựng service của từng module, rồi nối cổng giữa chúng ---
	menuSvc := menu.NewService(conn)
	shopSvc := shop.NewService(conn, cfg.Location)
	orderSvc := order.NewService(menuSvc, shopSvc) // menu.Service ⟶ order.Catalog, shop.Service ⟶ order.Shop

	v1 := r.Group("/api/v1")
	shop.NewAPI(shopSvc).Register(v1)
	menu.NewAPI(menuSvc).Register(v1)
	order.NewAPI(orderSvc).Register(v1)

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

func requestLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		return p.TimeStamp.Format(time.RFC3339) + " " +
			p.Method + " " + p.Path + " " +
			http.StatusText(p.StatusCode) + " " +
			p.Latency.String() + " " + p.ErrorMessage + "\n"
	})
}
