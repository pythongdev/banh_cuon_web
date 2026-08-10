package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Env           string
	Port          string
	DSN           string
	JWTSecret     string
	QRSecret      string
	UploadDir     string
	PublicSiteURL string
	AllowedOrigin []string
	Location      *time.Location

	TelegramToken  string
	TelegramChatID string
}

func Load() (Config, error) {
	// Quán chỉ bán 06:00–11:00 nên mọi so sánh giờ phải chạy ở giờ Việt Nam,
	// bất kể VPS đặt ở đâu.
	loc, err := time.LoadLocation(env("TZ", "Asia/Ho_Chi_Minh"))
	if err != nil {
		return Config{}, fmt.Errorf("múi giờ không hợp lệ: %w", err)
	}

	c := Config{
		Env:            env("APP_ENV", "development"),
		Port:           env("HTTP_PORT", "8080"),
		DSN:            os.Getenv("DB_DSN"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		QRSecret:       os.Getenv("QR_SECRET"),
		UploadDir:      env("UPLOAD_DIR", "./uploads"),
		PublicSiteURL:  env("PUBLIC_SITE_URL", "http://localhost:3000"),
		AllowedOrigin:  splitCSV(env("CORS_ORIGINS", "http://localhost:3000")),
		Location:       loc,
		TelegramToken:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID: os.Getenv("TELEGRAM_CHAT_ID"),
	}

	if c.DSN == "" {
		return Config{}, fmt.Errorf("thiếu biến môi trường DB_DSN")
	}
	if c.IsProduction() {
		if len(c.JWTSecret) < 32 {
			return Config{}, fmt.Errorf("JWT_SECRET phải dài từ 32 ký tự trở lên ở môi trường production")
		}
		for _, o := range c.AllowedOrigin {
			if o == "*" {
				return Config{}, fmt.Errorf("CORS_ORIGINS không được là '*' ở môi trường production")
			}
		}
	}
	return c, nil
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
