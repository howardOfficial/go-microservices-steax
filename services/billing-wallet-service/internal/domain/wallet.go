package domain

import (
	"context"
	"errors"
	"time"
)

// Виды операций по кошельку.
const (
	KindTopup   = "topup"
	KindDebit   = "debit"
	KindPayout  = "payout"
	KindRevenue = "revenue"
)

var (
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrInvalidAmount       = errors.New("invalid amount")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Wallet — внутренний кошелёк пользователя (суммы в центах).
type Wallet struct {
	UserID       string    `json:"user_id"`
	BalanceCents int64     `json:"balance_cents"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Transaction — запись операции по кошельку.
type Transaction struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Kind        string    `json:"kind"`
	AmountCents int64     `json:"amount_cents"`
	Ref         string    `json:"ref"`
	CreatedAt   time.Time `json:"created_at"`
}

// TopupRequest — payload POST /wallet/topup.
type TopupRequest struct {
	AmountCents int64 `json:"amount_cents"`
}

// PayoutRequest — payload POST /wallet/payout (developer).
type PayoutRequest struct {
	AmountCents int64 `json:"amount_cents"`
}

// WalletRepository абстрагирует персистентность кошелька.
type WalletRepository interface {
	EnsureExists(ctx context.Context, userID string) error
	GetBalance(ctx context.Context, userID string) (int64, error)
	// Apply атомарно применяет операцию: delta может быть отрицательным.
	// Возвращает новый баланс или ErrInsufficientFunds.
	Apply(ctx context.Context, userID string, kind string, deltaCents int64, ref string) (int64, error)
	ListTransactions(ctx context.Context, userID string) ([]*Transaction, error)
}

// WalletUsecase — бизнес-логика кошелька.
type WalletUsecase interface {
	Get(ctx context.Context, userID string) (*Wallet, error)
	Topup(ctx context.Context, userID string, req TopupRequest) (*Wallet, error)
	Payout(ctx context.Context, userID string, req PayoutRequest) (*Wallet, error)
	ListTransactions(ctx context.Context, userID string) ([]*Transaction, error)
	// Debit/Credit используются gRPC-сервером и MQ-потребителем.
	Debit(ctx context.Context, userID string, amountCents int64, ref string) (bool, int64, string)
	Credit(ctx context.Context, userID string, amountCents int64, ref string) (bool, int64, string)
	// OnGamePurchased — обработчик события game.purchased (доля разработчику).
	OnGamePurchased(ctx context.Context, ev PurchaseEvent) error
}

// PurchaseEvent — копия события game.purchased (схема общей RabbitMQ-шиной).
type PurchaseEvent struct {
	Type        string    `json:"type"`
	OrderID     string    `json:"order_id"`
	UserID      string    `json:"user_id"`
	GameID      string    `json:"game_id"`
	GameTitle   string    `json:"game_title"`
	DeveloperID string    `json:"developer_id"`
	PriceCents  int64     `json:"price_cents"`
	TS          time.Time `json:"ts"`
}
