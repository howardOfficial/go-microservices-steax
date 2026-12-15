package config

import "os"

// Config содержит настройки order-service.
type Config struct {
	Port          string
	DatabaseURL   string
	CatalogGRPCAddr string
	WalletGRPCAddr  string
	RabbitMQURL   string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8083"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/order_db?sslmode=disable"),
		CatalogGRPCAddr: getEnv("CATALOG_GRPC_ADDR", "localhost:9082"),
		WalletGRPCAddr:  getEnv("WALLET_GRPC_ADDR", "localhost:9084"),
		RabbitMQURL:     getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
