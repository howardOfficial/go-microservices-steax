package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrGameUnavailable   = errors.New("game unavailable for purchase")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Order — оформленная покупка игры.
type Order struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	GameID       string    `json:"game_id"`
	GameTitle    string    `json:"game_title"`
	DeveloperID  string    `json:"developer_id"`
	PriceCents   int64     `json:"price_cents"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateOrderRequest — payload POST /orders.
type CreateOrderRequest struct {
	GameID string `json:"game_id"`
}

// PriceQuote — цена игры, полученная по gRPC из store-catalog-service.
type PriceQuote struct {
	GameID       string
	Title        string
	DeveloperID  string
	PriceCents   int64
}

// DebitResult — результат списания в billing-wallet-service.
type DebitResult struct {
	OK           bool
	BalanceCents int64
	Error        string
}

// SalesStat — агрегат продаж для разработчика.
type SalesStat struct {
	GameID        string `json:"game_id"`
	GameTitle     string `json:"game_title"`
	CopiesSold    int64  `json:"copies_sold"`
	RevenueCents  int64  `json:"revenue_cents"`
}

// PurchaseEvent — событие game.purchased для RabbitMQ.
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

// OrderRepository абстрагирует персистентность заказов.
type OrderRepository interface {
	Create(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	ListByUser(ctx context.Context, userID string) ([]*Order, error)
	SalesStats(ctx context.Context, developerID string) ([]*SalesStat, error)
}

// CatalogClient запрашивает цену игры по gRPC.
type CatalogClient interface {
	GetPrice(ctx context.Context, gameID string) (*PriceQuote, error)
}

// WalletClient списывает деньги по gRPC.
type WalletClient interface {
	Debit(ctx context.Context, userID string, amountCents int64, ref string) (*DebitResult, error)
}

// Events публикует события заказов в брокер.
type Events interface {
	GamePurchased(ctx context.Context, ev PurchaseEvent) error
}

// OrderUsecase — сценарий покупки игры.
type OrderUsecase interface {
	Create(ctx context.Context, userID string, req CreateOrderRequest) (*Order, error)
	Get(ctx context.Context, userID, orderID string) (*Order, error)
	ListByUser(ctx context.Context, userID string) ([]*Order, error)
	SalesStats(ctx context.Context, developerID string) ([]*SalesStat, error)
}
