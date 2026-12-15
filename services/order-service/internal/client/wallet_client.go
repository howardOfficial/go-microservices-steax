package client

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	walletv1 "github.com/steax/proto/gen/wallet/v1"

	"github.com/steax/order-service/internal/domain"
)

// WalletClient — gRPC-клиент billing-wallet-service.
type WalletClient struct {
	conn *grpc.ClientConn
	api  walletv1.WalletClient
}

func NewWalletClient(addr string) (*WalletClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &WalletClient{conn: conn, api: walletv1.NewWalletClient(conn)}, nil
}

// Debit списывает средства с кошелька пользователя (ref — идентификатор операции).
func (c *WalletClient) Debit(ctx context.Context, userID string, amountCents int64, ref string) (*domain.DebitResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res, err := c.api.Debit(ctx, &walletv1.DebitRequest{
		UserId:      userID,
		AmountCents: amountCents,
		Ref:         ref,
	})
	if err != nil {
		return nil, err
	}
	return &domain.DebitResult{
		OK:           res.GetOk(),
		BalanceCents: res.GetBalanceCents(),
		Error:        res.GetError(),
	}, nil
}

func (c *WalletClient) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
