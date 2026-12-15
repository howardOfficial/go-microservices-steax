package grpcserver

import (
	"context"

	walletv1 "github.com/steax/proto/gen/wallet/v1"

	"github.com/steax/billing-wallet-service/internal/domain"
)

// WalletServer реализует gRPC-контракт wallet.v1.WalletService.
// order-service вызывает Debit при покупке; Credit доступен для внутренних
// зачислений (выплаты, корректировки).
type WalletServer struct {
	walletv1.UnimplementedWalletServer
	uc domain.WalletUsecase
}

func NewWalletServer(uc domain.WalletUsecase) *WalletServer {
	return &WalletServer{uc: uc}
}

func (s *WalletServer) Debit(ctx context.Context, req *walletv1.DebitRequest) (*walletv1.DebitResponse, error) {
	ok, balance, errMsg := s.uc.Debit(ctx, req.GetUserId(), req.GetAmountCents(), req.GetRef())
	return &walletv1.DebitResponse{Ok: ok, BalanceCents: balance, Error: errMsg}, nil
}

func (s *WalletServer) Credit(ctx context.Context, req *walletv1.CreditRequest) (*walletv1.CreditResponse, error) {
	ok, balance, errMsg := s.uc.Credit(ctx, req.GetUserId(), req.GetAmountCents(), req.GetRef())
	return &walletv1.CreditResponse{Ok: ok, BalanceCents: balance, Error: errMsg}, nil
}
