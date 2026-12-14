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

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/steax/order-service/internal/client"
	"github.com/steax/order-service/internal/config"
	deliveryhttp "github.com/steax/order-service/internal/delivery/http"
	"github.com/steax/order-service/internal/mq"
	"github.com/steax/order-service/internal/repository"
	"github.com/steax/order-service/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("order-service: open database: %v", err)
	}
	defer db.Close()
	if err := waitForDB(db); err != nil {
		log.Fatalf("order-service: database unavailable: %v", err)
	}

	// gRPC-клиенты соседей: цена в каталоге, списание в кошельке.
	catalogClient, err := client.NewCatalogClient(cfg.CatalogGRPCAddr)
	if err != nil {
		log.Fatalf("order-service: catalog gRPC client: %v", err)
	}
	defer catalogClient.Close()

	walletClient, err := client.NewWalletClient(cfg.WalletGRPCAddr)
	if err != nil {
		log.Fatalf("order-service: wallet gRPC client: %v", err)
	}
	defer walletClient.Close()

	publisher := mq.NewPublisher(cfg.RabbitMQURL)
	defer publisher.Close()

	repo := repository.NewPostgresOrderRepository(db)
	uc := usecase.NewOrderUsecase(repo, catalogClient, walletClient, publisher)
	handler := deliveryhttp.NewOrderHandler(uc)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	handler.RegisterRoutes(r)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("order-service listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("order-service: listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("order-service stopped")
}

func waitForDB(db *sql.DB) error {
	deadline := time.Now().Add(30 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		lastErr = db.PingContext(ctx)
		cancel()
		if lastErr == nil {
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	return lastErr
}
