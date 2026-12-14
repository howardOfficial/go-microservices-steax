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
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	catalogv1 "github.com/steax/proto/gen/catalog/v1"

	"github.com/steax/store-catalog-service/internal/config"
	deliveryhttp "github.com/steax/store-catalog-service/internal/delivery/http"
	"github.com/steax/store-catalog-service/internal/grpcserver"
	"github.com/steax/store-catalog-service/internal/mq"
	"github.com/steax/store-catalog-service/internal/repository"
	"github.com/steax/store-catalog-service/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("store-catalog-service: open database: %v", err)
	}
	defer db.Close()
	if err := waitForDB(db); err != nil {
		log.Fatalf("store-catalog-service: database unavailable: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	publisher := mq.NewPublisher(cfg.RabbitMQURL)
	defer publisher.Close()

	gameRepo := repository.NewPostgresGameRepository(db)
	cache := repository.NewRedisGameCache(rdb)
	uc := usecase.NewGameUsecase(gameRepo, cache, publisher)
	handler := deliveryhttp.NewGameHandler(uc)

	// --- HTTP API ---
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
		log.Printf("store-catalog-service HTTP listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("store-catalog-service: listen: %v", err)
		}
	}()

	// --- gRPC: GetGamePrice для order-service ---
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("store-catalog-service: gRPC listen: %v", err)
	}
	grpcSrv := grpc.NewServer()
	catalogv1.RegisterCatalogServer(grpcSrv, grpcserver.NewCatalogServer(uc))
	go func() {
		log.Printf("store-catalog-service gRPC listening on :%s", cfg.GRPCPort)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Printf("store-catalog-service: gRPC serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	grpcSrv.GracefulStop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("store-catalog-service stopped")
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
