package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"google.golang.org/grpc"

	walletv1 "github.com/steax/proto/gen/wallet/v1"

	"github.com/steax/billing-wallet-service/internal/config"
	deliveryhttp "github.com/steax/billing-wallet-service/internal/delivery/http"
	"github.com/steax/billing-wallet-service/internal/grpcserver"
	"github.com/steax/billing-wallet-service/internal/mq"
	"github.com/steax/billing-wallet-service/internal/repository"
	"github.com/steax/billing-wallet-service/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("billing-wallet-service: open database: %v", err)
	}
	defer db.Close()
	if err := waitForDB(db); err != nil {
		log.Fatalf("billing-wallet-service: database unavailable: %v", err)
	}

	repo := repository.NewPostgresWalletRepository(db)
	uc := usecase.NewWalletUsecase(repo, cfg.RevenueSharePercent)
	handler := deliveryhttp.NewWalletHandler(uc)

	// HTTP API кошелька.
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
		log.Printf("billing-wallet-service HTTP listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("billing-wallet-service: listen: %v", err)
		}
	}()

	// gRPC: Debit/Credit для order-service.
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("billing-wallet-service: gRPC listen: %v", err)
	}
	grpcSrv := grpc.NewServer()
	walletv1.RegisterWalletServer(grpcSrv, grpcserver.NewWalletServer(uc))
	go func() {
		log.Printf("billing-wallet-service gRPC listening on :%s", cfg.GRPCPort)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Printf("billing-wallet-service: gRPC serve: %v", err)
		}
	}()

	// Потребитель game.purchased: доля выручки разработчику.
	consumer := mq.NewConsumer(cfg.RabbitMQURL, "wallet.revenue", "game.purchased")
	go func() {
		if err := consumer.Run(context.Background(), uc.OnGamePurchased); err != nil {
			log.Printf("billing-wallet-service: mq consumer stopped: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	grpcSrv.GracefulStop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("billing-wallet-service stopped")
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
