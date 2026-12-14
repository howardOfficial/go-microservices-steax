package grpcserver

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	catalogv1 "github.com/steax/proto/gen/catalog/v1"

	"github.com/steax/store-catalog-service/internal/domain"
)

// CatalogServer реализует gRPC-контракт catalog.v1.CatalogService.
// order-service вызывает GetGamePrice при оформлении покупки.
type CatalogServer struct {
	catalogv1.UnimplementedCatalogServer
	uc domain.GameUsecase
}

func NewCatalogServer(uc domain.GameUsecase) *CatalogServer {
	return &CatalogServer{uc: uc}
}

func (s *CatalogServer) GetGamePrice(ctx context.Context, req *catalogv1.GetGamePriceRequest) (*catalogv1.GetGamePriceResponse, error) {
	g, err := s.uc.Get(ctx, req.GetGameId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "game not found: %v", err)
	}
	return &catalogv1.GetGamePriceResponse{
		GameId:       g.ID,
		Title:        g.Title,
		DeveloperId:  g.DeveloperID,
		PriceCents:   g.PriceCents,
		Currency:     "USD",
	}, nil
}
