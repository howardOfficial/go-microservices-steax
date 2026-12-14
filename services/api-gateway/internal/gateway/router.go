package gateway

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/steax/api-gateway/internal/config"
)

// NewRouter строит полную таблицу маршрутов шлюза. Читающие эндпоинты
// публичные; запись и персональные чтения обёрнуты JWT-middleware, а
// developer/moderator-эндпоинты дополнительно проверяют роль из токена.
func NewRouter(cfg config.Config) (http.Handler, error) {
	auth, err := newServiceProxy(cfg.AuthServiceURL)
	if err != nil {
		return nil, err
	}
	catalog, err := newServiceProxy(cfg.StoreCatalogServiceURL)
	if err != nil {
		return nil, err
	}
	order, err := newServiceProxy(cfg.OrderServiceURL)
	if err != nil {
		return nil, err
	}
	wallet, err := newServiceProxy(cfg.BillingWalletServiceURL)
	if err != nil {
		return nil, err
	}
	library, err := newServiceProxy(cfg.LibraryServiceURL)
	if err != nil {
		return nil, err
	}
	social, err := newServiceProxy(cfg.SocialServiceURL)
	if err != nil {
		return nil, err
	}
	notification, err := newServiceProxy(cfg.NotificationServiceURL)
	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// --- Публичные эндпоинты (без аутентификации) ---
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"api-gateway"}`))
	})
	r.Post("/register", auth.Public())
	r.Post("/login", auth.Public())
	r.Get("/games", catalog.Public())
	r.Get("/games/{id}", catalog.Public())
	r.Get("/games/{id}/reviews", social.Public())
	r.Get("/presence/{user_id}", social.Public())

	// --- Защищённые эндпоинты (JWT обязателен) ---
	r.Group(func(pr chi.Router) {
		pr.Use(JWTMiddleware(cfg.JWTSecret))

		// auth / notifications
		pr.Get("/me", auth.Protected())
		pr.Get("/notifications", notification.Protected())
		pr.Post("/notifications/{id}/read", notification.Protected())

		// wallet
		pr.Get("/wallet", wallet.Protected())
		pr.Get("/wallet/transactions", wallet.Protected())
		pr.Post("/wallet/topup", wallet.Protected())

		// orders
		pr.Post("/orders", order.Protected())
		pr.Get("/orders", order.Protected())
		pr.Get("/orders/{id}", order.Protected())

		// library
		pr.Get("/library", library.Protected())
		pr.Get("/library/{game_id}/playtime", library.Protected())
		pr.Post("/library/{game_id}/playtime", library.Protected())

		// social: друзья, заявки, heartbeat, отзывы, репорты
		pr.Get("/friends", social.Protected())
		pr.Get("/friends/requests", social.Protected())
		pr.Post("/friends/requests", social.Protected())
		pr.Post("/friends/requests/{id}/accept", social.Protected())
		pr.Post("/friends/requests/{id}/reject", social.Protected())
		pr.Delete("/friends/{user_id}", social.Protected())
		pr.Post("/presence/heartbeat", social.Protected())
		pr.Post("/games/{id}/reviews", social.Protected())
		pr.Delete("/reviews/{id}", social.Protected())
		pr.Post("/reports", social.Protected())

		// --- Только разработчик (Developer) ---
		pr.Group(func(dev chi.Router) {
			dev.Use(RequireRole("developer"))
			dev.Post("/games", catalog.Protected())
			dev.Post("/games/{id}/submit", catalog.Protected())
			dev.Post("/games/{id}/builds", catalog.Protected())
			dev.Get("/my/games", catalog.Protected())
			dev.Get("/sales/stats", order.Protected())
			dev.Post("/wallet/payout", wallet.Protected())
		})

		// --- Только модератор (Moderator) ---
		pr.Group(func(mod chi.Router) {
			mod.Use(RequireRole("moderator"))
			mod.Get("/moderation-queue", catalog.Protected())
			mod.Post("/games/{id}/moderation", catalog.Protected())
			mod.Get("/reports", social.Protected())
			mod.Post("/reports/{id}/resolve", social.Protected())
		})
	})

	return r, nil
}
