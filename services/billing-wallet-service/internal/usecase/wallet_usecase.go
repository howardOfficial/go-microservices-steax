package usecase

import (
	"context"
	"log"
	"strings"

	"github.com/steax/billing-wallet-service/internal/domain"
)

type WalletUsecase struct {
	repo                 domain.WalletRepository
	revenueSharePercent  int64
}

func NewWalletUsecase(repo domain.WalletRepository, revenueSharePercent int64) *WalletUsecase {
	return &WalletUsecase{repo: repo, revenueSharePercent: revenueSharePercent}
}

func (u *WalletUsecase) Get(ctx context.Context, userID string) (*domain.Wallet, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	balance, err := u.repo.GetBalance(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &domain.Wallet{UserID: userID, BalanceCents: balance}, nil
}

// Topup — пополнение кошелька игроком.
func (u *WalletUsecase) Topup(ctx context.Context, userID string, req domain.TopupRequest) (*domain.Wallet, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if req.AmountCents <= 0 {
		return nil, &domain.ValidationError{Message: "amount_cents must be > 0"}
	}
	balance, err := u.repo.Apply(ctx, userID, domain.KindTopup, req.AmountCents, "topup")
	if err != nil {
		return nil, err
	}
	return &domain.Wallet{UserID: userID, BalanceCents: balance}, nil
}

// Payout — выплата разработчику из его заработанного баланса.
func (u *WalletUsecase) Payout(ctx context.Context, userID string, req domain.PayoutRequest) (*domain.Wallet, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	if req.AmountCents <= 0 {
		return nil, &domain.ValidationError{Message: "amount_cents must be > 0"}
	}
	balance, err := u.repo.Apply(ctx, userID, domain.KindPayout, -req.AmountCents, "payout")
	if err != nil {
		return nil, err
	}
	return &domain.Wallet{UserID: userID, BalanceCents: balance}, nil
}

func (u *WalletUsecase) ListTransactions(ctx context.Context, userID string) ([]*domain.Transaction, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.repo.ListTransactions(ctx, userID)
}

// Debit — вызывается gRPC-сервером при покупке.
func (u *WalletUsecase) Debit(ctx context.Context, userID string, amountCents int64, ref string) (bool, int64, string) {
	balance, err := u.repo.Apply(ctx, userID, domain.KindDebit, -amountCents, ref)
	if err != nil {
		if err == domain.ErrInsufficientFunds {
			return false, 0, "insufficient funds"
		}
		return false, 0, err.Error()
	}
	return true, balance, ""
}

// Credit — вызывается gRPC-сервером/очередью для зачислений.
func (u *WalletUsecase) Credit(ctx context.Context, userID string, amountCents int64, ref string) (bool, int64, string) {
	balance, err := u.repo.Apply(ctx, userID, domain.KindRevenue, amountCents, ref)
	if err != nil {
		return false, 0, err.Error()
	}
	return true, balance, ""
}

// OnGamePurchased — обработчик game.purchased: начисляет разработчику
// долю выручки (REVENUE_SHARE_PERCENT, по умолчанию 80%).
func (u *WalletUsecase) OnGamePurchased(ctx context.Context, ev domain.PurchaseEvent) error {
	if ev.DeveloperID == "" || ev.PriceCents <= 0 {
		return nil
	}
	revenue := ev.PriceCents * u.revenueSharePercent / 100
	if revenue <= 0 {
		return nil
	}
	ok, _, errMsg := u.Credit(ctx, ev.DeveloperID, revenue, "revenue:"+ev.OrderID)
	if !ok {
		log.Printf("wallet: revenue credit failed for developer %s: %s", ev.DeveloperID, errMsg)
	}
	return nil
}
