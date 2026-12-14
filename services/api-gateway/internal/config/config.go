package config

import "os"

// Config содержит настройки шлюза, включая URL всех соседних сервисов.
type Config struct {
	Port                    string
	JWTSecret               string
	AuthServiceURL          string
	StoreCatalogServiceURL  string
	OrderServiceURL         string
	BillingWalletServiceURL string
	LibraryServiceURL       string
	SocialServiceURL        string
	NotificationServiceURL  string
}

// Load читает конфигурацию из окружения, подставляя dev-значения по умолчанию.
func Load() Config {
	return Config{
		Port:                    getEnv("PORT", "8080"),
		JWTSecret:               getEnv("JWT_SECRET", "dev-secret-change-me"),
		AuthServiceURL:          getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		StoreCatalogServiceURL:  getEnv("STORE_CATALOG_SERVICE_URL", "http://localhost:8082"),
		OrderServiceURL:         getEnv("ORDER_SERVICE_URL", "http://localhost:8083"),
		BillingWalletServiceURL: getEnv("BILLING_WALLET_SERVICE_URL", "http://localhost:8084"),
		LibraryServiceURL:       getEnv("LIBRARY_SERVICE_URL", "http://localhost:8085"),
		SocialServiceURL:        getEnv("SOCIAL_SERVICE_URL", "http://localhost:8086"),
		NotificationServiceURL:  getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8087"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
