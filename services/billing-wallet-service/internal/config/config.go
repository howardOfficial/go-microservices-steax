package config

import (
	"fmt"
	"os"
)

// Config содержит настройки billing-wallet-service.
type Config struct {
	Port                string
	GRPCPort            string
	DatabaseURL         string
	RabbitMQURL         string
	RevenueSharePercent int64
}

func Load() Config {
	return Config{
		Port:                getEnv("PORT", "8084"),
		GRPCPort:            getEnv("GRPC_PORT", "9084"),
		DatabaseURL:         getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/wallet_db?sslmode=disable"),
		RabbitMQURL:         getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		RevenueSharePercent: getInt64("REVENUE_SHARE_PERCENT", 80),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getInt64(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		var n int64
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 && n <= 100 {
			return n
		}
	}
	return def
}
