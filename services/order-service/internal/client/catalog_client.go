package client

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	catalogv1 "github.com/steax/proto/gen/catalog/v1"

	"github.com/steax/order-service/internal/domain"
)

// CatalogClient — gRPC-клиент store-catalog-service.
type CatalogClient struct {
	conn *grpc.ClientConn
	api  catalogv1.CatalogClient
}

// NewCatalogClient устанавливает gRPC-соединение (ленивые вызовы grpc.NewClient).
func NewCatalogClient(addr string) (*CatalogClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &CatalogClient{conn: conn, api: catalogv1.NewCatalogClient(conn)}, nil
}

// GetPrice возвращает актуальную цену игры для списания средств.
func (c *CatalogClient) GetPrice(ctx context.Context, gameID string) (*domain.PriceQuote, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res, err := c.api.GetGamePrice(ctx, &catalogv1.GetGamePriceRequest{GameId: gameID})
	if err != nil {
		return nil, err
	}
	return &domain.PriceQuote{
		GameID:      res.GetGameId(),
		Title:       res.GetTitle(),
		DeveloperID: res.GetDeveloperId(),
		PriceCents:  res.GetPriceCents(),
	}, nil
}

func (c *CatalogClient) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
